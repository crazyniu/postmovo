package queue

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/openpost/backend/internal/deliveryfailure"
	"github.com/openpost/backend/internal/jobregistry"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/pgnotify"
	"github.com/openpost/backend/internal/services/accountdeletion"
	accountpreflightservice "github.com/openpost/backend/internal/services/accountpreflight"
	analyticsservice "github.com/openpost/backend/internal/services/analytics"
	botingressservice "github.com/openpost/backend/internal/services/botingress"
	engagementservice "github.com/openpost/backend/internal/services/engagement"
	"github.com/openpost/backend/internal/services/externalwebhooks"
	"github.com/openpost/backend/internal/services/medialifecycle"
	"github.com/openpost/backend/internal/services/mediastore"
	"github.com/openpost/backend/internal/services/mediauploadverify"
	"github.com/openpost/backend/internal/services/notifications"
	"github.com/openpost/backend/internal/services/planningruns"
	"github.com/openpost/backend/internal/services/postmovofeeds"
	"github.com/openpost/backend/internal/services/postmovoplanwatch"
	"github.com/openpost/backend/internal/services/postmovopostdelete"
	"github.com/openpost/backend/internal/services/postmovostores"
	"github.com/openpost/backend/internal/services/providerinbox"
	"github.com/openpost/backend/internal/services/providerwrite"
	"github.com/openpost/backend/internal/services/publicationbuilder"
	"github.com/openpost/backend/internal/services/publisher"
	"github.com/openpost/backend/internal/services/publishrecovery"
	"github.com/openpost/backend/internal/services/tokenmanager"
	"github.com/openpost/backend/internal/services/trackedlinks"
	"github.com/openpost/backend/internal/services/videoprocessing"
	"github.com/openpost/backend/internal/services/workspacewebhooks"
	"github.com/openpost/backend/internal/services/youtubeprofile"
	"github.com/uptrace/bun"
)

const (
	// StorageDeleteMaxKeys is the largest storage deletion payload the worker accepts.
	StorageDeleteMaxKeys      = jobregistry.StorageDeleteMaxKeys
	jobTypePublishPublication = jobregistry.TypePublishPublication
	jobTypeMediaCleanup       = jobregistry.TypeMediaCleanup
	jobTypeStorageDelete      = jobregistry.TypeStorageDelete
	jobStatusPending          = jobregistry.StatusPending
	jobStatusProcessing       = jobregistry.StatusProcessing
	jobStatusFailed           = jobregistry.StatusFailed
	jobStatusCompleted        = jobregistry.StatusCompleted

	processingHeartbeat   = jobregistry.StaleProcessingAge / 3
	staleRecoveryInterval = 30 * time.Second
	// IdleSafetyPoll is the longest an idle lane sleeps without a jobs
	// notification. Notifications wake lanes at once; this covers a process
	// without a listener and anything a reconnect could miss.
	IdleSafetyPoll                     = 30 * time.Second
	jobRetentionInterval               = time.Hour
	publicationBuilderUnavailableRetry = time.Minute
	// jobFinalizationTimeout lets a finished job be recorded after its run
	// context ends, so a brief database stall cannot strand it in processing.
	jobFinalizationTimeout = 15 * time.Second
	jobAbandonGrace        = time.Minute
	// heartbeatFailureBudget is how long a worker keeps running without a
	// confirmed heartbeat. Past it, recovery may already treat the lease as
	// stale, so the worker stops rather than run beside a new owner.
	heartbeatFailureBudget = jobregistry.StaleProcessingAge - processingHeartbeat
)

// terminalPublishFailureMarker clears a publication's retry projection in
// the same transaction that fences the job's terminal failure.
type terminalPublishFailureMarker interface {
	MarkTerminalPublishFailure(ctx context.Context, db bun.IDB, jobID, jobType, jobPayload string) error
}

// BackgroundWorker claims pending jobs of its lane. It wakes on the jobs
// notification, at its earliest scheduled job, and at least every interval.
type BackgroundWorker struct {
	jobTypes              []string
	excludedJobTypes      []string
	db                    *bun.DB
	workerID              string
	interval              time.Duration
	services              Services
	terminalPublishMarker terminalPublishFailureMarker
	onIdle                func()
	executors             map[jobregistry.ExecutionKind]jobExecutor
	// jobTimeout returns the execution deadline of a job kind.
	jobTimeout func(string) time.Duration
	// abandonGrace is how long a job past its deadline or lease may take to
	// return before the lane stops waiting for it.
	abandonGrace time.Duration
	// heartbeatTick replaces the heartbeat ticker when set.
	heartbeatTick <-chan time.Time
	// heartbeatInterval replaces processingHeartbeat when positive.
	heartbeatInterval time.Duration
	done              chan struct{}
	quiesce           chan struct{}
	quiesceOnce       sync.Once
}

type jobExecutor func(context.Context, *models.Job) error

// Services supplies the same executors to every lane. The registry restricts
// which kinds each lane can claim.
type Services struct {
	TrackedLinks       trackedlinks.Config
	Publisher          *publisher.Service
	Tokens             *tokenmanager.TokenManager
	Storage            mediastore.BlobStorage
	Analytics          *analyticsservice.Service
	YouTubeProfile     *youtubeprofile.Service
	BotIngress         *botingressservice.Service
	ProviderInbox      *providerinbox.Service
	Engagement         *engagementservice.Service
	Notifications      *notifications.Service
	Video              *videoprocessing.Service
	PublicationBuilder *publicationbuilder.Application
	PlanningRuns       *planningruns.Service
	AccountPreflight   *accountpreflightservice.Service
	ExternalWebhooks   *externalwebhooks.Service
	WorkspaceWebhooks  *workspacewebhooks.Service
	PostDeletes        *postmovopostdelete.Service
	AccountDeletions   *accountdeletion.Service
	PhoneStores        *postmovostores.Service
	PlanWatch          *postmovoplanwatch.Service
	// ReconnectSweep lets posts go on, or fail, that wait for their channel to
	// be reconnected.
	ReconnectSweep func(context.Context) error
}

type jobTypeHandler interface {
	HandleJob(ctx context.Context, jobType, payload string) error
}

type payloadHandler interface {
	HandleJob(ctx context.Context, payload string) error
}

func byType(handler jobTypeHandler) jobExecutor {
	return func(ctx context.Context, job *models.Job) error { return handler.HandleJob(ctx, job.Type, job.Payload) }
}

func byPayload(handler payloadHandler) jobExecutor {
	return func(ctx context.Context, job *models.Job) error { return handler.HandleJob(ctx, job.Payload) }
}

// Check concrete pointers before converting them to handler interfaces:
// an interface holding a typed nil would pass a nil check.
func (w *BackgroundWorker) registerExecutors() {
	s := w.services
	add := func(kind jobregistry.ExecutionKind, configured bool, executor jobExecutor) {
		if configured {
			w.executors[kind] = executor
		}
	}
	add(jobregistry.ExecutePublishPublication, s.Publisher != nil, func(ctx context.Context, job *models.Job) error {
		return s.Publisher.HandlePublishPublicationJob(ctx, job.Payload)
	})
	add(jobregistry.ExecuteRefreshToken, s.Tokens != nil, func(ctx context.Context, job *models.Job) error {
		return w.handleRefreshTokenJob(ctx, job.Payload)
	})
	add(jobregistry.ExecuteMediaCleanup, s.Storage != nil, func(ctx context.Context, job *models.Job) error {
		return w.handleMediaCleanup(ctx, job.Payload)
	})
	add(jobregistry.ExecuteMediaUploadVerify, s.Storage != nil, func(ctx context.Context, job *models.Job) error {
		return mediauploadverify.HandleJob(ctx, w.db, s.Storage, job)
	})
	add(jobregistry.ExecuteStorageDelete, s.Storage != nil, func(ctx context.Context, job *models.Job) error {
		return w.handleStorageDelete(ctx, job.Payload)
	})
	add(jobregistry.ExecuteTrackedLinkSweep, true, func(ctx context.Context, _ *models.Job) error {
		return trackedlinks.NewService(w.db, s.TrackedLinks).Sweep(ctx)
	})
	add(jobregistry.ExecutePostmovoFeeds, true, byPayload(postmovofeeds.New(w.db, postmovofeeds.NewHTTPReader())))
	add(jobregistry.ExecuteAnalytics, s.Analytics != nil, byType(s.Analytics))
	add(jobregistry.ExecuteYouTubeProfile, s.YouTubeProfile != nil, byType(s.YouTubeProfile))
	add(jobregistry.ExecuteBotIngress, s.BotIngress != nil, byType(s.BotIngress))
	add(jobregistry.ExecuteProviderInbox, s.ProviderInbox != nil, byPayload(s.ProviderInbox))
	add(jobregistry.ExecuteEngagement, s.Engagement != nil, byType(s.Engagement))
	add(jobregistry.ExecuteNotification, s.Notifications != nil, byType(s.Notifications))
	add(jobregistry.ExecuteVideo, s.Video != nil, byType(s.Video))
	add(jobregistry.ExecutePlanningRun, s.PlanningRuns != nil, byPayload(s.PlanningRuns))
	add(jobregistry.ExecuteScheduledAccountCheck, s.AccountPreflight != nil, func(ctx context.Context, job *models.Job) error {
		return s.AccountPreflight.HandleJob(ctx, job.Type)
	})
	add(jobregistry.ExecuteExternalWebhook, s.ExternalWebhooks != nil, byPayload(s.ExternalWebhooks))
	add(jobregistry.ExecutePostmovoWebhooks, s.WorkspaceWebhooks != nil, byPayload(s.WorkspaceWebhooks))
	add(jobregistry.ExecutePostmovoPostDelete, s.PostDeletes != nil, byPayload(s.PostDeletes))
	add(jobregistry.ExecutePostmovoAccounts, s.AccountDeletions != nil, func(ctx context.Context, _ *models.Job) error {
		return s.AccountDeletions.RunRequested(ctx)
	})
	// Without plans or stores there is nothing to check, and the job says so.
	add(jobregistry.ExecutePostmovoStoreCheck, true, func(ctx context.Context, _ *models.Job) error {
		return s.PhoneStores.Check(ctx)
	})
	add(jobregistry.ExecutePostmovoPlans, true, byType(s.PlanWatch))
	add(jobregistry.ExecutePostmovoReconnects, s.ReconnectSweep != nil, func(ctx context.Context, _ *models.Job) error {
		return s.ReconnectSweep(ctx)
	})
	// Builds and suggestions always have an executor: without their runtime
	// they fail with a retryable unavailable error instead of stalling the lane.
	add(jobregistry.ExecutePublicationBuild, true, func(ctx context.Context, job *models.Job) error {
		if s.PublicationBuilder == nil {
			return publicationbuilder.ErrRuntimeUnavailable
		}
		return s.PublicationBuilder.HandleJob(ctx, job.Type, job.Payload)
	})
}

// executeJobGuarded runs one job, converting panics into durable failures.
// Without this boundary a panicking job would take down the worker before
// any failure could be recorded.
func (w *BackgroundWorker) executeJobGuarded(ctx context.Context, job *models.Job) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = deliveryfailure.RecoveredPanic(recovered)
		}
	}()
	return w.executeJob(ctx, job)
}

// NewWorker returns a worker that claims every job kind with the executors
// its services provide. SetLane narrows the claim scope.
func NewWorker(db *bun.DB, id string, interval time.Duration, services Services) *BackgroundWorker {
	w := &BackgroundWorker{
		db:           db,
		workerID:     id,
		interval:     interval,
		services:     services,
		executors:    map[jobregistry.ExecutionKind]jobExecutor{},
		jobTimeout:   jobregistry.Timeout,
		abandonGrace: jobAbandonGrace,
		done:         make(chan struct{}),
		quiesce:      make(chan struct{}),
	}
	if services.Publisher != nil {
		w.terminalPublishMarker = services.Publisher
	}
	w.registerExecutors()
	return w
}

// ValidateExecutors checks the claim scope before the worker touches the queue.
func (w *BackgroundWorker) ValidateExecutors() error {
	var missing []string
	for _, kind := range w.jobTypes {
		if _, ok := jobregistry.Lookup(kind); !ok {
			return fmt.Errorf("worker %s: unknown job type %q", w.workerID, kind)
		}
	}
	for _, definition := range jobregistry.Definitions() {
		if w.inLane(definition.Type) && w.executors[definition.Execution] == nil {
			missing = append(missing, definition.Type)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("worker %s: missing executors for %s", w.workerID, strings.Join(missing, ", "))
	}
	return nil
}

func (w *BackgroundWorker) Start(ctx context.Context) {
	defer close(w.done)
	if err := w.ValidateExecutors(); err != nil {
		log.Printf("Cannot start worker: %v", err)
		return
	}
	// Subscribe before the first claim so a job committed in between wakes us.
	jobs := pgnotify.Of(w.db).Subscribe(pgnotify.ChannelJobs, w.inLane)
	defer jobs.Close()

	log.Printf("Worker %s started; idle safety poll every %v\n", w.workerID, w.interval)
	if w.isQuiescing() {
		return
	}
	maintenanceCtx, stopMaintenance := context.WithCancel(ctx)
	maintenanceDone := make(chan struct{})
	go func() {
		defer close(maintenanceDone)
		w.runMaintenance(maintenanceCtx)
	}()
	defer func() {
		stopMaintenance()
		<-maintenanceDone
	}()
	if len(w.jobTypes) == 0 {
		w.ensureMediaLifecycleJobs(ctx)
		w.ensureQueueReminderSweepJob(ctx)
	}
	w.processDueJobs(ctx)

	for {
		idle := time.NewTimer(w.idleWait(ctx))
		if w.onIdle != nil {
			w.onIdle()
		}
		select {
		case <-ctx.Done():
			idle.Stop()
			log.Printf("Worker %s shutting down\n", w.workerID)
			return
		case <-w.quiesce:
			idle.Stop()
			log.Printf("Worker %s drained\n", w.workerID)
			return
		case <-jobs.C:
		case <-idle.C:
		}
		idle.Stop()
		w.processDueJobs(ctx)
	}
}

// idleWait is how long an idle lane sleeps when no notification arrives: until
// its earliest scheduled job, capped by the safety poll that covers a missing
// listener. A due job this lane could not claim (row-locked elsewhere, or a
// database error) is retried after a second rather than in a tight loop.
func (w *BackgroundWorker) idleWait(ctx context.Context) time.Duration {
	var next sql.NullTime
	query := w.db.NewSelect().Model((*models.Job)(nil)).ColumnExpr("min(run_at)").Where("status = ?", jobStatusPending)
	if err := scopeToLane(w, query).Scan(ctx, &next); err != nil || !next.Valid {
		return w.interval
	}
	wait := time.Until(next.Time)
	if wait <= 0 {
		return min(time.Second, w.interval)
	}
	return min(wait, w.interval)
}

// Quiesce stops the worker from claiming another job. A job already running is
// allowed to finish so its durable status can be committed safely.
func (w *BackgroundWorker) Quiesce() {
	w.quiesceOnce.Do(func() { close(w.quiesce) })
}

// Wait waits until the worker has drained or the caller's termination budget
// expires.
func (w *BackgroundWorker) Wait(ctx context.Context) error {
	select {
	case <-w.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Stop preserves the old blocking API for callers outside the process runner.
func (w *BackgroundWorker) Stop() {
	w.Quiesce()
	_ = w.Wait(context.Background())
}

func (w *BackgroundWorker) isQuiescing() bool {
	select {
	case <-w.quiesce:
		return true
	default:
		return false
	}
}

func (w *BackgroundWorker) processDueJobs(ctx context.Context) {
	if w.isQuiescing() {
		return
	}
	for {
		if w.isQuiescing() {
			return
		}
		if !w.processNextJobIfAvailable(ctx) {
			return
		}
	}
}

// inLane reports whether this worker claims jobs of the given type.
func (w *BackgroundWorker) inLane(jobType string) bool {
	for _, excluded := range w.excludedJobTypes {
		if excluded == jobType {
			return false
		}
	}
	if len(w.jobTypes) == 0 {
		return true
	}
	for _, included := range w.jobTypes {
		if included == jobType {
			return true
		}
	}
	return false
}

func (w *BackgroundWorker) laneTypes(jobTypes []string) []string {
	scoped := make([]string, 0, len(jobTypes))
	for _, jobType := range jobTypes {
		if w.inLane(jobType) {
			scoped = append(scoped, jobType)
		}
	}
	return scoped
}

type typeFilteredQuery[Q any] interface {
	Where(string, ...any) Q
}

// scopeToLane limits a jobs query to the types this worker claims, so a lane
// worker recovers its own stale leases and never another lane's.
func scopeToLane[Q typeFilteredQuery[Q]](w *BackgroundWorker, query Q) Q {
	if len(w.jobTypes) > 0 {
		query = query.Where("type IN (?)", bun.List(w.jobTypes))
	}
	if len(w.excludedJobTypes) > 0 {
		query = query.Where("type NOT IN (?)", bun.List(w.excludedJobTypes))
	}
	return query
}

// runMaintenance recovers this lane's stale leases beside the lane, so a long
// job cannot delay the recovery of a crashed one. The general lane also owns
// retention of finished jobs.
func (w *BackgroundWorker) runMaintenance(ctx context.Context) {
	recovery := time.NewTicker(staleRecoveryInterval)
	defer recovery.Stop()
	ownsRetention := len(w.jobTypes) == 0
	var retentionTicks <-chan time.Time
	if ownsRetention {
		retention := time.NewTicker(jobRetentionInterval)
		defer retention.Stop()
		retentionTicks = retention.C
	}
	w.recoverStaleJobs(ctx)
	if ownsRetention {
		w.pruneFinishedJobs(ctx)
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-w.quiesce:
			return
		case <-recovery.C:
			w.recoverStaleJobs(ctx)
		case <-retentionTicks:
			w.pruneFinishedJobs(ctx)
		}
	}
}

func (w *BackgroundWorker) pruneFinishedJobs(ctx context.Context) {
	pruned, err := jobregistry.PruneFinishedJobs(ctx, w.db, time.Now().UTC())
	if err != nil && ctx.Err() == nil {
		log.Printf("[Worker %s] failed to prune finished jobs: %v\n", w.workerID, err)
	}
	if pruned > 0 {
		log.Printf("[Worker %s] pruned %d finished job(s) past retention\n", w.workerID, pruned)
	}
	runs, err := planningruns.PruneFinished(ctx, w.db, time.Now().UTC())
	if err != nil && ctx.Err() == nil {
		log.Printf("[Worker %s] failed to prune finished planning runs: %v\n", w.workerID, err)
	}
	if runs > 0 {
		log.Printf("[Worker %s] pruned %d finished planning run(s) past retention\n", w.workerID, runs)
	}
}

// recoverStaleJobs applies each job kind's recovery policy to this lane's jobs
// whose lease was last renewed more than jobregistry.StaleProcessingAge ago.
// Recovery isolates each publication job; one it could not recover stays
// processing for the next sweep without blocking unrelated work.
func (w *BackgroundWorker) recoverStaleJobs(ctx context.Context) {
	publicationJobIDs := w.requeueStaleProcessingJobs(ctx)
	if len(publicationJobIDs) == 0 {
		return
	}
	cutoff := time.Now().UTC().Add(-jobregistry.StaleProcessingAge)
	if err := publishrecovery.Recover(ctx, w.db, publicationJobIDs, cutoff); err != nil {
		log.Printf("[Worker %s] failed to recover stale publication jobs: %v\n", w.workerID, err)
	}
}

// requeueStaleProcessingJobs fences and requeues stale jobs and returns the
// stale publication jobs, which recover through their owner.
func (w *BackgroundWorker) requeueStaleProcessingJobs(ctx context.Context) []string {
	cutoff := time.Now().UTC().Add(-jobregistry.StaleProcessingAge)
	protected, err := providerwrite.New(w.db).MarkStaleJobAttempts(ctx, cutoff)
	if err != nil {
		log.Printf("[Worker %s] failed to fence stale provider writes: %v\n", w.workerID, err)
		return nil
	}
	if protected > 0 {
		log.Printf("[Worker %s] marked %d stale provider write attempt(s) ambiguous before recovery\n", w.workerID, protected)
	}
	if err := w.failAmbiguousStaleJobs(ctx, cutoff); err != nil {
		log.Printf("[Worker %s] failed to fence ambiguous stale jobs: %v\n", w.workerID, err)
		return nil
	}
	for _, jobType := range w.laneTypes(jobregistry.TypesByRecovery(jobregistry.RecoverySupersedeSweep)) {
		definition, _ := jobregistry.Lookup(jobType)
		result, supersedeErr := w.db.NewUpdate().
			Model((*models.Job)(nil)).
			Set("status = ?", jobStatusCompleted).
			Set("last_error = ?", definition.RecoveryMessage).
			Set("locked_at = NULL").
			Set("locked_by = ''").
			Where("type = ? AND status = ?", jobType, jobStatusProcessing).
			Where("locked_at IS NOT NULL AND locked_at <= ?", cutoff).
			Where("EXISTS (SELECT 1 FROM jobs AS queued_sweep WHERE queued_sweep.type = ? AND queued_sweep.status = ?)", jobType, jobStatusPending).
			Exec(ctx)
		if supersedeErr != nil {
			log.Printf("[Worker %s] failed to supersede stale %s job: %v\n", w.workerID, jobType, supersedeErr)
			return nil
		}
		if rows, rowsErr := result.RowsAffected(); rowsErr == nil && rows > 0 {
			log.Printf("[Worker %s] superseded %d stale %s job(s)\n", w.workerID, rows, jobType)
		}
	}

	var requeuedPublicationJobIDs []string
	if len(w.laneTypes(jobregistry.TypesByRecovery(jobregistry.RecoveryReconcilePublication))) > 0 {
		requeuedPublicationJobIDs, err = publishrecovery.StaleJobIDs(ctx, w.db, cutoff)
		if err != nil {
			log.Printf("[Worker %s] failed to identify stale publication jobs: %v\n", w.workerID, err)
			return nil
		}
	}

	result, err := scopeToLane(w, w.db.NewUpdate().
		Model((*models.Job)(nil))).
		Set("status = ?", jobStatusPending).
		Set("locked_at = NULL").
		Set("locked_by = ''").
		Where("type NOT IN (?)", bun.List(append(
			jobregistry.TypesByRecovery(jobregistry.RecoveryReconcilePublication),
			jobregistry.TypesByRecovery(jobregistry.RecoveryFailAmbiguous)...,
		))).
		Where("status = ?", jobStatusProcessing).
		Where("locked_at IS NOT NULL").
		Where("locked_at <= ?", cutoff).
		Exec(ctx)
	if err != nil {
		log.Printf("[Worker %s] failed to requeue stale processing jobs: %v\n", w.workerID, err)
		return nil
	}
	rows, err := result.RowsAffected()
	if err == nil && rows > 0 {
		log.Printf("[Worker %s] requeued %d stale processing job(s)\n", w.workerID, rows)
	}
	return requeuedPublicationJobIDs
}

func (w *BackgroundWorker) failAmbiguousStaleJobs(ctx context.Context, cutoff time.Time) error {
	for _, jobType := range w.laneTypes(jobregistry.TypesByRecovery(jobregistry.RecoveryFailAmbiguous)) {
		definition, _ := jobregistry.Lookup(jobType)
		var jobs []models.Job
		if err := w.db.NewSelect().Model(&jobs).
			Where("type = ? AND status = ? AND locked_at IS NOT NULL AND locked_at <= ?", jobType, jobStatusProcessing, cutoff).
			Scan(ctx); err != nil {
			return err
		}
		for _, job := range jobs {
			if _, err := w.db.NewUpdate().Model((*models.Job)(nil)).
				Set("status = ?", jobStatusFailed).
				Set("last_error = ?", definition.RecoveryMessage).
				Set("locked_at = NULL").
				Set("locked_by = ''").
				Where("id = ? AND status = ? AND locked_by = ?", job.ID, jobStatusProcessing, job.LockedBy).
				Where("lease_generation=?", job.LeaseGeneration).
				Where("locked_at IS NOT NULL AND locked_at <= ?", cutoff).
				Exec(ctx); err != nil {
				return err
			}
		}
	}
	return nil
}

func (w *BackgroundWorker) processNextJobIfAvailable(ctx context.Context) bool {
	job := new(models.Job)

	err := w.db.NewRaw(`
		WITH next_job AS (
			SELECT id
			FROM jobs
			WHERE status = ? AND run_at <= CURRENT_TIMESTAMP AND (? OR type IN (?)) AND (? OR type NOT IN (?))
			ORDER BY run_at ASC, id ASC
			FOR UPDATE SKIP LOCKED
			LIMIT 1
		)
		UPDATE jobs
		SET status = ?, locked_at = CURRENT_TIMESTAMP, locked_by = ?, lease_generation = lease_generation + 1
		FROM next_job
		WHERE jobs.id = next_job.id AND jobs.status = ?
		RETURNING jobs.*
	`, jobStatusPending, len(w.jobTypes) == 0, bun.List(w.jobTypes), len(w.excludedJobTypes) == 0, bun.List(w.excludedJobTypes), jobStatusProcessing, w.workerID, jobStatusPending).Scan(ctx, job)

	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			log.Printf("[Worker %s] database error polling for jobs: %v\n", w.workerID, err)
		}
		return false
	}

	w.handleLockedJob(ctx, job)
	return true
}

func (w *BackgroundWorker) handleLockedJob(ctx context.Context, job *models.Job) {
	log.Printf("[Worker %s] processing job: %s (Type: %s)\n", w.workerID, job.ID, job.Type)

	owned, processErr := w.runLeasedJob(ctx, job)
	if !owned {
		return
	}
	finalizeCtx, cancelFinalize := workerFinalizationContext(ctx)
	defer cancelFinalize()

	if processErr != nil {
		w.finishFailedJob(finalizeCtx, job, processErr)
		return
	}
	if definition, ok := jobregistry.Lookup(job.Type); ok && definition.Recurrence > 0 {
		nextRun := time.Now().UTC().Add(definition.Recurrence)
		result, dbErr := w.db.NewUpdate().Model((*models.Job)(nil)).
			Set("status = ?", jobStatusPending).
			Set("attempts = 0").
			Set("last_error = ''").
			Set("run_at = ?", nextRun).
			Set("locked_at = NULL").
			Set("locked_by = ''").
			Where("id = ? AND status = ? AND locked_by = ?", job.ID, jobStatusProcessing, w.workerID).
			Where("lease_generation=?", job.LeaseGeneration).
			Exec(finalizeCtx)
		if dbErr != nil {
			log.Printf("[Worker %s] failed to reschedule recurring job %s: %v\n", w.workerID, job.ID, dbErr)
			return
		}
		if rows, rowsErr := result.RowsAffected(); rowsErr != nil {
			log.Printf("[Worker %s] failed to inspect reschedule of recurring job %s: %v\n", w.workerID, job.ID, rowsErr)
		} else if rows == 1 {
			log.Printf("[Worker %s] recurring job %s scheduled for %s\n", w.workerID, job.ID, nextRun.Format(time.RFC3339))
		}
		return
	}

	result, dbErr := w.db.NewUpdate().Model((*models.Job)(nil)).
		Set("status = ?", jobStatusCompleted).
		Set("locked_at = NULL").
		Set("locked_by = ''").
		Where("id = ? AND status = ? AND locked_by = ?", job.ID, jobStatusProcessing, w.workerID).
		Where("lease_generation=?", job.LeaseGeneration).
		Exec(finalizeCtx)
	if dbErr != nil {
		log.Printf("[Worker %s] failed to mark job %s as completed: %v\n", w.workerID, job.ID, dbErr)
		return
	}
	if rows, rowsErr := result.RowsAffected(); rowsErr != nil {
		log.Printf("[Worker %s] failed to inspect completion of job %s: %v\n", w.workerID, job.ID, rowsErr)
	} else if rows == 1 {
		log.Printf("[Worker %s] job %s completed successfully\n", w.workerID, job.ID)
	}
}

// runLeasedJob executes one claimed job under its registered deadline while a
// heartbeat renews its lease. The heartbeat stops at the deadline, so a job
// that outlives it lets its lease expire for recovery. owned is false when the
// attempt must not be finalized: its lease moved to another worker, or it
// ignored cancellation and the lane stopped waiting for it.
func (w *BackgroundWorker) runLeasedJob(ctx context.Context, job *models.Job) (owned bool, processErr error) {
	timeout := w.jobTimeout(job.Type)
	deadlineCtx, cancelDeadline := context.WithTimeoutCause(ctx, timeout, errJobDeadline)
	defer cancelDeadline()
	jobCtx, cancelJob := context.WithCancelCause(deadlineCtx)
	defer cancelJob(nil)

	heartbeatCtx, stopHeartbeat := context.WithCancel(jobCtx)
	defer stopHeartbeat()
	heartbeatDone := make(chan struct{})
	go func() {
		defer close(heartbeatDone)
		w.heartbeatJobLock(heartbeatCtx, job, cancelJob)
	}()
	result := make(chan error, 1)
	go func() { result <- w.executeJobGuarded(jobCtx, job) }()

	select {
	case processErr = <-result:
	case <-jobCtx.Done():
		grace := time.NewTimer(w.abandonGrace)
		select {
		case processErr = <-result:
			grace.Stop()
		case <-grace.C:
			stopHeartbeat()
			<-heartbeatDone
			log.Printf("[Worker %s] job %s did not stop within %s of %v; leaving its lease to expire\n",
				w.workerID, job.ID, w.abandonGrace, context.Cause(jobCtx))
			return false, nil
		}
	}
	stopHeartbeat()
	<-heartbeatDone

	switch cause := context.Cause(jobCtx); {
	case errors.Is(cause, errJobLeaseLost):
		log.Printf("[Worker %s] job %s lost its lease; the new owner finalizes it\n", w.workerID, job.ID)
		return false, nil
	case processErr != nil && errors.Is(cause, errJobDeadline):
		processErr = fmt.Errorf("%w (%s): %w", errJobDeadline, timeout, processErr)
	}
	return true, processErr
}

func workerFinalizationContext(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), jobFinalizationTimeout)
}

//nolint:gocyclo // Durable retry, fencing, and terminal persistence share this transaction-aware path.
func (w *BackgroundWorker) finishFailedJob(ctx context.Context, job *models.Job, processErr error) {
	log.Printf("[Worker %s] job %s failed\n", w.workerID, job.ID)
	failure := w.classifyJobFailure(ctx, job, processErr)
	if !failure.preserveAttempts {
		job.Attempts++
	}
	definition, registered := jobregistry.Lookup(job.Type)
	switch {
	case failure.preserveAttempts:
		job.Status = jobStatusPending
		job.RunAt = time.Now().UTC().Add(failure.retryAfter)
	case registered && definition.Recurrence > 0 && failure.retryable && job.Attempts >= job.MaxAttempts:
		job.Status = jobStatusPending
		job.Attempts = 0
		job.RunAt = time.Now().UTC().Add(definition.Recurrence)
	case !failure.retryable || job.Attempts >= job.MaxAttempts:
		job.Status = jobStatusFailed
	default:
		job.Status = jobStatusPending
		jitter := float64((time.Now().UnixNano()%401)-200) / 1000
		backoff := deliveryfailure.RetryDelay(job.Attempts, failure.retryAfter, jitter)
		job.RunAt = time.Now().Add(backoff).UTC()
	}
	job.LastError = failure.message

	persistFailure := func(db bun.IDB) (int64, error) {
		result, err := db.NewUpdate().Model((*models.Job)(nil)).
			Set("status = ?", job.Status).
			Set("attempts = ?", job.Attempts).
			Set("last_error = ?", job.LastError).
			Set("run_at = ?", job.RunAt).
			Set("locked_at = NULL").
			Set("locked_by = ''").
			Where("id = ? AND status = ? AND locked_by = ?", job.ID, jobStatusProcessing, w.workerID).
			Where("lease_generation=?", job.LeaseGeneration).
			Exec(ctx)
		if err != nil {
			return 0, err
		}
		return result.RowsAffected()
	}

	var rows int64
	var dbErr error
	// Domain projections of this failure commit with the lease-fenced job
	// write, so an attempt that lost its lease cannot change them.
	var projectFailure func(context.Context, bun.IDB) error
	switch {
	case job.Status == jobStatusFailed && job.Type == jobregistry.TypePublicationBuild && w.services.PublicationBuilder != nil:
		projectFailure = func(txCtx context.Context, tx bun.IDB) error {
			return w.services.PublicationBuilder.MarkTerminalJobFailure(txCtx, tx, job.Payload)
		}
	case job.Status == jobStatusFailed && job.Type == jobregistry.TypePlanningRun && w.services.PlanningRuns != nil:
		projectFailure = func(txCtx context.Context, tx bun.IDB) error {
			return w.services.PlanningRuns.MarkTerminalJobFailure(txCtx, tx, job.Payload)
		}
	case job.Status == jobStatusFailed && job.Type == jobregistry.TypePublishPublication && w.terminalPublishMarker != nil:
		projectFailure = func(txCtx context.Context, tx bun.IDB) error {
			return w.terminalPublishMarker.MarkTerminalPublishFailure(txCtx, tx, job.ID, job.Type, job.Payload)
		}
	case job.Status == jobStatusPending && !failure.preserveAttempts && registered && definition.Failure == jobregistry.FailurePublish && w.services.Publisher != nil:
		projectFailure = func(txCtx context.Context, tx bun.IDB) error {
			return w.services.Publisher.UpdateJobRetryAt(txCtx, tx, job.ID, job.Type, job.Payload, job.RunAt)
		}
	}
	if projectFailure != nil {
		dbErr = w.db.RunInTx(ctx, &sql.TxOptions{}, func(txCtx context.Context, tx bun.Tx) error {
			var err error
			rows, err = persistFailure(tx)
			if err != nil || rows == 0 {
				return err
			}
			return projectFailure(txCtx, tx)
		})
	} else {
		rows, dbErr = persistFailure(w.db)
	}
	if dbErr != nil {
		log.Printf("[Worker %s] failed to update job %s status: %v\n", w.workerID, job.ID, dbErr)
		return
	}
	if rows == 0 {
		// Another worker owns this job now; its outcome is not ours to report.
		log.Printf("[Worker %s] job %s lease was lost before its failure was recorded\n", w.workerID, job.ID)
		return
	}
	if job.Status == jobStatusFailed {
		log.Printf("[Worker %s] job %s failed: %s\n", w.workerID, job.ID, failure.message)
	}
}

type classifiedJobFailure struct {
	retryable        bool
	retryAfter       time.Duration
	message          string
	preserveAttempts bool
}

func (w *BackgroundWorker) classifyJobFailure(ctx context.Context, job *models.Job, processErr error) classifiedJobFailure {
	if continuation, ok := classifyJobContinuation(processErr); ok {
		return continuation
	}
	if job.Type == jobregistry.TypePublicationBuild {
		return classifyPublicationBuildFailure(processErr)
	}
	result := classifiedJobFailure{retryable: true, message: processErr.Error()}
	definition, ok := jobregistry.Lookup(job.Type)
	if !ok {
		return result
	}
	switch definition.Failure {
	case jobregistry.FailurePublish:
		failure := deliveryfailure.Classify(processErr)
		result.retryable = failure.Retryable
		result.retryAfter = failure.RetryAfter
		result.message = failure.Message
		var directed *publisher.RetryableError
		if errors.As(processErr, &directed) {
			result.retryable = true
			result.retryAfter = directed.Failure.RetryAfter
			result.message = directed.Failure.Message
		}
	case jobregistry.FailureProviderRead:
		failure := deliveryfailure.Classify(processErr)
		result.retryable = failure.Retryable || failure.Kind == deliveryfailure.KindUnknown
		result.retryAfter = failure.RetryAfter
		result.message = definition.FailureMessage
		if definition.Recovery == jobregistry.RecoverySupersedeSweep && w.hasPendingSuccessor(ctx, job.Type, job.ID) {
			result.retryable = false
			result.message = definition.RecoveryMessage
		}
	case jobregistry.FailureProviderWrite:
		result.retryable = false
		result.message = definition.FailureMessage
	case jobregistry.FailureMediaCleanup:
		result.retryable = !jobregistry.IsInvalidPayload(processErr)
	}
	return result
}

func classifyPublicationBuildFailure(processErr error) classifiedJobFailure {
	switch {
	case errors.Is(processErr, publicationbuilder.ErrRuntimeUnavailable):
		return classifiedJobFailure{retryable: true, retryAfter: publicationBuilderUnavailableRetry, message: "Publication Builder is temporarily unavailable. PostMovo will retry when it is configured.", preserveAttempts: true}
	case errors.Is(processErr, publicationbuilder.ErrTooManyActiveBuilds):
		return classifiedJobFailure{retryable: true, retryAfter: publicationBuilderUnavailableRetry, message: "Publication Builder is waiting for an active build slot.", preserveAttempts: true}
	case errors.Is(processErr, publicationbuilder.ErrBuildLeaseActive):
		return classifiedJobFailure{retryable: true, retryAfter: publicationBuilderUnavailableRetry, message: "Publication Builder is waiting for the active generation lease.", preserveAttempts: true}
	}
	return classifiedJobFailure{retryable: true, message: "Publication Builder could not complete this build. PostMovo will retry when possible."}
}

func classifyJobContinuation(processErr error) (classifiedJobFailure, bool) {
	if retryAfter, pending := providerwrite.IsPending(processErr); pending {
		return classifiedJobFailure{retryable: true, retryAfter: retryAfter, message: "The provider write is awaiting reconciliation. PostMovo will check its outcome before sending again.", preserveAttempts: true}, true
	}
	var directed *publisher.RetryableError
	if errors.As(processErr, &directed) && (directed.Failure.Code == "provider_submission_pending" || directed.Failure.Code == "tiktok_inbox_delivered") {
		return classifiedJobFailure{retryable: true, retryAfter: directed.Failure.RetryAfter, message: directed.Failure.Message, preserveAttempts: true}, true
	}
	if errors.Is(processErr, workspacewebhooks.ErrSending) {
		return classifiedJobFailure{retryable: true, retryAfter: workspacewebhooks.SendingRetry, message: processErr.Error(), preserveAttempts: true}, true
	}
	return classifiedJobFailure{}, false
}

func (w *BackgroundWorker) hasPendingSuccessor(ctx context.Context, jobType, excludeID string) bool {
	exists, err := w.db.NewSelect().
		Model((*models.Job)(nil)).
		Where("type = ? AND status = ? AND id != ?", jobType, jobStatusPending, excludeID).
		Exists(ctx)
	if err != nil {
		log.Printf("[Worker %s] failed to inspect queued %s successor: %v\n", w.workerID, jobType, err)
		return false
	}
	return exists
}

// heartbeatJobLock renews the job's lease until ctx ends. When the fenced
// renewal finds no row, another worker owns the job, so it cancels the running
// attempt instead of letting it repeat side effects the new owner performs.
// It also cancels the attempt once the lease has gone unconfirmed long enough
// that recovery may hand the job to another worker.
func (w *BackgroundWorker) heartbeatJobLock(ctx context.Context, job *models.Job, loseLease context.CancelCauseFunc) {
	interval := w.heartbeatInterval
	if interval <= 0 {
		interval = processingHeartbeat
	}
	ticks := w.heartbeatTick
	if ticks == nil {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		ticks = ticker.C
	}
	// Enforce the unconfirmed-lease budget independently of heartbeat ticks so
	// a stalled DB call or tick alignment cannot let execution run past the
	// stale-recovery cutoff.
	budget := heartbeatFailureBudget
	if budget <= 0 || budget >= jobregistry.StaleProcessingAge {
		budget = jobregistry.StaleProcessingAge - interval
	}
	deadline := time.AfterFunc(budget, func() {
		log.Printf("[Worker %s] stopping job %s: lease renewal budget (%s) elapsed\n", w.workerID, job.ID, budget)
		loseLease(errJobLeaseUnrenewed)
	})
	defer deadline.Stop()
	lastRenewed := time.Now()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticks:
			result, err := w.db.NewUpdate().
				Model((*models.Job)(nil)).
				Set("locked_at = ?", time.Now().UTC()).
				Where("id = ? AND status = ? AND locked_by = ?", job.ID, jobStatusProcessing, w.workerID).
				Where("lease_generation=?", job.LeaseGeneration).
				Exec(ctx)
			var affected int64
			if err == nil {
				affected, err = result.RowsAffected()
			}
			if ctx.Err() != nil {
				return
			}
			if err != nil {
				log.Printf("[Worker %s] failed to heartbeat job %s: %v\n", w.workerID, job.ID, err)
				if time.Since(lastRenewed) >= budget {
					log.Printf("[Worker %s] stopping job %s: its lease has not been renewed for %s\n", w.workerID, job.ID, time.Since(lastRenewed).Round(time.Second))
					loseLease(errJobLeaseUnrenewed)
					return
				}
				continue
			}
			if affected == 0 {
				loseLease(errJobLeaseLost)
				return
			}
			lastRenewed = time.Now()
			deadline.Reset(budget)
		}
	}
}

func (w *BackgroundWorker) executeJob(ctx context.Context, job *models.Job) error {
	ctx = publisher.WithJobExecution(ctx, job.ID, job.Attempts, job.LockedAt, job.LeaseGeneration)
	definition, ok := jobregistry.Lookup(job.Type)
	if !ok {
		return fmt.Errorf("unsupported job type %q", job.Type)
	}
	executor := w.executors[definition.Execution]
	if executor == nil {
		return fmt.Errorf("job type %q has no configured executor", job.Type)
	}
	return executor(ctx, job)
}

func (w *BackgroundWorker) handleStorageDelete(ctx context.Context, payload string) error {
	if w.services.Storage == nil {
		return fmt.Errorf("storage is not configured")
	}
	var cleanup jobregistry.StorageDeletePayload
	if err := json.Unmarshal([]byte(payload), &cleanup); err != nil {
		return fmt.Errorf("decode storage deletion payload: %w", err)
	}
	if len(cleanup.Keys) == 0 || len(cleanup.Keys) > StorageDeleteMaxKeys || len(cleanup.MultipartUploads) > len(cleanup.Keys) {
		return fmt.Errorf("storage deletion payload must contain 1 to 10000 keys")
	}
	validKey := func(key string) bool {
		key = filepath.Clean(key)
		return key != "." && !filepath.IsAbs(key) && key != ".." && !strings.HasPrefix(key, ".."+string(filepath.Separator))
	}
	if err := w.abortMultipartUploads(ctx, cleanup.MultipartUploads, validKey); err != nil {
		return err
	}
	for _, key := range cleanup.Keys {
		if !validKey(key) {
			return fmt.Errorf("storage deletion payload contains an invalid key")
		}
		key = filepath.Clean(key)
		if err := w.services.Storage.Delete(ctx, key); err != nil {
			return fmt.Errorf("delete storage object %q: %w", key, err)
		}
	}
	return nil
}

// abortMultipartUploads releases incomplete storage uploads before their
// object keys are deleted. Storage without multipart uploads has none.
func (w *BackgroundWorker) abortMultipartUploads(ctx context.Context, uploads []jobregistry.StorageMultipartUpload, validKey func(string) bool) error {
	multipart, ok := w.services.Storage.(mediastore.MultipartUploadStorage)
	for _, upload := range uploads {
		if !validKey(upload.Key) || strings.TrimSpace(upload.UploadID) == "" {
			return fmt.Errorf("storage deletion payload contains an invalid multipart upload")
		}
		if !ok {
			continue
		}
		if err := multipart.AbortMultipartUpload(ctx, filepath.Clean(upload.Key), upload.UploadID); err != nil {
			return fmt.Errorf("abort multipart upload for %q: %w", upload.Key, err)
		}
	}
	return nil
}

func (w *BackgroundWorker) handleRefreshTokenJob(ctx context.Context, payload string) error {
	if w.services.Tokens == nil {
		return fmt.Errorf("token refresh is not configured")
	}

	target, err := tokenmanager.ParseRefreshJobPayload(payload)
	if err != nil {
		return err
	}
	if target.GrantID != "" {
		_, err = w.services.Tokens.ForceRefreshGrant(ctx, target.GrantID)
	} else {
		_, err = w.services.Tokens.ForceRefreshAccessToken(ctx, target.AccountID)
	}
	if tokenmanager.IsObsoleteRefreshTarget(err) {
		return nil
	}
	return err
}

func (w *BackgroundWorker) handleMediaCleanup(ctx context.Context, payload string) error {
	cleanupJob, err := jobregistry.DecodeMediaCleanupPayload(payload)
	if err != nil {
		return err
	}
	return medialifecycle.NewService(w.db, w.services.Storage).Sweep(ctx, cleanupJob.WorkspaceID, time.Now().UTC())
}

func (w *BackgroundWorker) scheduleMediaCleanup(ctx context.Context, workspaceID string) error {
	_, _, err := jobregistry.EnqueueMediaCleanup(ctx, w.db, workspaceID, time.Time{})
	if err != nil {
		log.Printf("Failed to schedule media cleanup for workspace %s: %v", workspaceID, err)
	}
	return err
}

func (w *BackgroundWorker) ensureMediaLifecycleJobs(ctx context.Context) {
	var workspaceIDs []string
	if err := w.db.NewSelect().Model((*models.Workspace)(nil)).Column("id").Scan(ctx, &workspaceIDs); err != nil {
		log.Printf("Failed to list workspaces for media lifecycle scheduling: %v", err)
		return
	}
	for _, workspaceID := range workspaceIDs {
		if err := w.scheduleMediaCleanup(ctx, workspaceID); err != nil {
			log.Printf("Failed to schedule media lifecycle for workspace %s: %v", workspaceID, err)
		}
	}
}

func (w *BackgroundWorker) ensureQueueReminderSweepJob(ctx context.Context) {
	if _, _, err := jobregistry.EnqueueQueueReminderSweep(ctx, w.db, time.Time{}); err != nil {
		log.Printf("Failed to schedule queue reminder sweep: %v", err)
	}
}

var (
	errJobLeaseLost      = errors.New("job lease was lost to another worker")
	errJobLeaseUnrenewed = errors.New("job lease renewal budget elapsed")
	errJobDeadline       = errors.New("job exceeded its execution deadline")
)

// SetLane dedicates this worker to the registered Job kinds of one lane.
func (w *BackgroundWorker) SetLane(lane jobregistry.Lane) {
	if lane == jobregistry.LaneGeneral {
		w.jobTypes = nil
		w.ExcludeJobTypes(jobregistry.TypesOutsideLane(lane)...)
		return
	}
	types := jobregistry.TypesByLane(lane)
	if len(types) == 0 {
		types = []string{string(lane)}
	}
	w.SetJobTypes(types...)
	w.excludedJobTypes = nil
}

// SetJobTypes dedicates this worker to a bounded latency-sensitive lane.
// The ordinary worker excludes those types; claims remain database-atomic.
func (w *BackgroundWorker) SetJobTypes(types ...string) { w.jobTypes = append([]string(nil), types...) }
func (w *BackgroundWorker) ExcludeJobTypes(types ...string) {
	w.excludedJobTypes = append([]string(nil), types...)
}
