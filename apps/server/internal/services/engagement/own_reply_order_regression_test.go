package engagement

import (
	"testing"
	"time"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/stretchr/testify/require"
)

func TestOwnAnswerBeforeItsParentInCollectionStillMarksItAnswered(t *testing.T) {
	for _, split := range []bool{false, true} {
		name := "same collection"
		if split {
			name = "separate collections"
		}
		t.Run(name, func(t *testing.T) {
			s := admissionTestService(t)
			var account models.SocialAccount
			require.NoError(t, s.db.NewSelect().Model(&account).Where("id = 'a'").Scan(t.Context()))
			var rendition models.Rendition
			require.NoError(t, s.db.NewSelect().Model(&rendition).Where("id = 'r'").Scan(t.Context()))
			var publication models.Publication
			require.NoError(t, s.db.NewSelect().Model(&publication).Where("id = 'p'").Scan(t.Context()))
			now := time.Now().UTC().Truncate(time.Second)
			answered := now.Add(-time.Minute)
			own := platform.Comment{ID: "own-answer", ParentID: "new-parent", Text: "Our answer", IsOurs: true, CreatedAt: answered.Format(time.RFC3339)}
			parent := platform.Comment{ID: "new-parent", Text: "Question", AuthorID: "someone-else", CreatedAt: now.Add(-2 * time.Minute).Format(time.RFC3339)}
			if split {
				require.NoError(t, s.persistEngagementComments(t.Context(), rendition, account, publication, []platform.Comment{own}, now))
				require.NoError(t, s.persistEngagementComments(t.Context(), rendition, account, publication, []platform.Comment{parent}, now))
			} else {
				require.NoError(t, s.persistEngagementComments(t.Context(), rendition, account, publication, []platform.Comment{own, parent}, now))
			}
			var item models.EngagementItem
			require.NoError(t, s.db.NewSelect().Model(&item).Where("social_account_id = ? AND remote_id = ?", account.ID, parent.ID).Scan(t.Context()))
			require.Equal(t, answered, item.RepliedAt)
			require.Equal(t, "Our answer", item.ReplyBody)
			require.False(t, item.ReadAt.IsZero())
		})
	}
}
