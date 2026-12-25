package engagement

import (
	"context"
	"log"
	"time"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/capabilities"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/providerlimits"
	"github.com/openpost/backend/internal/services/postmovoplans"
)

// replyPlans is the part of PostMovo's plan service that replies ask, both the
// ones that go out and the ones that are read from X.
type replyPlans interface {
	RequirePublishing(ctx context.Context, db bun.IDB, workspaceID string) error
	CheckXPosts(ctx context.Context, db bun.IDB, workspaceID, publicationID string, posts []postmovoplans.XPost) error
	TakeXPost(ctx context.Context, workspaceID, operationID, link string) error
	SettleXPost(ctx context.Context, operationID string) error
	XRepliesLeft(ctx context.Context, workspaceID string) (int64, error)
	CountXReplies(ctx context.Context, db bun.IDB, workspaceID string, replies int64) error
}

func plansOf(gate FeatureGate) replyPlans {
	source, ok := gate.(interface{ Plans() any })
	if !ok {
		return nil
	}
	plans, _ := source.Plans().(replyPlans)
	return plans
}

// requirePlanToReply rejects an answer that would go out to a network for a
// workspace without a plan (PostMovo), or to X when the plan has no room for
// it. Hiding, deleting and liking a comment stays open.
func requirePlanToReply(ctx context.Context, gate FeatureGate, tx bun.Tx, accountID, action, message string) error {
	plans := plansOf(gate)
	if plans == nil || !writesText(action) {
		return nil
	}
	var account models.SocialAccount
	if err := tx.NewSelect().Model(&account).Column("workspace_id", "platform").Where("id = ?", accountID).Scan(ctx); err != nil {
		return err
	}
	if err := plans.RequirePublishing(ctx, tx, account.WorkspaceID); err != nil || account.Platform != capabilities.ProviderX {
		return err
	}
	return plans.CheckXPosts(ctx, tx, account.WorkspaceID, "", []postmovoplans.XPost{{Link: providerlimits.XLink(message)}})
}

func (s *Service) xReplyPlans(account models.SocialAccount, input engagementActionJob) replyPlans {
	if account.Platform != capabilities.ProviderX || !writesText(input.Action) {
		return nil
	}
	return plansOf(s.featureGate)
}

// takeXReply counts a reply on X against the plan right before it is sent, or
// refuses it.
func (s *Service) takeXReply(ctx context.Context, account models.SocialAccount, input engagementActionJob, operationID string) error {
	plans := s.xReplyPlans(account, input)
	if plans == nil {
		return nil
	}
	return plans.TakeXPost(ctx, account.WorkspaceID, operationID, providerlimits.XLink(input.Message))
}

// settleXReply gives a reply back that X did not take.
func (s *Service) settleXReply(ctx context.Context, account models.SocialAccount, input engagementActionJob, operationID string) {
	plans := s.xReplyPlans(account, input)
	if plans == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err := plans.SettleXPost(ctx, operationID); err != nil {
		log.Printf("[Engagement] a reply on X stays counted: %v", err)
	}
}
