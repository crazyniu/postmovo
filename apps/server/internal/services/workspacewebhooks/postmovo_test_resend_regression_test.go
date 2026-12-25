package workspacewebhooks

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResentTestEventDoesNotChangeEndpointHealthOrRetry(t *testing.T) {
	for _, tc := range []struct {
		name   string
		code   int
		status string
	}{
		{"failed test", http.StatusTeapot, StatusFailed},
		{"successful test", http.StatusNoContent, StatusDelivered},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			service, db, server, got := newTestService(t, tc.code)
			webhook, _, err := service.Create(ctx, "ws-1", "user-1", Endpoint{URL: server.URL, Events: []string{"post.published"}})
			require.NoError(t, err)
			_, err = db.NewUpdate().Model(&webhook).Set("consecutive_failures = ?", FailingAfter-1).WherePK().Exec(ctx)
			require.NoError(t, err)
			delivery, err := service.Test(ctx, "ws-1", webhook.ID)
			require.NoError(t, err)
			require.Equal(t, tc.status, delivery.Status)
			old, err := service.Get(ctx, "ws-1", webhook.ID)
			require.NoError(t, err)
			require.EqualValues(t, FailingAfter-1, old.ConsecutiveFailures)

			_, err = service.Resend(ctx, "ws-1", delivery.ID)
			require.NoError(t, err)
			errs := runJobs(t, db, service)
			require.Len(t, errs, 1)
			require.Len(t, *got, 2, "one explicit resend")
			gotHook, err := service.Get(ctx, "ws-1", webhook.ID)
			require.NoError(t, err)
			t.Logf("test %s, before=%d after=%d retry-error=%v", tc.name, old.ConsecutiveFailures, gotHook.ConsecutiveFailures, errs[0])
			assert.NoError(t, errs[0], "the queue must not automatically repeat a failed test")
			assert.Equal(t, old.ConsecutiveFailures, gotHook.ConsecutiveFailures, "a test does not affect endpoint health")
			assert.Equal(t, old.LastDeliveryAt, gotHook.LastDeliveryAt, "test success is not a production delivery")
			records, err := service.Deliveries(ctx, "ws-1", webhook.ID, 10)
			require.NoError(t, err)
			require.Len(t, records, 1)
			require.Equal(t, tc.status, records[0].Status)
			require.EqualValues(t, 2, records[0].AttemptCount)
		})
	}
}
