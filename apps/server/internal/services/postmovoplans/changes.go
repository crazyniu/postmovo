package postmovoplans

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/jobregistry"
	"github.com/openpost/backend/internal/models"
)

// What else happens when a plan begins, changes or ends. The work itself is
// postmovoplanwatch's.

// Change is the payload of the job that follows a changed plan.
type Change struct {
	OrganizationID string `json:"organization_id"`
	// ChannelsOnly is set when somebody chose other channels on the same plan.
	ChannelsOnly bool `json:"channels_only,omitempty"`
}

// planChanged queues the work that follows from the organization's new plan.
// Every change gets its own job, because one that runs already may have read
// the plan before it.
func planChanged(ctx context.Context, db bun.IDB, organizationID string) error {
	return queueChange(ctx, db, Change{OrganizationID: organizationID})
}

func queueChange(ctx context.Context, db bun.IDB, change Change) error {
	payload, err := json.Marshal(change)
	if err != nil {
		return err
	}
	_, _, err = jobregistry.Enqueue(ctx, db, jobregistry.Spec{Type: jobregistry.TypePostmovoPlanChanged, Payload: string(payload)})
	return err
}

// Contact is who hears about the organization's plan and its bills.
type Contact struct {
	Email string
	// Language is the owner's, also for a billing address of somebody else.
	Language string
}

// Contact returns the billing address, which is the organization's first
// owner's until another one is set.
func (s *Service) Contact(ctx context.Context, organizationID, billingEmail string) (Contact, error) {
	var contact Contact
	err := s.db.NewSelect().TableExpr("organization_members AS member").
		Join("JOIN users AS person ON person.id = member.user_id").
		ColumnExpr("person.email, person.language").
		Where("member.organization_id = ? AND member.role = ?", organizationID, models.OrganizationRoleOwner).
		OrderExpr("member.created_at ASC").Limit(1).Scan(ctx, &contact)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Contact{}, fmt.Errorf("loading organization owner: %w", err)
	}
	if billingEmail != "" {
		contact.Email = billingEmail
	}
	return contact, nil
}

// Unpaid lists the connected channels nothing goes out on: every one without a
// plan, else the ones the plan locks.
func (s *Service) Unpaid(ctx context.Context, standing Standing) ([]string, error) {
	if standing.Plan != None {
		_, locked, err := s.Channels(ctx, standing)
		return locked, err
	}
	rows, err := channelsWithDB(ctx, s.db, standing.OrganizationID)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	return ids, nil
}

// ChannelPaid reports whether the plan of the channel's organization lets posts
// go out on it.
func (s *Service) ChannelPaid(ctx context.Context, accountID string) (bool, error) {
	var workspaceID string
	err := s.db.NewSelect().Model((*models.SocialAccount)(nil)).Column("workspace_id").Where("id = ?", accountID).Scan(ctx, &workspaceID)
	if errors.Is(err, sql.ErrNoRows) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	standing, err := s.StandingOfWorkspace(ctx, workspaceID)
	if errors.Is(err, ErrNoOrganization) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	if standing.Plan == None {
		return false, nil
	}
	_, locked, err := s.Channels(ctx, standing)
	return !slices.Contains(locked, accountID), err
}
