package handlers

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/capabilities"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/providerlimits"
	"github.com/openpost/backend/internal/services/postmovoplans"
)

// problemXLinksRequired is the code apps read to offer more X posts with a
// link.
const problemXLinksRequired = "x_links_required"

// xPostsRefusal answers posts on X the plan has no room for. It is nil for
// every other error.
func xPostsRefusal(err error) error {
	refusal := (*postmovoplans.XPostsError)(nil)
	switch {
	case !errors.As(err, &refusal):
		return nil
	case refusal.Links:
		return newProblem(http.StatusPaymentRequired, problemXLinksRequired, refusal.Message)
	default:
		return huma.NewError(http.StatusPaymentRequired, refusal.Message)
	}
}

// checkXPosts rejects a publication whose posts on X the plan has no room for,
// before anything of it goes out. at is when it does; a destination with its
// own time keeps that one.
func (h *PublicationHandler) checkXPosts(ctx context.Context, db bun.IDB, workspaceID, publicationID string, at time.Time) error {
	plans := planCounts(h.entitlement)
	if plans == nil {
		return nil
	}
	posts, err := h.xPosts(ctx, db, publicationID, at)
	if err != nil {
		return err
	}
	return xPostsProblem(plans.CheckXPosts(ctx, db, workspaceID, publicationID, posts))
}

// checkXReply does the same for one reply.
func (h *PublicationHandler) checkXReply(ctx context.Context, db bun.IDB, workspaceID, network, body string, settings map[string]any, at time.Time) error {
	plans := planCounts(h.entitlement)
	if plans == nil || network != capabilities.ProviderX {
		return nil
	}
	return xPostsProblem(plans.CheckXPosts(ctx, db, workspaceID, "", []postmovoplans.XPost{xPost(at, body, settings)}))
}

// refuseXLink says while a post is written that its link cannot go to X, before
// Publish is pressed for all networks. An unanswered question is left to the
// check on sending.
func (h *CapabilityResolverHandler) refuseXLink(ctx context.Context, account models.SocialAccount, segments []capabilities.ResolveSegment, settings map[string]any, resolved *capabilities.ResolvedCapability) {
	plans := planCounts(h.entitlement)
	if plans == nil || account.Platform != capabilities.ProviderX {
		return
	}
	for _, segment := range segments {
		link := xPost(time.Time{}, segment.Body, mergePublicationSettings(settings, segment.Settings)).Link
		if link == "" {
			continue
		}
		if refusal := (*postmovoplans.XPostsError)(nil); errors.As(plans.CheckXLink(ctx, account.WorkspaceID, link), &refusal) {
			resolved.Compatible = false
			resolved.Issues = append(resolved.Issues, capabilities.ValidationIssue{
				Severity: "error", Code: "x_link_not_included", Message: refusal.Message, FallbackMessage: refusal.Message,
				Provider: resolved.Provider, Profile: resolved.Profile, OutputProfile: resolved.OutputProfile, SegmentID: segment.ID, Field: "body",
			})
		}
		return
	}
}

func xPost(at time.Time, body string, settings map[string]any) postmovoplans.XPost {
	return postmovoplans.XPost{At: at, Link: providerlimits.XLink(platform.ContentWithSettingURL(body, settings))}
}

func xPostsProblem(err error) error {
	if refusal := xPostsRefusal(err); refusal != nil {
		return refusal
	}
	if err != nil {
		return huma.Error500InternalServerError("failed to check the plan's posts on X")
	}
	return nil
}

// xPosts lists what the publication still sends to X: each part of a thread is
// a post.
func (h *PublicationHandler) xPosts(ctx context.Context, db bun.IDB, publicationID string, at time.Time) ([]postmovoplans.XPost, error) {
	toX, err := db.NewSelect().Model((*models.Rendition)(nil)).
		Where("publication_id = ? AND platform = ?", publicationID, capabilities.ProviderX).Exists(ctx)
	if err != nil || !toX {
		return nil, err
	}
	snapshot, err := h.loadPublicationValidationSnapshotWithDB(ctx, db, publicationID)
	if err != nil {
		return nil, err
	}
	var posts []postmovoplans.XPost
	for _, destination := range snapshot.destinations {
		rendition := destination.rendition
		if rendition.Platform != capabilities.ProviderX || rendition.ByPerson() || rendition.Status == models.RenditionStatusPublished {
			continue
		}
		due := at
		if !rendition.ScheduleOverride.IsZero() {
			due = rendition.ScheduleOverride
		}
		for _, segment := range destination.segments {
			posts = append(posts, xPost(due, segment.Body, mergePublicationSettings(destination.settings, segment.Settings)))
		}
	}
	return posts, nil
}

// PlanXPosts is what an organization has used of what it has on X.
type PlanXPosts struct {
	Used         int64       `json:"used" doc:"Posts made since the count began. Each part of a thread and each reply is one; those of a pack are not in it."`
	Limit        int64       `json:"limit" doc:"Posts the plan includes: in a calendar month (UTC), or in the whole free trial"`
	RepliesRead  int64       `json:"replies_read" doc:"Replies to the posts that were read into the inbox since the count began"`
	RepliesLimit int64       `json:"replies_limit" doc:"Replies the plan reads in the same time. Later ones stay on X."`
	RenewsAt     *time.Time  `json:"renews_at,omitempty" doc:"When both counts begin again. Absent in the free trial."`
	LinksLeft    *int64      `json:"links_left,omitempty" doc:"Posts with a link that are left. They are bought in packs and do not expire. Absent on a plan where such a post counts like any other."`
	LinkPack     *PlanXLinks `json:"link_pack,omitempty" doc:"The pack that adds posts with a link. Absent when none can be bought."`
}

type PlanXLinks struct {
	Posts int64 `json:"posts"`
	Price int   `json:"price" doc:"In US dollars, before tax"`
}

func planXPosts(ctx context.Context, plans *postmovoplans.Service, standing postmovoplans.Standing) (*PlanXPosts, error) {
	if standing.Limits.XPosts == 0 {
		return nil, nil
	}
	posts, err := plans.XPosts(ctx, standing)
	if err != nil {
		return nil, err
	}
	body := &PlanXPosts{
		Used: posts.Used, Limit: posts.Limit, RepliesRead: posts.RepliesRead, RepliesLimit: posts.RepliesLimit,
		RenewsAt: planTime(posts.RenewsAt),
	}
	if posts.Packs {
		left := max(posts.LinksBought-posts.LinksUsed, 0)
		body.LinksLeft = &left
	}
	if standing.BuysXLinks() {
		body.LinkPack = &PlanXLinks{Posts: postmovoplans.XLinkPack.Posts, Price: postmovoplans.XLinkPack.Price}
	}
	return body, nil
}

func (h *PlansHandler) previewXLinks(ctx context.Context, input *WorkspacePlanInput) (*PlanCostOutput, error) {
	organizationID, err := h.billingOrganization(ctx, input.ID)
	if err != nil {
		return nil, err
	}
	cost, err := h.billing.PreviewXLinks(ctx, organizationID)
	return planCost(ctx, cost, err)
}

func (h *PlansHandler) checkoutXLinks(ctx context.Context, input *WorkspacePlanInput) (*PlanCheckoutOutput, error) {
	organizationID, err := h.billingOrganization(ctx, input.ID)
	if err != nil {
		return nil, err
	}
	checkout, err := h.billing.CheckoutXLinks(ctx, organizationID)
	return h.openCheckout(ctx, organizationID, checkout, err)
}

func (h *PlansHandler) buyXLinks(ctx context.Context, input *WorkspacePlanInput) (*PlanOutput, error) {
	organizationID, err := h.billingOrganization(ctx, input.ID)
	if err != nil {
		return nil, err
	}
	added, err := h.billing.BuyXLinks(ctx, organizationID)
	return h.planAfterXLinks(ctx, input.ID, organizationID, added, err)
}

// planAfterXLinks returns the plan and whether the pack just paid for is there.
// What is left does not tell: posts go out and other packs come in the meantime.
func (h *PlansHandler) planAfterXLinks(ctx context.Context, workspaceID, organizationID string, added bool, err error) (*PlanOutput, error) {
	output, err := h.planAfter(ctx, workspaceID, organizationID, err)
	if err != nil {
		return nil, err
	}
	output.Body.XLinksAdded = added
	return output, nil
}
