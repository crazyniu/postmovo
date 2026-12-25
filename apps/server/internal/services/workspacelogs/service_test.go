package workspacelogs

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/testdb"
)

// seed stores one entry of each kind, a minute apart, and noise around them.
func seed(t *testing.T, at time.Time) *bun.DB {
	t.Helper()
	db := testdb.NewNoFK(t) // The sources are read as they are stored; their owners don't matter here.
	records := []any{
		&models.WorkspaceWebhook{ID: "hook", WorkspaceID: "ws-1", Name: "Shop", URL: "https://shop.example/in", SecretEncrypted: []byte("x"), EventTypes: "post.published", Enabled: true, CreatedByID: "ana", CreatedAt: at},
		&models.WorkspaceWebhookDelivery{ID: "delivery", WebhookID: "hook", EventID: "event", EventType: "post.published", PayloadJSON: "{}", Status: "failed", ResponseStatus: 502, LastError: "webhook returned HTTP 502", CreatedAt: at, UpdatedAt: at},
		&models.MCPToolCall{ID: "mine", UserID: "ana", WorkspaceID: "ws-1", ToolName: "create_post", Status: "success", ClientName: "Claude", CreatedAt: at.Add(time.Minute)},
		&models.MCPToolCall{ID: "theirs", UserID: "ben", WorkspaceID: "ws-1", ToolName: "create_post", Status: "success", CreatedAt: at.Add(time.Minute)},
		&models.SocialAccount{ID: "channel", WorkspaceID: "ws-1", Slug: "shop", Platform: "bluesky", AccountID: "did", AccountUsername: "shop.example", AccessTokenEnc: []byte("x"), IsActive: true, CreatedAt: at.Add(2 * time.Minute)},
		&models.PublicationLifecycleEvent{ID: "sent", WorkspaceID: "ws-1", PublicationID: "post", Type: "published", Status: "succeeded", MetadataJSON: "{}", CreatedAt: at.Add(3 * time.Minute)},
		&models.PublicationLifecycleEvent{ID: "part", WorkspaceID: "ws-1", PublicationID: "post", Type: "published", Status: "succeeded", MetadataJSON: `{"segment_id":"one"}`, CreatedAt: at.Add(3 * time.Minute)},
		&models.PublicationLifecycleEvent{ID: "elsewhere", WorkspaceID: "ws-2", PublicationID: "post", Type: "failed", Status: "failed", MetadataJSON: "{}", CreatedAt: at.Add(3 * time.Minute)},
	}
	for _, record := range records {
		_, err := db.NewInsert().Model(record).Exec(t.Context())
		require.NoError(t, err)
	}
	return db
}

func TestTheRecordsOfAWorkspaceReadAsOneList(t *testing.T) {
	at := time.Now().UTC().Truncate(time.Microsecond).Add(-time.Hour)
	service := NewService(seed(t, at))
	everything := Filter{WorkspaceID: "ws-1", UserID: "ana", Everything: true, From: at, To: at.Add(4 * time.Minute)}

	read := func(filter Filter, oldest bool) []string {
		t.Helper()
		ids, cursor := []string{}, ""
		for range 10 {
			entries, next, err := service.List(t.Context(), filter, Page{Cursor: cursor, Limit: 1, Oldest: oldest})
			require.NoError(t, err)
			for _, entry := range entries {
				ids = append(ids, entry.ID)
			}
			if cursor = next; cursor == "" {
				break
			}
		}
		return ids
	}
	require.Equal(t, []string{"sent", "channel", "mine", "delivery"}, read(everything, false))
	require.Equal(t, []string{"delivery", "mine", "channel", "sent"}, read(everything, true))

	narrowed := func(change func(*Filter)) []string {
		filter := everything
		change(&filter)
		return read(filter, false)
	}
	require.Equal(t, []string{"mine"}, narrowed(func(f *Filter) { f.Everything = false }), "without the right to edit only the person's own calls")
	require.Equal(t, []string{"delivery"}, narrowed(func(f *Filter) { f.States = []string{StateFailed} }))
	require.Equal(t, []string{"delivery"}, narrowed(func(f *Filter) { f.Search = "502" }))
	require.Equal(t, []string{"delivery"}, narrowed(func(f *Filter) { f.WebhookID = "hook" }))
	require.Equal(t, []string{"sent", "channel"}, narrowed(func(f *Filter) { f.Kinds = []string{KindPublishing, KindConnection} }))
	require.Equal(t, []string{"channel"}, narrowed(func(f *Filter) { f.Search = "SHOP.example"; f.Kinds = []string{KindConnection} }))
	require.Empty(t, narrowed(func(f *Filter) { f.Everything, f.Kinds = false, []string{KindWebhook} }))

	bars, err := service.Bars(t.Context(), everything, 4)
	require.NoError(t, err)
	require.Equal(t, []Bar{{Step: 0, Total: 1, Failed: 1}, {Step: 1, Total: 1}, {Step: 2, Total: 1}, {Step: 3, Total: 1}}, bars)

	_, _, err = service.List(t.Context(), everything, Page{Cursor: "nonsense", Limit: 1})
	require.ErrorIs(t, err, ErrCursor)
}
