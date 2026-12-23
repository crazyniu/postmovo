package handlers

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/openpost/backend/internal/models"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
)

func seedAccount(t *testing.T, db *bun.DB, id, workspaceID, grantedScopes string) {
	t.Helper()
	_, err := db.NewInsert().Model(&models.SocialAccount{
		ID: id, WorkspaceID: workspaceID, Slug: id, Platform: "x", AccountID: "remote-" + id,
		AccessTokenEnc: []byte("tok"), GrantedScopes: grantedScopes, IsActive: true,
	}).Exec(t.Context())
	require.NoError(t, err)
}

type countingQueryHook struct{ queries atomic.Int32 }

func (h *countingQueryHook) BeforeQuery(ctx context.Context, _ *bun.QueryEvent) context.Context {
	h.queries.Add(1)
	return ctx
}

func (*countingQueryHook) AfterQuery(context.Context, *bun.QueryEvent) {}
