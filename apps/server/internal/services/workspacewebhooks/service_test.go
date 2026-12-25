package workspacewebhooks

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
	servicecrypto "github.com/openpost/backend/internal/services/crypto"
	"github.com/openpost/backend/internal/services/externalwebhooks"
	"github.com/openpost/backend/internal/services/notifications"
	"github.com/openpost/backend/internal/testdb"
)

type received struct{ signature, timestamp, delivery, event, body string }

func newTestService(t *testing.T, status int) (*Service, *bun.DB, *httptest.Server, *[]received) {
	t.Helper()
	ctx := context.Background()
	db := testdb.New(t)
	now := time.Now().UTC()
	_, err := db.NewInsert().Model(&models.User{ID: "user-1", Email: "user@example.test", CreatedAt: now}).Exec(ctx)
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.Organization{ID: "org-1", Name: "Hooks", CreatedAt: now, UpdatedAt: now}).Exec(ctx)
	require.NoError(t, err)
	for _, id := range []string{"ws-1", "ws-2"} {
		_, err = db.NewInsert().Model(&models.Workspace{ID: id, OrganizationID: "org-1", Name: id, CreatedAt: now}).Exec(ctx)
		require.NoError(t, err)
	}
	var got []received
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		got = append(got, received{
			signature: r.Header.Get("X-PostMovo-Signature"), timestamp: r.Header.Get("X-PostMovo-Timestamp"),
			delivery: r.Header.Get("X-PostMovo-Delivery"), event: r.Header.Get("X-PostMovo-Event"), body: string(body),
		})
		w.WriteHeader(status)
	}))
	t.Cleanup(server.Close)
	service := New(db, servicecrypto.NewTokenEncryptor("test-webhook-key"))
	service.httpClient = server.Client()
	service.validateURL = func(context.Context, *url.URL) error { return nil }
	return service, db, server, &got
}

func runJobs(t *testing.T, db *bun.DB, service *Service) []error {
	t.Helper()
	var jobs []models.Job
	require.NoError(t, db.NewSelect().Model(&jobs).Where("type = ?", "postmovo_webhook_delivery").Order("created_at ASC").Scan(context.Background()))
	errs := make([]error, 0, len(jobs))
	for _, job := range jobs {
		errs = append(errs, service.HandleJob(context.Background(), job.Payload))
	}
	_, err := db.NewDelete().Model((*models.Job)(nil)).Where("type = ?", "postmovo_webhook_delivery").Exec(context.Background())
	require.NoError(t, err)
	return errs
}

func TestSubscribedEventIsDeliveredSigned(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	service, db, server, got := newTestService(t, http.StatusNoContent)

	webhook, secret, err := service.Create(ctx, "ws-1", "user-1", Endpoint{URL: server.URL, Events: []string{"post.published"}})
	require.NoError(t, err)
	require.Regexp(t, `^whsec_`, secret)
	// Another workspace's endpoint never sees ws-1's events.
	_, _, err = service.Create(ctx, "ws-2", "user-1", Endpoint{URL: server.URL, Events: []string{"post.published"}})
	require.NoError(t, err)

	event := func(id, kind string) models.PublicationLifecycleEvent {
		return models.PublicationLifecycleEvent{ID: id, WorkspaceID: "ws-1", PublicationID: "post-1", Type: kind, Status: "succeeded", MetadataJSON: `{}`, CreatedAt: time.Now().UTC()}
	}
	require.NoError(t, EnqueueEvent(ctx, db, event("event-1", "published")))
	require.NoError(t, EnqueueEvent(ctx, db, event("event-2", "failed")))    // not subscribed
	require.NoError(t, EnqueueEvent(ctx, db, event("event-1", "published"))) // same event again

	errs := runJobs(t, db, service)
	require.Len(t, errs, 1)
	require.NoError(t, errs[0])
	require.Len(t, *got, 1)
	sent := (*got)[0]
	require.Equal(t, "post.published", sent.event)
	require.Contains(t, sent.body, `"id":"event-1"`)
	require.Contains(t, sent.body, `"post_id":"post-1"`)
	require.Equal(t, "v1="+externalwebhooks.Signature(secret, sent.timestamp, sent.body), sent.signature)

	deliveries, err := service.Deliveries(ctx, "ws-1", "", 0)
	require.NoError(t, err)
	require.Len(t, deliveries, 1)
	require.Equal(t, sent.delivery, deliveries[0].ID)
	require.Equal(t, StatusDelivered, deliveries[0].Status)
	require.Equal(t, http.StatusNoContent, deliveries[0].ResponseStatus)
	stored, err := service.Get(ctx, "ws-1", webhook.ID)
	require.NoError(t, err)
	require.False(t, stored.LastDeliveryAt.IsZero())
}

func TestFailedDeliveriesMarkEndpointFailingAndResendRetries(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	service, db, server, got := newTestService(t, http.StatusInternalServerError)
	service.WithNotifications(notifications.NewService(db))
	_, err := db.NewInsert().Model(&models.WorkspaceMember{WorkspaceID: "ws-1", UserID: "user-1", Role: models.WorkspaceRoleAdmin, Status: models.WorkspaceMemberStatusActive}).Exec(ctx)
	require.NoError(t, err)
	webhook, _, err := service.Create(ctx, "ws-1", "user-1", Endpoint{URL: server.URL, Events: []string{"post.failed"}})
	require.NoError(t, err)

	for i := range FailingAfter {
		id := "event-" + string(rune('a'+i))
		require.NoError(t, EnqueueEvent(ctx, db, models.PublicationLifecycleEvent{ID: id, WorkspaceID: "ws-1", Type: "failed", CreatedAt: time.Now().UTC()}))
	}
	for _, err := range runJobs(t, db, service) {
		require.Error(t, err)
	}
	require.Len(t, *got, FailingAfter)
	stored, err := service.Get(ctx, "ws-1", webhook.ID)
	require.NoError(t, err)
	require.True(t, Failing(stored))
	alerts := func() int64 {
		count, err := db.NewSelect().Model((*models.UserNotification)(nil)).
			Where("user_id = ? AND type = ?", "user-1", notifications.TypeWebhookFailing).Count(ctx)
		require.NoError(t, err)
		return count
	}
	// Crossing the threshold alerts the creator once.
	require.EqualValues(t, 1, alerts())

	deliveries, err := service.Deliveries(ctx, "ws-1", webhook.ID, 0)
	require.NoError(t, err)
	require.Len(t, deliveries, FailingAfter)
	require.Equal(t, StatusFailed, deliveries[0].Status)
	require.Equal(t, http.StatusInternalServerError, deliveries[0].ResponseStatus)

	// Another workspace can't resend it.
	_, err = service.Resend(ctx, "ws-2", deliveries[0].ID)
	require.ErrorIs(t, err, ErrNotFound)
	resent, err := service.Resend(ctx, "ws-1", deliveries[0].ID)
	require.NoError(t, err)
	require.Equal(t, StatusPending, resent.Status)
	require.Len(t, runJobs(t, db, service), 1)
	require.Len(t, *got, FailingAfter+1)
	require.EqualValues(t, 1, alerts(), "a longer streak does not alert again")

	// Turning it off cancels what is still queued; turning it on clears the streak.
	off := false
	_, err = service.Update(ctx, "ws-1", webhook.ID, Update{Enabled: &off})
	require.NoError(t, err)
	_, err = service.Resend(ctx, "ws-1", deliveries[0].ID)
	require.NoError(t, err)
	require.NoError(t, runJobs(t, db, service)[0])
	require.Len(t, *got, FailingAfter+1)
	on := true
	stored, err = service.Update(ctx, "ws-1", webhook.ID, Update{Enabled: &on})
	require.NoError(t, err)
	require.False(t, Failing(stored))
}

func TestCreateRejectsBadInput(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	service, _, server, _ := newTestService(t, http.StatusOK)
	_, _, err := service.Create(ctx, "ws-1", "user-1", Endpoint{URL: server.URL, Events: []string{"post.deleted"}})
	require.ErrorIs(t, err, ErrInvalid)
	_, _, err = service.Create(ctx, "ws-1", "user-1", Endpoint{URL: server.URL, Events: nil})
	require.ErrorIs(t, err, ErrInvalid)

	strict := New(service.db, service.encryptor)
	_, _, err = strict.Create(ctx, "ws-1", "user-1", Endpoint{URL: "http://example.com/hook", Events: []string{"post.published"}})
	require.ErrorIs(t, err, ErrInvalid)

	for range MaxWebhooks {
		_, _, err = service.Create(ctx, "ws-1", "user-1", Endpoint{URL: server.URL, Events: []string{"post.published"}})
		require.NoError(t, err)
	}
	_, _, err = service.Create(ctx, "ws-1", "user-1", Endpoint{URL: server.URL, Events: []string{"post.published"}})
	require.ErrorIs(t, err, ErrLimit)
}

func TestChannelDisconnectedReachesSubscribersOncePerBreak(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	service, db, server, got := newTestService(t, http.StatusNoContent)
	_, _, err := service.Create(ctx, "ws-1", "user-1", Endpoint{URL: server.URL, Events: []string{"channel.disconnected"}})
	require.NoError(t, err)
	_, _, err = service.Create(ctx, "ws-1", "user-1", Endpoint{URL: server.URL, Events: []string{"post.published"}})
	require.NoError(t, err)

	channel := models.SocialAccount{ID: "channel-1", WorkspaceID: "ws-1", Platform: "youtube", AccountUsername: "Channel"}
	at := time.Now().UTC()
	require.NoError(t, EnqueueChannelDisconnected(ctx, db, channel, DisconnectExpired, "1", at))
	require.NoError(t, EnqueueChannelDisconnected(ctx, db, channel, DisconnectExpired, "1", at)) // same break again
	require.NoError(t, EnqueueChannelDisconnected(ctx, db, channel, DisconnectedInPostMovo, "2", at))

	errs := runJobs(t, db, service)
	require.Len(t, errs, 2)
	require.Len(t, *got, 2)
	first := (*got)[0]
	require.Equal(t, "channel.disconnected", first.event)
	require.Contains(t, first.body, `"account_id":"channel-1"`)
	require.Contains(t, first.body, `"platform":"youtube"`)
	require.Contains(t, first.body, `"reason":"auth_expired"`)
	require.Contains(t, (*got)[1].body, `"reason":"disconnected"`)
}

func TestResendKeepsOneWaitingJobAndLateAnswersKeepTheResult(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	service, db, server, got := newTestService(t, http.StatusNoContent)
	webhook, _, err := service.Create(ctx, "ws-1", "user-1", Endpoint{URL: server.URL, Events: []string{"post.published"}})
	require.NoError(t, err)
	require.NoError(t, EnqueueEvent(ctx, db, models.PublicationLifecycleEvent{
		ID: "event-1", WorkspaceID: "ws-1", Type: "published", CreatedAt: time.Now().UTC(),
	}))
	load := func() models.WorkspaceWebhookDelivery {
		deliveries, err := service.Deliveries(ctx, "ws-1", webhook.ID, 0)
		require.NoError(t, err)
		require.Len(t, deliveries, 1)
		return deliveries[0]
	}
	jobs := func() []models.Job {
		var rows []models.Job
		require.NoError(t, db.NewSelect().Model(&rows).
			Where("type = ? AND scope_id = ?", "postmovo_webhook_delivery", load().ID).Order("status ASC").Scan(ctx))
		return rows
	}
	deliveryID := load().ID

	// A retry that waits its turn after some failures.
	later := time.Now().UTC().Add(time.Hour)
	_, err = db.NewUpdate().Model((*models.Job)(nil)).Set("attempts = 7").Set("run_at = ?", later).
		Where("scope_id = ?", deliveryID).Exec(ctx)
	require.NoError(t, err)
	const requests = 10
	start := make(chan struct{})
	errs := make(chan error, requests)
	for range requests {
		go func() {
			<-start
			_, err := service.Resend(ctx, "ws-1", deliveryID)
			errs <- err
		}()
	}
	close(start)
	for range requests {
		require.NoError(t, <-errs)
	}
	waiting := jobs()
	require.Len(t, waiting, 1, "resending at once keeps one job")
	require.True(t, waiting[0].RunAt.Before(later))
	require.Zero(t, waiting[0].Attempts)

	// While that attempt is on its way, resending queues exactly one more.
	sending := load()
	_, err = db.NewUpdate().Model(&waiting[0]).Set("status = 'processing'").WherePK().Exec(ctx)
	require.NoError(t, err)
	for range 2 {
		_, err = service.Resend(ctx, "ws-1", deliveryID)
		require.NoError(t, err)
	}
	require.Len(t, jobs(), 2)
	require.Equal(t, sending.UpdatedAt, load().UpdatedAt, "the attempt on its way keeps its record")

	// It arrives although another attempt failed meanwhile; the queued job then
	// has nothing left to send.
	require.NoError(t, service.recordOutcome(ctx, webhook.ID, sending, StatusFailed, answer{status: http.StatusBadGateway}, "first answer"))
	require.NoError(t, service.recordOutcome(ctx, webhook.ID, sending, StatusDelivered, answer{status: http.StatusNoContent}, ""))
	require.NoError(t, service.HandleJob(ctx, waiting[0].Payload))
	require.Empty(t, *got)

	// A late failure changes neither the delivery nor the endpoint's streak.
	require.NoError(t, service.recordOutcome(ctx, webhook.ID, sending, StatusFailed, answer{status: http.StatusInternalServerError}, "late failure"))
	delivered := load()
	require.Equal(t, StatusDelivered, delivered.Status)
	require.Equal(t, http.StatusNoContent, delivered.ResponseStatus)
	require.EqualValues(t, 2, delivered.AttemptCount)
	stored, err := service.Get(ctx, "ws-1", webhook.ID)
	require.NoError(t, err)
	require.Zero(t, stored.ConsecutiveFailures)
}

// queuedDelivery creates a webhook and one message waiting for it.
func queuedDelivery(t *testing.T, service *Service, db *bun.DB, endpoint string) (deliveryID, payload string) {
	t.Helper()
	_, _, err := service.Create(t.Context(), "ws-1", "user-1", Endpoint{URL: endpoint, Events: []string{"post.published"}})
	require.NoError(t, err)
	require.NoError(t, EnqueueEvent(t.Context(), db, models.PublicationLifecycleEvent{
		ID: "event-1", WorkspaceID: "ws-1", Type: "published", CreatedAt: time.Now().UTC(),
	}))
	deliveries, err := service.Deliveries(t.Context(), "ws-1", "", 0)
	require.NoError(t, err)
	require.Len(t, deliveries, 1)
	return deliveries[0].ID, `{"delivery_id":"` + deliveries[0].ID + `"}`
}

func TestAnEndpointThatFailsForADayIsPausedAndSaysWhatItAnswered(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	service, db, _, _ := newTestService(t, http.StatusOK)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, err := io.WriteString(w, "no\x00 room "+strings.Repeat("x", MaxAnswer))
		assert.NoError(t, err)
	}))
	t.Cleanup(server.Close)
	service.httpClient = server.Client()
	service.WithNotifications(notifications.NewService(db))
	now := time.Now().UTC().Truncate(time.Microsecond)
	service.now = func() time.Time { return now }
	deliveryID, payload := queuedDelivery(t, service, db, server.URL)

	for range PauseAfter {
		require.Error(t, service.HandleJob(ctx, payload))
	}
	delivery, webhook, err := service.Delivery(ctx, "ws-1", deliveryID)
	require.NoError(t, err)
	require.True(t, webhook.Enabled, "a short outage pauses nothing")
	require.Equal(t, http.StatusBadGateway, delivery.ResponseStatus)
	require.True(t, strings.HasPrefix(delivery.ResponseBody, "no room xxx"))
	require.LessOrEqual(t, len(delivery.ResponseBody), MaxAnswer)
	_, _, err = service.Delivery(ctx, "ws-2", deliveryID)
	require.ErrorIs(t, err, ErrNotFound)

	now = now.Add(PauseAfterTime)
	require.Error(t, service.HandleJob(ctx, payload))
	webhook, err = service.Get(ctx, "ws-1", webhook.ID)
	require.NoError(t, err)
	require.False(t, webhook.Enabled)
	require.True(t, webhook.PausedAt.Equal(now))
	health, err := service.Healths(ctx, "ws-1")
	require.NoError(t, err)
	require.Equal(t, Health{WebhookID: webhook.ID, Failed: 1}, health[webhook.ID])

	on := true
	webhook, err = service.Update(ctx, "ws-1", webhook.ID, Update{Enabled: &on})
	require.NoError(t, err)
	require.True(t, webhook.Enabled && webhook.PausedAt.IsZero() && webhook.FailingSince.IsZero())
}

func TestResendDuringASlowRequestWaitsForItsAnswer(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		answer   int
		requests int32
	}{
		"it arrives": {answer: http.StatusNoContent, requests: 1},
		"it fails":   {answer: http.StatusBadGateway, requests: 2},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			service, db, _, _ := newTestService(t, http.StatusNoContent)
			arrived, answer := make(chan struct{}), make(chan int)
			var requests atomic.Int32
			slow := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				if requests.Add(1) > 1 {
					w.WriteHeader(http.StatusNoContent)
					return
				}
				close(arrived)
				w.WriteHeader(<-answer)
			}))
			t.Cleanup(slow.Close)
			t.Cleanup(func() { close(answer) })
			service.httpClient = slow.Client()
			deliveryID, payload := queuedDelivery(t, service, db, slow.URL)

			first := make(chan error, 1)
			go func() { first <- service.HandleJob(ctx, payload) }()
			<-arrived
			_, err := db.NewUpdate().Model((*models.Job)(nil)).Set("status = 'processing'").Where("scope_id = ?", deliveryID).Exec(ctx)
			require.NoError(t, err)
			_, err = service.Resend(ctx, "ws-1", deliveryID)
			require.NoError(t, err)
			require.ErrorIs(t, service.HandleJob(ctx, payload), ErrSending)
			require.EqualValues(t, 1, requests.Load(), "the message is on its way once")

			answer <- test.answer
			require.Equal(t, test.answer != http.StatusNoContent, <-first != nil)
			require.NoError(t, service.HandleJob(ctx, payload))
			require.Equal(t, test.requests, requests.Load())
			deliveries, err := service.Deliveries(ctx, "ws-1", "", 0)
			require.NoError(t, err)
			require.Equal(t, StatusDelivered, deliveries[0].Status)
			require.True(t, deliveries[0].SendingUntil.IsZero())
		})
	}
}

// An attempt that outlived its lease, on a server that was asleep for a while.
func TestALateFailureLeavesTheMessageToTheNextAttempt(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	service, db, _, _ := newTestService(t, http.StatusNoContent)
	var slept atomic.Int64
	service.now = func() time.Time { return time.Now().UTC().Add(time.Duration(slept.Load())) }
	arrived := make(chan struct{})
	answers := []chan int{make(chan int), make(chan int)}
	var requests atomic.Int32
	slow := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		answer := answers[requests.Add(1)-1]
		arrived <- struct{}{}
		w.WriteHeader(<-answer)
	}))
	t.Cleanup(slow.Close)
	t.Cleanup(func() { close(answers[0]); close(answers[1]) })
	service.httpClient = slow.Client()
	deliveryID, payload := queuedDelivery(t, service, db, slow.URL)
	attempt := func() <-chan error {
		ended := make(chan error, 1)
		go func() { ended <- service.HandleJob(ctx, payload) }()
		<-arrived
		return ended
	}

	first := attempt()
	slept.Store(int64(sendingLease + time.Second))
	second := attempt()
	answers[0] <- http.StatusBadGateway
	require.Error(t, <-first)
	require.ErrorIs(t, service.HandleJob(ctx, payload), ErrSending, "the second attempt is still on its way")

	answers[1] <- http.StatusNoContent
	require.NoError(t, <-second)
	require.EqualValues(t, 2, requests.Load())
	deliveries, err := service.Deliveries(ctx, "ws-1", "", 0)
	require.NoError(t, err)
	require.Equal(t, deliveryID, deliveries[0].ID)
	require.Equal(t, StatusDelivered, deliveries[0].Status)
	require.Equal(t, 1, deliveries[0].AttemptCount, "the late failure does not count")
}

func TestAMessageIsFreeAgainWhenItsAttemptNeverEnded(t *testing.T) {
	t.Parallel()
	service, db, server, got := newTestService(t, http.StatusNoContent)
	deliveryID, payload := queuedDelivery(t, service, db, server.URL)
	holdUntil := func(at time.Time) {
		_, err := db.NewUpdate().Model((*models.WorkspaceWebhookDelivery)(nil)).
			Set("sending_until = ?", at).Where("id = ?", deliveryID).Exec(t.Context())
		require.NoError(t, err)
	}
	holdUntil(time.Now().UTC().Add(time.Minute))
	require.ErrorIs(t, service.HandleJob(t.Context(), payload), ErrSending)
	require.Empty(t, *got)
	holdUntil(time.Now().UTC().Add(-time.Second))
	require.NoError(t, service.HandleJob(t.Context(), payload))
	require.Len(t, *got, 1)
}

func TestATestEventIsSentAtOnceAndLeavesTheEndpointsStateAlone(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	for _, answer := range []struct {
		code   int
		status string
	}{{http.StatusNoContent, StatusDelivered}, {http.StatusTeapot, StatusFailed}} {
		service, db, server, got := newTestService(t, answer.code)
		webhook, secret, err := service.Create(ctx, "ws-1", "user-1", Endpoint{URL: server.URL, Events: []string{"post.published"}})
		require.NoError(t, err)
		_, err = db.NewUpdate().Model(&webhook).Set("consecutive_failures = ?", FailingAfter-1).WherePK().Exec(ctx)
		require.NoError(t, err)

		delivery, err := service.Test(ctx, "ws-1", webhook.ID)
		require.NoError(t, err)
		require.Equal(t, answer.status, delivery.Status)
		require.Equal(t, answer.code, delivery.ResponseStatus)
		require.Len(t, *got, 1)
		sent := (*got)[0]
		require.Equal(t, TestEvent, sent.event)
		require.Equal(t, "v1="+externalwebhooks.Signature(secret, sent.timestamp, sent.body), sent.signature)
		require.Contains(t, sent.body, `"type":"webhook.test"`)

		stored, err := service.Deliveries(ctx, "ws-1", webhook.ID, 10)
		require.NoError(t, err)
		require.Len(t, stored, 1)
		require.Equal(t, answer.status, stored[0].Status)
		require.Equal(t, 1, stored[0].AttemptCount)
		require.True(t, stored[0].SendingUntil.IsZero(), "a resend may follow at once")
		require.Empty(t, runJobs(t, db, service), "a test is not repeated")
		webhook, err = service.Get(ctx, "ws-1", webhook.ID)
		require.NoError(t, err)
		require.Equal(t, FailingAfter-1, webhook.ConsecutiveFailures)

		_, err = service.Test(ctx, "ws-2", webhook.ID)
		require.ErrorIs(t, err, ErrNotFound)
		off := false
		_, err = service.Update(ctx, "ws-1", webhook.ID, Update{Enabled: &off})
		require.NoError(t, err)
		_, err = service.Test(ctx, "ws-1", webhook.ID)
		require.ErrorIs(t, err, ErrInvalid)
		require.Len(t, *got, 1)
	}
}
