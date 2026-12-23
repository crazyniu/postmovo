package organizationownership

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/testdb"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
)

type ownershipTestReauth struct {
	mu   sync.Mutex
	used map[string]bool
}

func (r *ownershipTestReauth) ConsumeReauthGrant(_ context.Context, raw, userID, sessionID, action string) error {
	if raw == "" || userID == "" || sessionID == "" || action != ReauthAction {
		return errors.New("invalid reauthentication grant")
	}
	if raw != "one-time" {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.used[raw] {
		return errors.New("reauthentication grant already used")
	}
	r.used[raw] = true
	return nil
}

func newOwnershipTestService(t *testing.T) (*Service, *bun.DB) {
	t.Helper()
	db := testdb.New(t)
	now := time.Date(2026, 8, 14, 18, 0, 0, 0, time.UTC)
	users := []models.User{{ID: "owner", Email: "owner@example.com"}, {ID: "nominee", Email: "nominee@example.com"}, {ID: "outsider", Email: "outsider@example.com"}}
	_, err := db.NewInsert().Model(&users).Exec(t.Context())
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.Organization{ID: "org", Name: "Acme", CreatedByID: "owner", CreatedAt: now, UpdatedAt: now}).Exec(t.Context())
	require.NoError(t, err)
	members := []models.OrganizationMember{{OrganizationID: "org", UserID: "owner", Role: models.OrganizationRoleOwner, CreatedAt: now}, {OrganizationID: "org", UserID: "nominee", Role: models.OrganizationRoleMember, CreatedAt: now}}
	_, err = db.NewInsert().Model(&members).Exec(t.Context())
	require.NoError(t, err)
	service := NewService(db, nil, &ownershipTestReauth{used: map[string]bool{}})
	service.now = func() time.Time { return now }
	return service, db
}

func testCredential(userID string) Credential {
	return Credential{UserID: userID, SessionID: userID + "-session"}
}

func TestAcceptanceAtomicallySwapsExactlyOneOwnerAndIsSingleUse(t *testing.T) {
	service, db := newOwnershipTestService(t)
	transfer, err := service.Initiate(t.Context(), InitiateInput{OrganizationID: "org", ActorUserID: "owner", ActorSessionID: "owner-session", ReauthGrant: "recent", NomineeUserID: "nominee", ConfirmOrganizationName: "Acme"})
	require.NoError(t, err)

	var wg sync.WaitGroup
	results := make(chan error, 2)
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, acceptErr := service.Accept(context.Background(), transfer.ID, testCredential("nominee"))
			results <- acceptErr
		}()
	}
	wg.Wait()
	close(results)
	successes := 0
	for result := range results {
		if result == nil {
			successes++
		}
	}
	require.Equal(t, 1, successes)
	require.Equal(t, 1, ownerCount(t, db))
	require.Equal(t, models.OrganizationRoleAdmin, memberRole(t, db, "owner"))
	require.Equal(t, models.OrganizationRoleOwner, memberRole(t, db, "nominee"))
	var creatorID string
	require.NoError(t, db.NewSelect().Model((*models.Organization)(nil)).Column("created_by").Where("id = ?", "org").Scan(t.Context(), &creatorID))
	require.Equal(t, "nominee", creatorID)
	actions := ownershipAuditActions(t, db)
	require.Contains(t, actions, ActionAccepted)
	require.Contains(t, actions, ActionAcceptanceFailed)
}

func ownershipAuditActions(t *testing.T, db *bun.DB) []string {
	t.Helper()
	var actions []string
	require.NoError(t, db.NewSelect().Model((*models.OrganizationOwnershipAuditEvent)(nil)).Column("action").Order("created_at ASC", "id ASC").Scan(t.Context(), &actions))
	return actions
}

func memberRole(t *testing.T, db *bun.DB, userID string) string {
	t.Helper()
	var role string
	require.NoError(t, db.NewSelect().Model((*models.OrganizationMember)(nil)).Column("role").Where("organization_id = ? AND user_id = ?", "org", userID).Scan(t.Context(), &role))
	return role
}

func ownerCount(t *testing.T, db *bun.DB) int {
	t.Helper()
	count, err := db.NewSelect().Model((*models.OrganizationMember)(nil)).Where("organization_id = ? AND role = ?", "org", models.OrganizationRoleOwner).Count(t.Context())
	require.NoError(t, err)
	return int(count)
}
