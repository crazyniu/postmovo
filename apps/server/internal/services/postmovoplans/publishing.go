package postmovoplans

import (
	"context"
	"database/sql"
	"errors"

	"github.com/uptrace/bun"
)

// PlanRequiredError asks an organization without a plan to pick one. Its text
// is shown to the customer.
type PlanRequiredError struct{}

func (*PlanRequiredError) Error() string { return "Choose a plan to publish and schedule posts." }

// RequirePublishing rejects sending anything to a network, now or at a planned
// time, for a workspace whose organization has not picked a plan yet.
func (s *Service) RequirePublishing(ctx context.Context, db bun.IDB, workspaceID string) error {
	organizationID, err := organizationOfWorkspaceWithDB(ctx, db, workspaceID)
	if errors.Is(err, ErrNoOrganization) || errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	standing, err := s.standingWithDB(ctx, db, organizationID)
	if err != nil {
		return err
	}
	if standing.Plan == None {
		return &PlanRequiredError{}
	}
	return nil
}
