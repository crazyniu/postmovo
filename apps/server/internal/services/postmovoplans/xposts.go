package postmovoplans

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/deliveryfailure"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/organizationguard"
	"github.com/openpost/backend/internal/services/providerwrite"
)

// X bills PostMovo for every post its app makes, and far more for one with a
// link. A plan therefore holds a number of posts for each calendar month, a
// free trial a number for all of it, and posts with a link are bought in packs
// instead. Each part of a thread and each reply is a post.

// XPost is a post about to go to X.
type XPost struct {
	// At is when it goes out. A time that has passed, or none, means now.
	At time.Time
	// Link is the first link in its text, if it has one.
	Link string
}

// XPosts is what an organization has used of what it has on X.
type XPosts struct {
	// Used and Limit are the posts of the plan, RepliesRead and RepliesLimit
	// the replies it reads.
	Used, Limit               int64
	RepliesRead, RepliesLimit int64
	// RenewsAt is when both counts begin again. It is zero in a free trial,
	// whose posts and replies count once.
	RenewsAt time.Time
	// Packs reports whether posts with a link come out of packs. LinksUsed and
	// LinksBought count those, ever since: they do not expire.
	Packs                  bool
	LinksUsed, LinksBought int64
}

// XPostsError refuses a post on X the organization has no room for. Its text is
// shown to the customer.
type XPostsError struct {
	Message string
	// Links means that a pack of posts with a link is all that is missing. The
	// message then names what it costs on the web.
	Links bool
	// Record is what a failed post keeps when that is not the message.
	Record string
}

func (e *XPostsError) Error() string { return e.Message }

// DeliveryFailure is how a post that was refused on its way out is recorded.
func (e *XPostsError) DeliveryFailure() deliveryfailure.Failure {
	return deliveryfailure.Failure{
		Kind: deliveryfailure.KindBillingRequired, Code: "x_posts_used_up", HTTPStatus: http.StatusPaymentRequired,
		Message: cmp.Or(e.Record, e.Message), Action: deliveryfailure.ActionBilling,
	}
}

// xWindow is a time whose posts without a link count together, and whose
// replies do.
type xWindow struct {
	from, until    time.Time
	limit, replies int64
	trial          bool
}

// packsForLinks reports whether posts with a link come out of packs. On a plan
// an administrator gave, which nobody pays for, they count like the others.
func (s Standing) packsForLinks() bool { return s.TrialActive || s.Subscription.Live() }

// BuysXLinks reports whether the organization can buy a pack: with the card of
// its subscription, or in a payment of its own when a phone store collects for
// the plan. The stores themselves sell none.
func (s Standing) BuysXLinks() bool { return s.Subscription.Live() }

func (s Standing) xWindow(at time.Time) xWindow {
	if s.TrialActive && at.Before(s.TrialEndsAt) {
		return xWindow{from: s.TrialStartedAt, until: s.TrialEndsAt, limit: TrialXPosts, replies: TrialXReplies, trial: true}
	}
	at = at.UTC()
	month := time.Date(at.Year(), at.Month(), 1, 0, 0, 0, 0, time.UTC)
	return xWindow{from: month, until: month.AddDate(0, 1, 0), limit: s.Limits.XPosts, replies: s.Limits.XReplies}
}

func (s Standing) noRoomOnX(window xWindow) error {
	message := "Your plan includes %d X posts a month, and there is no room left for this one. Upgrade for more, or pick another month."
	switch {
	case window.trial:
		message = "The free trial includes %d X posts, and there is no room left for this one. More come once the plan is paid."
	case s.Plan == Agency:
		message = "Your plan includes %d X posts a month, and there is no room left for this one. Pick another month."
	}
	return &XPostsError{Message: fmt.Sprintf(message, window.limit)}
}

func (s Standing) noLinksOnX(link string) error {
	plain := fmt.Sprintf("X charges extra for posts with a link, and this one has %s. Take the link out to post it.", link)
	if !s.BuysXLinks() {
		return &XPostsError{Message: plain}
	}
	// A failed post shows in the phone app too, where the stores let nobody
	// name a price that is paid on the web.
	return &XPostsError{Links: true, Record: plain, Message: fmt.Sprintf(
		"X charges extra for posts with a link, and this one has %s. Take the link out, or add %d posts with a link for $%d under Settings › Plans and billing.",
		link, XLinkPack.Posts, XLinkPack.Price)}
}

// XPosts returns what the organization has used and has left on X.
func (s *Service) XPosts(ctx context.Context, standing Standing) (XPosts, error) {
	window := standing.xWindow(s.now())
	used, err := usedOnX(ctx, s.db, standing.OrganizationID, window)
	if err != nil {
		return XPosts{}, err
	}
	posts := XPosts{Used: used, Limit: window.limit, RepliesLimit: window.replies, Packs: standing.packsForLinks()}
	if posts.RepliesRead, err = repliesFromX(ctx, s.db, standing.OrganizationID, window); err != nil {
		return XPosts{}, err
	}
	if posts.LinksBought, posts.LinksUsed, err = linksOnX(ctx, s.db, standing.OrganizationID); err != nil {
		return XPosts{}, err
	}
	if !window.trial {
		posts.RenewsAt = window.until
	}
	return posts, nil
}

func usedOnX(ctx context.Context, db bun.IDB, organizationID string, window xWindow) (int64, error) {
	used, err := db.NewSelect().Model((*models.XPostUse)(nil)).
		Where("organization_id = ? AND NOT with_link", organizationID).
		Where("created_at >= ? AND created_at < ?", window.from, window.until).Count(ctx)
	if err != nil {
		return 0, fmt.Errorf("counting posts on X: %w", err)
	}
	return used, nil
}

func linksOnX(ctx context.Context, db bun.IDB, organizationID string) (bought, used int64, err error) {
	err = db.NewSelect().
		ColumnExpr("(SELECT COALESCE(SUM(posts), 0) FROM x_link_packs WHERE organization_id = ?)", organizationID).
		ColumnExpr("(SELECT COUNT(*) FROM x_post_uses WHERE organization_id = ? AND with_link)", organizationID).
		Scan(ctx, &bought, &used)
	if err != nil {
		return 0, 0, fmt.Errorf("counting X posts with a link: %w", err)
	}
	return bought, used, nil
}

// CheckXPosts rejects posts on X the plan has no room for, beside the ones that
// went out and the ones already planned. publicationID is the post they belong
// to, which is not counted twice; a reply has none.
func (s *Service) CheckXPosts(ctx context.Context, db bun.IDB, workspaceID, publicationID string, posts []XPost) error {
	if len(posts) == 0 {
		return nil
	}
	organizationID, err := organizationOfWorkspaceWithDB(ctx, db, workspaceID)
	if errors.Is(err, ErrNoOrganization) {
		return nil
	}
	if err != nil {
		return err
	}
	standing, err := s.standingWithDB(ctx, db, organizationID)
	if err != nil {
		return err
	}
	planned, err := s.plannedOnX(ctx, db, organizationID, publicationID)
	if err != nil {
		return err
	}
	return s.requireRoomOnX(ctx, db, standing, posts, planned)
}

// CheckXLink tells somebody who writes a post with a link for X that it cannot
// go out: no posts with a link are left, and no pack can be bought. Whoever can
// buy one is asked when the post is sent.
func (s *Service) CheckXLink(ctx context.Context, workspaceID, link string) error {
	organizationID, err := s.OrganizationOfWorkspace(ctx, workspaceID)
	if errors.Is(err, ErrNoOrganization) {
		return nil
	}
	if err != nil {
		return err
	}
	standing, err := s.Standing(ctx, organizationID)
	if err != nil {
		return err
	}
	if !standing.packsForLinks() || standing.BuysXLinks() {
		return nil
	}
	bought, used, err := linksOnX(ctx, s.db, organizationID)
	if err != nil || used < bought {
		return err
	}
	return standing.noLinksOnX(link)
}

func (s *Service) requireRoomOnX(ctx context.Context, db bun.IDB, standing Standing, posts, planned []XPost) error {
	if standing.Plan == None {
		return &PlanRequiredError{}
	}
	if !standing.Limits.X {
		return &XPostsError{Message: "X is part of the paid plans. Choose a plan to post there."}
	}
	asked, askedLinks := standing.countOnX(posts, s.now())
	ahead, aheadLinks := standing.countOnX(planned, s.now())
	for window, count := range asked {
		used, err := usedOnX(ctx, db, standing.OrganizationID, window)
		if err != nil {
			return err
		}
		if used+ahead[window]+count > window.limit {
			return standing.noRoomOnX(window)
		}
	}
	if len(askedLinks) == 0 {
		return nil
	}
	bought, used, err := linksOnX(ctx, db, standing.OrganizationID)
	if err != nil {
		return err
	}
	if used+int64(len(aheadLinks)+len(askedLinks)) > bought {
		return standing.noLinksOnX(askedLinks[0])
	}
	return nil
}

// countOnX sorts posts into the times they count in, and lists the links of
// those that come out of packs.
func (s Standing) countOnX(posts []XPost, now time.Time) (counted map[xWindow]int64, links []string) {
	counted = map[xWindow]int64{}
	for _, post := range posts {
		if post.Link != "" && s.packsForLinks() {
			links = append(links, post.Link)
			continue
		}
		at := post.At
		if at.Before(now) {
			at = now
		}
		counted[s.xWindow(at)]++
	}
	return counted, links
}

// plannedOnX lists the organization's other posts that wait to go to X. Their
// links are found in a simpler way than X does it: the exact look comes when
// they go out.
func (s *Service) plannedOnX(ctx context.Context, db bun.IDB, organizationID, publicationID string) ([]XPost, error) {
	var planned []XPost
	err := db.NewSelect().
		TableExpr("renditions AS destination").
		ColumnExpr("COALESCE(destination.schedule_override, post.scheduled_at, ?) AS at", s.now()).
		ColumnExpr(`CASE WHEN COALESCE(part.body, destination.body) ~* ? OR concat(part.settings_json, destination.settings_json) ~* ? THEN 'link' ELSE '' END AS link`,
			`https?://|\mwww\.`, `"(link_)?url"\s*:\s*"http`).
		Join("JOIN publications AS post ON post.id = destination.publication_id").
		Join("JOIN workspaces AS workspace ON workspace.id = post.workspace_id").
		Join("LEFT JOIN rendition_segments AS part ON part.rendition_id = destination.id").
		Where("workspace.organization_id = ? AND destination.platform = ?", organizationID, platformX).
		Where("post.id <> ? AND destination.delivery_mode <> ?", publicationID, models.DeliveryReminder).
		Where("post.status IN (?, ?)", models.PublicationStatusScheduled, models.PublicationStatusPublishing).
		Where("destination.status IN (?, ?)", models.RenditionStatusScheduled, models.RenditionStatusPublishing).
		Where("COALESCE(part.external_id, '') = ''").
		Scan(ctx, &planned)
	if err != nil {
		return nil, fmt.Errorf("loading planned posts on X: %w", err)
	}
	return planned, nil
}

// TakeXPost counts a post right before it goes to X, or refuses it. The
// operation is the provider write that makes the post: sent again, it counts
// once. Call SettleXPost when the write is over.
func (s *Service) TakeXPost(ctx context.Context, workspaceID, operationID, link string) error {
	organizationID, err := s.OrganizationOfWorkspace(ctx, workspaceID)
	if errors.Is(err, ErrNoOrganization) {
		return nil
	}
	if err != nil {
		return err
	}
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if err := organizationguard.LockOrganization(ctx, tx, organizationID); err != nil {
			return err
		}
		counted, err := tx.NewSelect().Model((*models.XPostUse)(nil)).Where("operation_id = ?", operationID).Exists(ctx)
		if err != nil || counted {
			return err
		}
		standing, err := s.standingWithDB(ctx, tx, organizationID)
		if err != nil {
			return err
		}
		if err := s.requireRoomOnX(ctx, tx, standing, []XPost{{Link: link}}, nil); err != nil {
			return err
		}
		_, err = tx.NewInsert().Model(&models.XPostUse{
			OperationID: operationID, OrganizationID: organizationID,
			WithLink: link != "" && standing.packsForLinks(), CreatedAt: s.now(),
		}).Exec(ctx)
		return err
	})
}

// SettleXPost gives a post back that X did not take. One whose outcome is open
// stays counted: it may be there.
func (s *Service) SettleXPost(ctx context.Context, operationID string) error {
	_, err := s.db.NewDelete().Model((*models.XPostUse)(nil)).
		Where("operation_id = ?", operationID).
		Where("NOT EXISTS (?)", s.db.NewSelect().Model((*models.ProviderWriteAttempt)(nil)).ColumnExpr("1").
			Where("operation_id = ?", operationID).Where("status <> ?", providerwrite.StatusDefiniteFailure)).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("settling a post on X: %w", err)
	}
	return nil
}

// AddXLinks adds the posts with a link that a payment bought. It answers false
// when that payment was added before.
func (s *Service) AddXLinks(ctx context.Context, organizationID, transactionID string, posts int64) (bool, error) {
	result, err := s.db.NewInsert().Model(&models.XLinkPack{
		TransactionID: transactionID, OrganizationID: organizationID, Posts: posts, CreatedAt: s.now(),
	}).On("CONFLICT (transaction_id) DO NOTHING").Exec(ctx)
	if err != nil {
		return false, fmt.Errorf("adding X posts with a link: %w", err)
	}
	added, _ := result.RowsAffected()
	return added > 0, nil
}
