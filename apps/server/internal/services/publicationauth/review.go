package publicationauth

import (
	"context"
	"encoding/json"
	"errors"
	"slices"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/workspaceaccess"
	"github.com/uptrace/bun"
)

var ErrReviewRequired = errors.New("this post requires approval of its current version before publishing")

// ErrWorkspaceReviewRequired reports an unsubmitted post in a workspace that
// requires approval for every post.
var ErrWorkspaceReviewRequired error = reviewError("every post in this workspace needs approval before it goes out; request approval first")

// ErrReviewedForItsTime reports a post whose approval covers its planned time,
// sent out at another one.
var ErrReviewedForItsTime error = reviewError("this post was approved for its planned time; change the time and request approval again to publish it sooner")

// PostMovo fork: reviewError is an ErrReviewRequired that says why in one whole
// sentence, so the app can show it in the reader's language.
type reviewError string

func (reason reviewError) Error() string { return string(reason) }

func (reviewError) Unwrap() error { return ErrReviewRequired }

func workspaceRequiresReview(ctx context.Context, db bun.IDB, workspaceID string) (bool, error) {
	return db.NewSelect().Model((*models.Workspace)(nil)).Where("id = ? AND require_client_review = ?", workspaceID, true).Exists(ctx)
}

// RequireReviewFrom is the check when somebody sends a post. retimed says that
// the post goes out at another time than the planned one.
func RequireReviewFrom(ctx context.Context, db bun.IDB, publicationID string, sender Actor, retimed bool) error {
	approves, err := senderApproves(ctx, db, publicationID, sender)
	if err != nil {
		return err
	}
	_, err = admitReview(ctx, db, publicationID, approves, retimed)
	return err
}

// admitReview also reports a post that goes out on its sender's own right to approve.
func admitReview(ctx context.Context, db bun.IDB, publicationID string, approves, retimed bool) (bool, error) {
	err := RequireReview(ctx, db, publicationID)
	if err == nil && retimed {
		err = requireUntimedReview(ctx, db, publicationID)
	}
	if approves && errors.Is(err, ErrReviewRequired) {
		return true, nil
	}
	return false, err
}

// PostMovo fork: what somebody who can approve sends out themselves counts as
// approved. Otherwise the admin of a small team could publish neither an own
// post under the rule nor a teammate's post after correcting it. A token never
// counts, so an automation cannot get around an approval.
func senderApproves(ctx context.Context, db bun.IDB, publicationID string, sender Actor) (bool, error) {
	if sender.Origin != OriginBrowser {
		return false, nil
	}
	return db.NewSelect().TableExpr("workspace_members AS member").
		Join("JOIN publications AS publication ON publication.workspace_id = member.workspace_id").
		Where("publication.id = ? AND member.user_id = ? AND member.status = ?", publicationID, sender.UserID, models.WorkspaceMemberStatusActive).
		Where("member.role IN (?)", bun.List(workspaceaccess.RolesMeeting(workspaceaccess.LevelApprove))).
		Exists(ctx)
}

// sentByApprover reports whether somebody who could approve has sent out exactly
// this version, so a teammate can retry it or move it to another time. Like an
// approval, it holds after that person left the workspace.
func sentByApprover(ctx context.Context, db bun.IDB, publicationID string) (bool, error) {
	var sent []models.PublicationAuthorization
	if err := db.NewSelect().Model(&sent).
		Column("social_account_id", "target_key", "content_hash", "media_hash", "settings_hash").
		Where("publication_id = ? AND action = ? AND actor_approves", publicationID, ActionPublish).
		Scan(ctx); err != nil {
		return false, err
	}
	if len(sent) == 0 {
		return false, nil
	}
	current, err := reviewSnapshots(ctx, db, publicationID)
	if err != nil {
		return false, err
	}
	for _, snapshot := range current {
		if !slices.ContainsFunc(sent, func(receipt models.PublicationAuthorization) bool {
			return receipt.SocialAccountID == snapshot.SocialAccountID && receipt.TargetKey == snapshot.TargetKey &&
				receipt.ContentHash == snapshot.ContentHash && receipt.MediaHash == snapshot.MediaHash &&
				receipt.SettingsHash == snapshot.SettingsHash
		}) {
			return false, nil
		}
	}
	return len(current) > 0, nil
}

// RequireReview runs at admission and again before a provider write. Posts that
// were never submitted retain their ordinary publishing behavior unless their
// workspace requires approval for every post.
func RequireReview(ctx context.Context, db bun.IDB, publicationID string) error {
	var post models.Publication
	if err := db.NewSelect().Model(&post).Where("id = ?", publicationID).Scan(ctx); err != nil {
		return err
	}
	if post.ReviewID == "" {
		required, err := workspaceRequiresReview(ctx, db, post.WorkspaceID)
		if err != nil || !required {
			return err
		}
		sent, err := sentByApprover(ctx, db, publicationID)
		if err != nil || sent {
			return err
		}
		return ErrWorkspaceReviewRequired
	}
	if post.ReviewState != "approved" {
		return ErrReviewRequired
	}
	var review models.PublicationReview
	if err := db.NewSelect().Model(&review).Where("id = ? AND publication_id = ? AND epoch = ? AND decision = ?", post.ReviewID, post.ID, post.ReviewEpoch, "approved").Scan(ctx); err != nil {
		return errors.Join(ErrReviewRequired, err)
	}
	// PostMovo fork: the approval holds after its reviewer left or got another role.
	// It names this exact version, and a scheduled post must not fail because of a
	// change in the team.
	current, err := ReviewFingerprints(ctx, db, post.ID)
	if err != nil {
		return err
	}
	// The stored fingerprints are jsonb, which PostgreSQL re-serializes, so
	// compare the decoded snapshots rather than the text.
	var approved, now []Snapshot
	if err := json.Unmarshal([]byte(review.FingerprintsJSON), &approved); err != nil {
		return errors.Join(ErrReviewRequired, err)
	}
	if err := json.Unmarshal([]byte(current), &now); err != nil {
		return err
	}
	if !slices.Equal(approved, now) {
		return ErrReviewRequired
	}
	return nil
}

// Approval pins effective text, media defaults, destinations and provider
// settings, independently of scheduling and delivery-generated projections.
func ReviewFingerprints(ctx context.Context, db bun.IDB, publicationID string) (string, error) {
	snapshots, err := reviewSnapshots(ctx, db, publicationID)
	if err != nil {
		return "", err
	}
	encoded, err := json.Marshal(snapshots)
	return string(encoded), err
}

func reviewSnapshots(ctx context.Context, db bun.IDB, publicationID string) ([]Snapshot, error) {
	var renditions []models.Rendition
	if err := db.NewSelect().Model(&renditions).Column("id").Where("publication_id = ?", publicationID).Order("position").Scan(ctx); err != nil {
		return nil, err
	}
	// Replacement row IDs are not authorship. Preserve the authored destination
	// order, with stable account and target identities inside each snapshot.
	renditionIDs := make([]string, 0, len(renditions))
	for _, rendition := range renditions {
		renditionIDs = append(renditionIDs, rendition.ID)
	}
	snapshots, err := snapshotsForRenditions(ctx, db, publicationID, renditionIDs)
	if err != nil {
		return nil, err
	}
	for index := range snapshots {
		snapshots[index].PublicationRevision = 0
	}
	return snapshots, nil
}

// requireReviewAdmission runs in the transaction that queues a post. It also
// reports whether the sender can approve posts, which their receipts record.
func requireReviewAdmission(ctx context.Context, db bun.IDB, input BatchInput) (bool, error) {
	approves, err := senderApproves(ctx, db, input.PublicationID, input.Actor)
	if err != nil {
		return false, err
	}
	immediate := input.Action == ActionPublish && input.PolicyMode == PolicyImmediate
	own, err := admitReview(ctx, db, input.PublicationID, approves, immediate)
	if err != nil || !own {
		return approves, err
	}
	// A request that is still open ends here; its approver has nothing left to decide.
	_, err = db.NewUpdate().Model((*models.Publication)(nil)).
		Set("review_id = NULL").Set("review_state = ''").Set("review_epoch = review_epoch + 1").
		Where("id = ? AND review_id IS NOT NULL", input.PublicationID).Exec(ctx)
	return approves, err
}

// Immediate delivery cannot replace the timing explicitly approved by a reviewer.
// Scheduled delivery and recovery retain their existing authored-time checks.
func requireUntimedReview(ctx context.Context, db bun.IDB, publicationID string) error {
	timed, err := db.NewSelect().TableExpr("publication_reviews AS review").
		Join("JOIN publications AS publication ON publication.review_id = review.id").
		Where("publication.id = ? AND review.includes_schedule = ?", publicationID, true).Exists(ctx)
	if err != nil {
		return err
	}
	if timed {
		return ErrReviewedForItsTime
	}
	return nil
}

// ReturnRequests ends the open requests that wait for somebody who can no longer
// decide them, so whoever sent them sees that the post needs another approver.
// An empty workspaceID means every workspace.
func ReturnRequests(ctx context.Context, db bun.IDB, workspaceID, reviewerID string) error {
	query := db.NewUpdate().Model((*models.Publication)(nil)).
		Set("review_state = 'needs_review'").Set("review_epoch = review_epoch + 1").
		Where("review_state = 'pending' AND review_id IN (?)", db.NewSelect().
			Model((*models.PublicationReview)(nil)).Column("id").Where("reviewer_id = ? AND decision = ''", reviewerID))
	if workspaceID != "" {
		query = query.Where("workspace_id = ?", workspaceID)
	}
	_, err := query.Exec(ctx)
	return err
}
