package jobregistry

import (
	"sort"
	"time"
)

// Type is a durable Job kind stored in jobs.type.
const (
	TypePublishPost             = "publish_post"
	TypePublishPublication      = "publish_publication"
	TypeRefreshToken            = "refresh_token"
	TypeMediaCleanup            = "media_cleanup"
	TypeStorageDelete           = "storage_delete"
	TypeYouTubeProfileSweep     = "youtube_profile_sweep"
	TypeYouTubeProfileAccount   = "youtube_profile_account"
	TypeAnalyticsSweep          = "analytics_sweep"
	TypeAnalyticsAccount        = "analytics_account_sync"
	TypeAnalyticsRendition      = "analytics_rendition_sync"
	TypeEngagementSweep         = "engagement_sweep"
	TypeEngagementSync          = "engagement_sync"
	TypeEngagementAccountSync   = "engagement_account_sync"
	TypeEngagementAction        = "engagement_action"
	TypeEngagementReviewAction  = "engagement_review_action"
	TypeNotificationEmail       = "notification_email"
	TypeQueueReminderSweep      = "queue_reminder_sweep"
	TypeMediaAnalyze            = "media_analyze"
	TypePublicationBuild        = "publication_build"
	TypePlanningRun             = "planning_run"
	TypeMediaUploadVerify       = "media_upload_verify"
	TypeBotIngress              = "bot_ingress"
	TypeProviderInboxDrain      = "provider_inbox_drain"
	TypeScheduledAccountCheck   = "scheduled_account_preflight"
	TypeExternalWebhookDelivery = "external_webhook_delivery"
	TypeTrackedLinkSweep        = "tracked_link_sweep"
	// PostMovo fork: Create › Feeds reads each followed feed hourly.
	TypePostmovoFeedRefresh = "postmovo_feed_refresh"
	// PostMovo fork: signed delivery to a workspace's own webhooks.
	TypePostmovoWebhookDelivery = "postmovo_webhook_delivery"
	// PostMovo fork: deleting a published post from its network.
	TypePostmovoPostDelete = "postmovo_post_delete"
	// PostMovo fork: deleting the accounts an operator asked for.
	TypePostmovoAccountDeletion = "postmovo_account_deletion"
	// PostMovo fork: asking the phone stores about subscriptions that should
	// have changed, in case a notification was lost.
	TypePostmovoStoreCheck = "postmovo_store_check"
	// PostMovo fork: what follows from an organization's plan, looked at every
	// hour for all of them and at once for one whose plan changed.
	TypePostmovoPlanSweep   = "postmovo_plan_sweep"
	TypePostmovoPlanChanged = "postmovo_plan_changed"
	// PostMovo fork: posts that wait for their channel to be reconnected go on
	// once it works again, and fail when that takes too long.
	TypePostmovoReconnectSweep = "postmovo_reconnect_sweep"
	// PostMovo fork: one notification sent to one phone.
	TypePostmovoPush = "postmovo_push"
	// PostMovo fork: a later reminder of a post the person posts themselves.
	TypePostmovoPostReminder = "postmovo_post_reminder"
)

// ExecutionKind selects the injected implementation for a registered Job.
// Multiple Job kinds can share one execution implementation without exposing
// that internal seam to enqueue callers.
type ExecutionKind string

const (
	ExecutePublishPublication    ExecutionKind = "publish_publication"
	ExecuteRefreshToken          ExecutionKind = "refresh_token"
	ExecuteMediaCleanup          ExecutionKind = "media_cleanup"
	ExecuteStorageDelete         ExecutionKind = "storage_delete"
	ExecuteYouTubeProfile        ExecutionKind = "youtube_profile"
	ExecuteAnalytics             ExecutionKind = "analytics"
	ExecuteEngagement            ExecutionKind = "engagement"
	ExecuteNotification          ExecutionKind = "notification"
	ExecuteVideo                 ExecutionKind = "video"
	ExecutePublicationBuild      ExecutionKind = "publication_build"
	ExecutePlanningRun           ExecutionKind = "planning_run"
	ExecuteMediaUploadVerify     ExecutionKind = "media_upload_verify"
	ExecuteBotIngress            ExecutionKind = "bot_ingress"
	ExecuteProviderInbox         ExecutionKind = "provider_inbox"
	ExecuteScheduledAccountCheck ExecutionKind = "scheduled_account_preflight"
	ExecuteExternalWebhook       ExecutionKind = "external_webhook"
	ExecuteTrackedLinkSweep      ExecutionKind = "tracked_link_sweep"
	ExecutePostmovoFeeds         ExecutionKind = "postmovo_feeds"
	ExecutePostmovoWebhooks      ExecutionKind = "postmovo_webhooks"
	ExecutePostmovoPostDelete    ExecutionKind = "postmovo_post_delete"
	ExecutePostmovoAccounts      ExecutionKind = "postmovo_account_deletion"
	ExecutePostmovoStoreCheck    ExecutionKind = "postmovo_store_check"
	ExecutePostmovoPlans         ExecutionKind = "postmovo_plans"
	ExecutePostmovoReconnects    ExecutionKind = "postmovo_reconnects"
)

// FailurePolicy describes how the runtime interprets an execution error.
type FailurePolicy string

const (
	FailureDefault       FailurePolicy = "default"
	FailurePublish       FailurePolicy = "publish"
	FailureProviderRead  FailurePolicy = "provider_read"
	FailureProviderWrite FailurePolicy = "provider_write"
	FailureMediaCleanup  FailurePolicy = "media_cleanup"
)

// RecoveryPolicy describes what an interrupted processing Job becomes after
// its lock expires.
type RecoveryPolicy string

const (
	RecoveryRequeue              RecoveryPolicy = "requeue"
	RecoveryReconcilePublication RecoveryPolicy = "reconcile_publication"
	RecoveryFailAmbiguous        RecoveryPolicy = "fail_ambiguous"
	RecoverySupersedeSweep       RecoveryPolicy = "supersede_sweep"
)

// Lane names the worker that claims a Job kind. Each lane runs its jobs one at
// a time, so latency-sensitive work gets its own lane instead of waiting behind
// AI builds, media probes and sweeps.
type Lane string

const (
	LaneGeneral         Lane = "general"
	LanePublish         Lane = "publish"
	LaneInboxCollection Lane = "inbox_collection"
	LaneInboxSend       Lane = "inbox_send"
	// LanePlanning runs the AI planning requests a person waits on, so they
	// never queue behind publication builds or media work.
	LanePlanning Lane = "planning"
	// LaneMediaVerify hashes large uploads, which can take minutes, so they
	// never hold up the general lane.
	LaneMediaVerify Lane = "media_verify"
)

// StaleProcessingAge is how long a processing Job may go without a heartbeat
// before recovery treats its worker as gone. Workers renew the lease well
// inside this window, and only until the Job's deadline.
const StaleProcessingAge = 15 * time.Minute

// DefaultTimeout bounds one execution of a Job kind without its own deadline.
const DefaultTimeout = 10 * time.Minute

// Definition owns the durable policy that enqueue callers and the runtime
// must agree on for one Job kind.
type Definition struct {
	Type               string
	DefaultMaxAttempts int
	Recurrence         time.Duration
	Execution          ExecutionKind
	Failure            FailurePolicy
	Recovery           RecoveryPolicy
	FailureMessage     string
	RecoveryMessage    string
	// Lane selects the worker; the zero value is LaneGeneral.
	Lane Lane
	// Timeout bounds one execution attempt; retries get a fresh one.
	Timeout  time.Duration
	identity func(string) (Identity, error)
}

var definitions = withRuntimePolicy(map[string]Definition{
	TypeYouTubeProfileSweep:   providerReadDefinition(TypeYouTubeProfileSweep, 5, ExecuteYouTubeProfile, RecoveryRequeue, "YouTube profile refresh failed.", ""),
	TypeYouTubeProfileAccount: providerReadDefinition(TypeYouTubeProfileAccount, 5, ExecuteYouTubeProfile, RecoveryRequeue, "YouTube profile refresh failed.", ""),
	TypePublishPublication: {
		Type: TypePublishPublication, DefaultMaxAttempts: 3,
		Execution: ExecutePublishPublication, Failure: FailurePublish, Recovery: RecoveryReconcilePublication,
		identity: publishPublicationIdentity,
	},
	TypeRefreshToken: providerReadDefinition(TypeRefreshToken, 5, ExecuteRefreshToken, RecoveryRequeue,
		"Token refresh failed. PostMovo will retry when the failure is temporary.", ""),
	TypeMediaCleanup: {
		Type: TypeMediaCleanup, DefaultMaxAttempts: 3, Recurrence: 24 * time.Hour,
		Execution: ExecuteMediaCleanup, Failure: FailureMediaCleanup, Recovery: RecoveryRequeue,
		identity: mediaCleanupIdentity,
	},
	TypeStorageDelete: definition(TypeStorageDelete, 10, ExecuteStorageDelete, FailureDefault, RecoveryRequeue),
	TypeAnalyticsSweep: providerReadDefinition(TypeAnalyticsSweep, 3, ExecuteAnalytics, RecoverySupersedeSweep,
		"Analytics collection failed. PostMovo will retry when the failure is temporary.",
		"A later analytics sweep remains queued; this sweep will not retry."),
	TypeAnalyticsAccount: providerReadDefinition(TypeAnalyticsAccount, 3, ExecuteAnalytics, RecoveryRequeue,
		"Analytics collection failed. PostMovo will retry when the failure is temporary.", ""),
	TypeAnalyticsRendition: providerReadDefinition(TypeAnalyticsRendition, 3, ExecuteAnalytics, RecoveryRequeue,
		"Analytics collection failed. PostMovo will retry when the failure is temporary.", ""),
	TypeEngagementSweep: providerReadDefinition(TypeEngagementSweep, 5, ExecuteEngagement, RecoverySupersedeSweep,
		"Engagement collection failed. PostMovo will retry when the failure is temporary.",
		"A later engagement sweep remains queued; this sweep will not retry."),
	TypeEngagementSync: providerReadDefinition(TypeEngagementSync, 5, ExecuteEngagement, RecoveryRequeue,
		"Engagement collection failed. PostMovo will retry when the failure is temporary.", ""),
	TypeEngagementAccountSync: providerReadDefinition(TypeEngagementAccountSync, 5, ExecuteEngagement, RecoveryRequeue,
		"Account activity collection failed. PostMovo will retry when the failure is temporary.", ""),
	TypeEngagementReviewAction: {
		Type: TypeEngagementReviewAction, DefaultMaxAttempts: 1, Execution: ExecuteEngagement, Failure: FailureProviderWrite, Recovery: RecoveryRequeue,
		FailureMessage: "The review reply could not complete. Inspect its receipt before replacing the reply.",
	},
	TypeEngagementAction: providerWriteDefinition(TypeEngagementAction, ExecuteEngagement,
		"The provider write failed. PostMovo did not retry because the provider result may be ambiguous."),
	TypeNotificationEmail: definition(TypeNotificationEmail, 5, ExecuteNotification, FailureDefault, RecoveryRequeue),
	TypeQueueReminderSweep: {
		Type: TypeQueueReminderSweep, DefaultMaxAttempts: 3, Recurrence: time.Hour,
		Execution: ExecuteNotification, Failure: FailureDefault, Recovery: RecoveryRequeue,
	},
	TypeMediaAnalyze: definition(TypeMediaAnalyze, 3, ExecuteVideo, FailureDefault, RecoveryRequeue),
	TypePlanningRun: {
		Type: TypePlanningRun, DefaultMaxAttempts: 2, Execution: ExecutePlanningRun, Failure: FailureDefault, Recovery: RecoveryRequeue, identity: planningRunIdentity,
	},
	TypeMediaUploadVerify: {
		Type: TypeMediaUploadVerify, DefaultMaxAttempts: 3, Execution: ExecuteMediaUploadVerify, Failure: FailureDefault, Recovery: RecoveryRequeue, identity: mediaUploadVerifyIdentity,
	},
	TypePublicationBuild: {
		Type: TypePublicationBuild, DefaultMaxAttempts: 2,
		Execution: ExecutePublicationBuild, Failure: FailureDefault, Recovery: RecoveryRequeue,
		identity: publicationBuildIdentity,
	},
	TypeBotIngress: {
		Type: TypeBotIngress, DefaultMaxAttempts: 8,
		Execution: ExecuteBotIngress, Failure: FailureDefault, Recovery: RecoveryRequeue,
		FailureMessage: "Bot event processing failed with a safe normalized error.",
		identity:       botIngressIdentity,
	},
	TypeProviderInboxDrain: providerReadDefinition(TypeProviderInboxDrain, 5, ExecuteProviderInbox, RecoveryRequeue,
		"Processing provider comment events failed. PostMovo will retry when the failure is temporary.", ""),
	TypeScheduledAccountCheck: {
		Type: TypeScheduledAccountCheck, DefaultMaxAttempts: 3, Recurrence: 15 * time.Minute,
		Execution: ExecuteScheduledAccountCheck, Failure: FailureProviderRead, Recovery: RecoveryRequeue,
		FailureMessage: "A scheduled account check failed. PostMovo will retry without changing the account connection.",
	},
	TypeExternalWebhookDelivery: definition(TypeExternalWebhookDelivery, 8, ExecuteExternalWebhook, FailureDefault, RecoveryRequeue),
	TypeTrackedLinkSweep:        {Type: TypeTrackedLinkSweep, DefaultMaxAttempts: 5, Recurrence: 15 * time.Second, Execution: ExecuteTrackedLinkSweep, Failure: FailureDefault, Recovery: RecoveryRequeue},
	TypePostmovoFeedRefresh:     definition(TypePostmovoFeedRefresh, 3, ExecutePostmovoFeeds, FailureDefault, RecoveryRequeue),
	TypePostmovoWebhookDelivery: definition(TypePostmovoWebhookDelivery, 8, ExecutePostmovoWebhooks, FailureDefault, RecoveryRequeue),
	TypePostmovoAccountDeletion: {
		Type: TypePostmovoAccountDeletion, DefaultMaxAttempts: 3, Recurrence: time.Minute,
		Execution: ExecutePostmovoAccounts, Failure: FailureDefault, Recovery: RecoveryRequeue,
	},
	TypePostmovoStoreCheck: {
		Type: TypePostmovoStoreCheck, DefaultMaxAttempts: 3, Recurrence: 5 * time.Minute,
		Execution: ExecutePostmovoStoreCheck, Failure: FailureDefault, Recovery: RecoveryRequeue,
	},
	TypePostmovoPlanSweep: {
		Type: TypePostmovoPlanSweep, DefaultMaxAttempts: 3, Recurrence: time.Hour,
		Execution: ExecutePostmovoPlans, Failure: FailureDefault, Recovery: RecoveryRequeue,
	},
	TypePostmovoReconnectSweep: {
		Type: TypePostmovoReconnectSweep, DefaultMaxAttempts: 3, Recurrence: 2 * time.Minute,
		Execution: ExecutePostmovoReconnects, Failure: FailureDefault, Recovery: RecoveryRequeue,
	},
	TypePostmovoPlanChanged:  definition(TypePostmovoPlanChanged, 5, ExecutePostmovoPlans, FailureDefault, RecoveryRequeue),
	TypePostmovoPush:         definition(TypePostmovoPush, 5, ExecuteNotification, FailureDefault, RecoveryRequeue),
	TypePostmovoPostReminder: definition(TypePostmovoPostReminder, 5, ExecuteNotification, FailureDefault, RecoveryRequeue),
	TypePostmovoPostDelete: providerWriteDefinition(TypePostmovoPostDelete, ExecutePostmovoPostDelete,
		"Deleting the post from its network failed. PostMovo did not retry because the network may already have deleted it."),
})

// Execution deadlines and lanes that differ from the defaults.
var (
	timeouts = map[string]time.Duration{
		TypePublishPublication: 30 * time.Minute, // large video uploads and provider processing polls
		TypePublicationBuild:   10 * time.Minute,
		TypePlanningRun:        10 * time.Minute, // source loading plus an 8-minute direction budget
		TypeMediaAnalyze:       10 * time.Minute,
		TypeMediaUploadVerify:  30 * time.Minute, // hashes up to 16 GiB from cold object storage
		TypeMediaCleanup:       15 * time.Minute,
		TypeStorageDelete:      15 * time.Minute,
		TypeProviderInboxDrain: 2 * time.Minute,
		TypeEngagementAction:   2 * time.Minute,
		TypePostmovoPostDelete: 2 * time.Minute,
		TypePostmovoPush:       time.Minute,
	}
	lanes = map[string]Lane{
		TypePublishPublication: LanePublish,
		TypeProviderInboxDrain: LaneInboxCollection,
		TypeEngagementAction:   LaneInboxSend,
		TypePlanningRun:        LanePlanning,
		TypeMediaUploadVerify:  LaneMediaVerify,
	}
)

// withRuntimePolicy gives every Job kind a lane and an execution deadline.
func withRuntimePolicy(items map[string]Definition) map[string]Definition {
	for jobType, item := range items {
		item.Timeout = timeouts[jobType]
		if item.Timeout <= 0 {
			item.Timeout = DefaultTimeout
		}
		item.Lane = lanes[jobType]
		if item.Lane == "" {
			item.Lane = LaneGeneral
		}
		items[jobType] = item
	}
	return items
}

// Timeout returns the execution deadline of a Job kind. Unregistered kinds get
// DefaultTimeout so a worker never runs a job without a deadline.
func Timeout(jobType string) time.Duration {
	if item, ok := definitions[jobType]; ok && item.Timeout > 0 {
		return item.Timeout
	}
	return DefaultTimeout
}

// TypesByLane returns the registered Job kinds a lane claims, in stable order.
func TypesByLane(lane Lane) []string {
	var out []string
	for _, item := range Definitions() {
		if item.Lane == lane {
			out = append(out, item.Type)
		}
	}
	return out
}

// TypesOutsideLane returns the registered Job kinds other lanes claim.
func TypesOutsideLane(lane Lane) []string {
	var out []string
	for _, item := range Definitions() {
		if item.Lane != lane {
			out = append(out, item.Type)
		}
	}
	return out
}

func definition(jobType string, attempts int, execution ExecutionKind, failure FailurePolicy, recovery RecoveryPolicy) Definition {
	return Definition{Type: jobType, DefaultMaxAttempts: attempts, Execution: execution, Failure: failure, Recovery: recovery}
}

func providerReadDefinition(jobType string, attempts int, execution ExecutionKind, recovery RecoveryPolicy, failureMessage, recoveryMessage string) Definition {
	result := definition(jobType, attempts, execution, FailureProviderRead, recovery)
	result.FailureMessage = failureMessage
	result.RecoveryMessage = recoveryMessage
	return result
}

func providerWriteDefinition(jobType string, execution ExecutionKind, message string) Definition {
	result := definition(jobType, 1, execution, FailureProviderWrite, RecoveryFailAmbiguous)
	result.FailureMessage = message
	result.RecoveryMessage = message
	return result
}

// Definitions returns every executable durable Job kind in stable order.
func Definitions() []Definition {
	out := make([]Definition, 0, len(definitions))
	for _, item := range definitions {
		out = append(out, item)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Type < out[j].Type })
	return out
}

// TypesByRecovery returns the registered Job kinds with one recovery policy.
func TypesByRecovery(policy RecoveryPolicy) []string {
	var out []string
	for _, item := range Definitions() {
		if item.Recovery == policy {
			out = append(out, item.Type)
		}
	}
	return out
}
