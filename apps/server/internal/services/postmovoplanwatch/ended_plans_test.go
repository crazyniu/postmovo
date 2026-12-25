package postmovoplanwatch

import (
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/jobregistry"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/notifications"
)

// store adds a file of the given size that came at the given time.
func (test *watchTest) store(id string, size int64, at time.Time) {
	test.Helper()
	test.insert(&models.MediaAttachment{
		ID: id, WorkspaceID: "ws", FilePath: "files/" + id + ".jpg", ThumbnailsJSON: `{"sm":"sm_` + id + `.jpg"}`,
		MimeType: "image/jpeg", Size: size, FileHash: id, CreatedAt: at,
	})
}

// file returns the stored file, or nothing when it is gone with its row.
func (test *watchTest) file(id string) *models.MediaAttachment {
	test.Helper()
	media := new(models.MediaAttachment)
	err := test.db.NewSelect().Model(media).Where("id = ?", id).Scan(test.Context())
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	require.NoError(test, err)
	return media
}

// deletions returns what the storage was told to delete.
func (test *watchTest) deletions() string {
	test.Helper()
	var jobs []string
	require.NoError(test, test.db.NewSelect().Model((*models.Job)(nil)).Column("payload").Where("type = ?", jobregistry.TypeStorageDelete).Scan(test.Context(), &jobs))
	return strings.Join(jobs, "")
}

// day looks at the plans on a day after the start of the test.
func (test *watchTest) day(days int) []notifications.EmailMessage {
	test.Helper()
	test.watch.now = func() time.Time { return testNow.AddDate(0, 0, days) }
	return test.look(jobregistry.TypePostmovoPlanSweep, "{}")
}

// endedPlan is a customer whose plan ended at testNow, with a draft that uses
// one of the two files from that time and one file that came later.
func endedPlan(t *testing.T) *watchTest {
	test := newWatchTest(t)
	test.store("in-draft", 3<<29, testNow.AddDate(0, -1, 0))
	test.store("unused", 1<<29, testNow.AddDate(0, -1, 0))
	test.insert(
		&models.Publication{ID: "draft", WorkspaceID: "ws", CreatedByID: "owner", ContentProfile: models.ContentProfileShortText, Status: models.PublicationStatusDraft, SourceText: "Words"},
		&models.PublicationSegment{ID: "draft-1", PublicationID: "draft", Body: "Words"},
		&models.PublicationSegmentMedia{SegmentID: "draft-1", MediaID: "in-draft"},
	)
	test.subscribe("active", "monthly", testNow.Add(time.Hour))
	require.Empty(t, test.day(0), "the plan runs")
	test.subscribe("canceled", "monthly", testNow)
	require.Empty(t, test.day(0), "it has just ended")
	test.store("later", 1000, testNow.AddDate(0, 0, 10))
	return test
}

func TestMediaGoesNinetyDaysAfterAPlanEnded(t *testing.T) {
	t.Parallel()
	test := endedPlan(t)
	require.Empty(t, test.day(81))

	mails := test.day(82)
	require.Len(t, mails, 1)
	require.Equal(t, "owner@example.test", mails[0].Recipient)
	require.Equal(t, "Your media will be deleted on April 20, 2027", mails[0].Title)
	require.Contains(t, mails[0].Body, "You have 2 GB stored.")
	require.Equal(t, "https://app.example.test/settings?tab=plans&workspace_id=ws", mails[0].ActionURL)
	require.Equal(t, "https://app.example.test/media?workspace_id=ws", mails[0].SecondURL)

	test.day(83)
	require.Len(t, test.day(89), 1, "no second mail")
	require.NotNil(t, test.file("unused"), "the time isn't over")

	test.day(90)
	require.Nil(t, test.file("unused"))
	left := test.file("in-draft")
	require.True(t, left.FileDeleted(), "the draft still names it")
	require.Empty(t, left.FilePath)
	require.Zero(t, left.Size)
	require.NotEqual(t, "in-draft", left.FileHash, "the same file can be uploaded again")
	require.False(t, test.file("later").FileDeleted(), "it came after the plan")
	var words string
	require.NoError(t, test.db.NewSelect().Model((*models.PublicationSegment)(nil)).Column("body").Where("id = 'draft-1'").Scan(t.Context(), &words))
	require.Equal(t, "Words", words)

	deleted := test.deletions()
	for _, key := range []string{"in-draft.jpg", "sm_in-draft.jpg", "unused.jpg", "sm_unused.jpg"} {
		require.Contains(t, deleted, `"`+key+`"`)
	}
	require.NotContains(t, deleted, "later")

	test.day(200)
	require.NotNil(t, test.file("later"))
}

func TestANewPlanKeepsTheMedia(t *testing.T) {
	t.Parallel()
	test := endedPlan(t)
	require.Len(t, test.day(82), 1)
	test.day(83)
	test.subscribe("active", "monthly", testNow.AddDate(1, 0, 0))
	test.day(90)
	require.NotNil(t, test.file("unused"))
	require.False(t, test.file("in-draft").FileDeleted())

	test.subscribe("canceled", "monthly", testNow)
	test.day(91)
	test.day(172)
	require.NotNil(t, test.file("unused"), "the 90 days start with the new end")
}

func TestNothingIsDeletedWithoutAWeeksNotice(t *testing.T) {
	t.Parallel()
	test := endedPlan(t)
	mails := test.day(120)
	require.Len(t, mails, 1)
	require.Equal(t, "Your media will be deleted on May 28, 2027", mails[0].Title)
	test.day(121)
	test.day(127)
	require.NotNil(t, test.file("unused"))
	test.day(128)
	require.Nil(t, test.file("unused"))

	alone := endedPlan(t)
	_, err := alone.db.NewDelete().Model((*models.OrganizationMember)(nil)).Where("organization_id = 'org'").Exec(t.Context())
	require.NoError(t, err)
	for _, day := range []int{82, 83, 90, 200, 300} {
		alone.day(day)
	}
	require.NotNil(t, alone.file("unused"), "nobody could be told")
}

func TestAMailThatIsNotOutKeepsTheMedia(t *testing.T) {
	t.Parallel()
	for status, again := range map[string]struct {
		day   int
		title string
	}{
		// One that still waits may go out any time, so there is no second one until then.
		jobregistry.StatusPending:    {96, "Your media will be deleted on May 4, 2027"},
		jobregistry.StatusProcessing: {96, "Your media will be deleted on May 4, 2027"},
		jobregistry.StatusFailed:     {95, "Your media will be deleted on May 3, 2027"},
	} {
		t.Run(status, func(t *testing.T) {
			t.Parallel()
			test := endedPlan(t)
			test.mailsStay = status
			for _, day := range []int{82, 83, 89} {
				require.Empty(t, test.day(day))
			}
			if status != jobregistry.StatusFailed {
				require.Empty(t, test.day(94))
			}
			test.mailsStay = ""
			require.NotNil(t, test.file("unused"), "the day has come, but not the mail")

			test.day(95)
			mails := test.day(again.day)
			require.Equal(t, again.title, mails[len(mails)-1].Title, "a new day, eight days on")
			test.day(again.day + 1)
			test.day(again.day + 7)
			require.NotNil(t, test.file("unused"))
			require.False(t, test.file("in-draft").FileDeleted())
			require.Empty(t, test.deletions())
			test.day(again.day + 8)
			require.Nil(t, test.file("unused"))
		})
	}
}

func TestAMailSentTooLateNamesANewDay(t *testing.T) {
	t.Parallel()
	test := endedPlan(t)
	test.mailsStay = jobregistry.StatusPending
	test.day(82)
	test.mailsStay = ""
	require.Len(t, test.day(88), 1, "out two days before the day it names")
	test.day(89)
	require.Len(t, test.day(90), 2)
	require.NotNil(t, test.file("unused"))
	test.day(91)
	test.day(97)
	require.NotNil(t, test.file("unused"))
	test.day(98)
	require.Nil(t, test.file("unused"))
}

// A sweep read that there is no plan. Before it deletes, somebody chooses one.
func TestAPlanChosenDuringTheSweepKeepsTheMedia(t *testing.T) {
	t.Parallel()
	due := func(t *testing.T) (*watchTest, models.EndedPlan) {
		test := endedPlan(t)
		test.day(82)
		test.day(83)
		var ended models.EndedPlan
		require.NoError(t, test.db.NewSelect().Model(&ended).Scan(t.Context()))
		require.False(t, ended.NoticeSentAt.IsZero())
		test.watch.now = func() time.Time { return testNow.AddDate(0, 0, 90) }
		return test, ended
	}
	kept := func(test *watchTest) {
		require.NotNil(test, test.file("unused"))
		require.False(test, test.file("in-draft").FileDeleted())
		require.Empty(test, test.deletions())
	}

	t.Run("chosen before the deletion begins", func(t *testing.T) {
		t.Parallel()
		test, ended := due(t)
		test.subscribe("active", "monthly", testNow.AddDate(1, 0, 0))
		require.NoError(t, test.watch.deleteMedia(t.Context(), ended))
		kept(test)

		test.subscribe("canceled", "monthly", testNow)
		require.NoError(t, test.watch.deleteMedia(t.Context(), ended), "the end the sweep knows is not the last one")
		test.day(91)
		require.NoError(t, test.watch.deleteMedia(t.Context(), ended))
		kept(test)
	})
	t.Run("being stored while the deletion begins", func(t *testing.T) {
		t.Parallel()
		test, ended := due(t)
		tx, err := test.db.BeginTx(t.Context(), nil)
		require.NoError(t, err)
		_, err = tx.NewUpdate().Model((*models.OrganizationPlan)(nil)).Set("plan = 'team', subscription_status = 'active'").Where("organization_id = 'org'").Exec(t.Context())
		require.NoError(t, err)
		done := make(chan error, 1)
		go func() { done <- test.watch.deleteMedia(t.Context(), ended) }()
		require.Eventually(t, func() bool {
			waits, err := test.db.NewSelect().TableExpr("pg_stat_activity").Where("datname = current_database() AND wait_event_type = 'Lock'").Count(t.Context())
			return err == nil && waits > 0
		}, 10*time.Second, 10*time.Millisecond)
		require.NoError(t, tx.Commit())
		require.NoError(t, <-done)
		kept(test)
	})
}

func TestOnlyAnEndedPlanCounts(t *testing.T) {
	t.Parallel()
	never := newWatchTest(t)
	never.store("file", 1000, testNow.AddDate(0, -1, 0))
	free := endedPlan(t)
	free.plans.Sell(testNow.AddDate(1, 0, 0)) // Its organization is from the time of the Free plan.
	for _, test := range []*watchTest{never, free} {
		require.Empty(t, test.day(83))
		require.Empty(t, test.day(120))
		count, err := test.db.NewSelect().Model((*models.EndedPlan)(nil)).Count(t.Context())
		require.NoError(t, err)
		require.Zero(t, count)
	}
	require.NotNil(t, never.file("file"))
	require.NotNil(t, free.file("unused"))
}
