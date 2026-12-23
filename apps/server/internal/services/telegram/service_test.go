package telegram

import (
	"testing"
	"time"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/testdb"
	"github.com/stretchr/testify/require"
)

// PostMovo fork: a chat belongs to one workspace at a time and can move once
// it is disconnected there.
func TestTelegramChatMovesToAnotherWorkspaceOnlyAfterItIsDisconnected(t *testing.T) {
	t.Parallel()
	db := testdb.New(t)
	now := time.Now().UTC().Truncate(time.Second)
	for _, id := range []string{"workspace-1", "workspace-2"} {
		_, err := db.NewInsert().Model(&models.Workspace{ID: id, Name: id, CreatedAt: now}).Exec(t.Context())
		require.NoError(t, err)
	}
	service := &Service{db: db}
	chat := Chat{ID: -100123, Type: "channel", Title: "Launch notes"}
	require.NoError(t, service.saveConnection(t.Context(), "workspace-1", chat, now, now))
	require.ErrorIs(t, service.saveConnection(t.Context(), "workspace-2", chat, now, now), ErrChatAlreadyConnected)

	_, err := db.NewUpdate().Model((*models.SocialAccount)(nil)).Set("is_active = ?", false).Where("workspace_id = ?", "workspace-1").Exec(t.Context())
	require.NoError(t, err)
	require.NoError(t, service.saveConnection(t.Context(), "workspace-2", chat, now, now))
	require.ErrorIs(t, service.saveConnection(t.Context(), "workspace-1", chat, now, now), ErrChatAlreadyConnected)

	var connections []models.TelegramConnection
	require.NoError(t, db.NewSelect().Model(&connections).Scan(t.Context()))
	require.Len(t, connections, 1)
	require.Equal(t, "workspace-2", connections[0].WorkspaceID)
}
