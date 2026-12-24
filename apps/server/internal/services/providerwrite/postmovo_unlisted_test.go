package providerwrite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/openpost/backend/internal/platform"
	"github.com/stretchr/testify/require"
)

// A video waits in the TikTok inbox for three days, then its author publishes
// it in the TikTok app.
func TestAPostTikTokConfirmsWithoutAnAddressEndsAsPublished(t *testing.T) {
	const submission, video = "v_pub_url~v2-1.75", "7522222222222222222"
	unlisted := platform.PublishResult{SubmissionState: platform.PublishSubmissionPending, ProviderState: "published_unresolved", ProviderReference: submission, RetrySafety: platform.PublishRetryReconcileOnly, ReconcileAfter: time.Minute}
	busy := platform.PublishResult{SubmissionState: platform.PublishSubmissionPending, ProviderState: "processing", ProviderReference: submission, RetrySafety: platform.PublishRetryReconcileOnly, ReconcileAfter: time.Minute}
	found := platform.AcceptedPublishResult(video)
	for _, test := range []struct {
		name   string
		checks []platform.PublishResult
		errs   []error
		want   string
	}{
		{name: "friends only", checks: []platform.PublishResult{unlisted, unlisted}, want: submission},
		{name: "public after TikTok's check", checks: []platform.PublishResult{unlisted, found}, want: video},
		{name: "TikTok cannot be asked again", checks: []platform.PublishResult{unlisted, busy}, errs: []error{nil, errors.New("offline")}, want: submission},
	} {
		t.Run(test.name, func(t *testing.T) {
			db := newProviderWriteTestDB(t)
			service := New(db)
			started := time.Now().UTC().Truncate(time.Microsecond)
			now := started
			service.now = func() time.Time { return now }
			input := providerWriteTestInput(t, "inbox-video")
			input.Provider = "tiktok"
			inbox := platform.PublishResult{SubmissionState: platform.PublishSubmissionPending, ProviderState: "inbox_delivered", ProviderReference: submission, RetrySafety: platform.PublishRetryReconcileOnly, ReconcileAfter: 15 * time.Minute}
			send := func(_ context.Context, control *Control) (platform.PublishResult, error) {
				return inbox, control.Begin(inbox)
			}
			checks := 0
			reconcile := func(context.Context, string) (platform.PublishResult, error) {
				var err error
				if checks < len(test.errs) {
					err = test.errs[checks]
				}
				checks++
				return test.checks[checks-1], err
			}
			_, err := service.Execute(t.Context(), input, send, reconcile)
			_, waiting := IsPending(err)
			require.True(t, waiting)

			now = started.Add(3 * 24 * time.Hour)
			_, err = service.Execute(t.Context(), input, send, reconcile)
			_, waiting = IsPending(err)
			require.True(t, waiting, "TikTok may still be checking the video")

			now = now.Add(16 * time.Minute)
			result, err := service.Execute(t.Context(), input, send, reconcile)
			require.NoError(t, err)
			require.Equal(t, test.want, result.ExternalID)
			require.Equal(t, 2, checks)
			attempt := latestProviderWriteAttempt(t, db, input.OperationID)
			require.Equal(t, DeliveryLive, deliveryState(attempt))
			require.Empty(t, attempt.SafeErrorCode)
		})
	}
}

// A post sent straight to TikTok is asked for its address a few times, ever
// more slowly, before it counts as published without one.
func TestAFreshPostWaitsAFewMinutesForItsAddress(t *testing.T) {
	db := newProviderWriteTestDB(t)
	service := New(db)
	now := time.Now().UTC().Truncate(time.Microsecond)
	service.now = func() time.Time { return now }
	input := providerWriteTestInput(t, "direct-video")
	input.Provider = "tiktok"
	unlisted := platform.PublishResult{SubmissionState: platform.PublishSubmissionPending, ProviderState: "published_unresolved", ProviderReference: "submission", RetrySafety: platform.PublishRetryReconcileOnly, ReconcileAfter: time.Minute}
	send := func(_ context.Context, control *Control) (platform.PublishResult, error) {
		if err := control.Begin(unlisted); err != nil {
			return platform.PublishResult{}, err
		}
		return unlisted, nil
	}
	checks := 0
	reconcile := func(context.Context, string) (platform.PublishResult, error) {
		checks++
		return unlisted, nil
	}
	started := now
	_, err := service.Execute(t.Context(), input, send, reconcile)
	for range 10 {
		pause, waiting := IsPending(err)
		if !waiting {
			break
		}
		require.Positive(t, pause)
		now = now.Add(pause)
		_, err = service.Execute(t.Context(), input, send, reconcile)
	}
	require.NoError(t, err)
	require.Equal(t, 3, checks)
	require.Less(t, now.Sub(started), 15*time.Minute)
}
