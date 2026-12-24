package engagement

import (
	"context"

	"github.com/uptrace/bun"
)

// publishingGate is the part of the feature gate that knows the workspace's
// plan.
type publishingGate interface {
	RequirePublishing(ctx context.Context, db bun.IDB, workspaceID string) error
}

// requirePlanToReply rejects an answer that would go out to a network for a
// workspace without a plan (PostMovo). Hiding, deleting and liking a comment
// stays open.
func requirePlanToReply(ctx context.Context, gate FeatureGate, tx bun.Tx, workspaceID, action string) error {
	plan, ok := gate.(publishingGate)
	if !ok || action != "reply" {
		return nil
	}
	return plan.RequirePublishing(ctx, tx, workspaceID)
}
