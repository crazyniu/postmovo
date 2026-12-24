package notifications

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/jobregistry"
	"github.com/openpost/backend/internal/models"
)

type recordingPush struct {
	sent []PushMessage
	err  error
}

func (p *recordingPush) SendPush(_ context.Context, message PushMessage) error {
	p.sent = append(p.sent, message)
	return p.err
}

func pushTestService(t *testing.T) (*bun.DB, *Service, *recordingPush) {
	t.Helper()
	db := notificationsTestDB(t)
	port := &recordingPush{}
	service := NewService(db, Options{Push: port})
	for _, id := range []string{"session-1", "session-2"} {
		_, err := db.NewInsert().Model(&models.UserSession{ID: id, UserID: "user-1", ExpiresAt: time.Now().UTC().Add(time.Hour)}).Exec(t.Context())
		require.NoError(t, err)
	}
	return db, service, port
}

func savePhone(t *testing.T, service *Service, session, installation, language string) {
	t.Helper()
	require.NoError(t, service.SavePushDevice(t.Context(), PushDeviceInput{
		UserID: "user-1", SessionID: session, InstallationID: installation, Platform: "android", Language: language, AppVersion: "1.0.0",
	}))
}

// runPushJobs runs the queued push jobs once and clears them.
func runPushJobs(t *testing.T, db *bun.DB, service *Service) int {
	t.Helper()
	var jobs []models.Job
	require.NoError(t, db.NewSelect().Model(&jobs).Where("type = ?", jobregistry.TypePostmovoPush).Order("created_at ASC", "id ASC").Scan(t.Context()))
	for _, job := range jobs {
		require.NoError(t, service.HandleJob(t.Context(), job.Type, job.Payload))
	}
	_, err := db.NewDelete().Model((*models.Job)(nil)).Where("type = ?", jobregistry.TypePostmovoPush).Exec(t.Context())
	require.NoError(t, err)
	return len(jobs)
}

func recordFailure(t *testing.T, service *Service, delivery string) {
	t.Helper()
	outcome, err := NewPublicationResultOutcome(PublicationResultFacts{
		RecipientUserID: "user-1", WorkspaceID: "workspace-1", PublicationID: "post-1", DeliveryID: delivery,
		FailedDestinations: []string{"LinkedIn"},
	})
	require.NoError(t, err)
	require.NoError(t, service.Record(t.Context(), outcome))
}

func TestPushSpeaksEachPhonesLanguageAndOpensThePost(t *testing.T) {
	db, service, port := pushTestService(t)
	savePhone(t, service, "session-1", "phone-en", "en-GB")
	savePhone(t, service, "session-2", "phone-zh", "zh-Hant")

	recordFailure(t, service, "delivery-1")
	recordFailure(t, service, "delivery-1") // the same event is stored, and pushed, once
	require.Equal(t, 2, runPushJobs(t, db, service))
	require.Len(t, port.sent, 2)
	byPhone := map[string]PushMessage{}
	for _, message := range port.sent {
		byPhone[message.InstallationID] = message
	}
	require.Equal(t, "A post didn’t go out", byPhone["phone-en"].Title)
	require.Equal(t, "Not on LinkedIn", byPhone["phone-en"].Body)
	require.Equal(t, "有帖子没发出去", byPhone["phone-zh"].Title)
	require.Equal(t, "/post/post-1", byPhone["phone-en"].Data["path"])
}

func TestPushStopsForMutedReadSignedOutAndDeadPhones(t *testing.T) {
	db, service, port := pushTestService(t)
	savePhone(t, service, "session-1", "phone-1", "en")

	mute, err := service.CreateMute(t.Context(), MuteActor{UserID: "user-1"}, MuteCreate{Scope: MuteScopeAccount, EndsAt: time.Now().UTC().Add(time.Hour)})
	require.NoError(t, err)
	recordFailure(t, service, "muted")
	require.Zero(t, runPushJobs(t, db, service))
	_, err = db.NewDelete().Model((*models.UserNotificationMute)(nil)).Where("id = ?", mute.ID).Exec(t.Context())
	require.NoError(t, err)

	recordFailure(t, service, "read")
	_, err = db.NewUpdate().Model((*models.UserNotification)(nil)).Set("read_at = now()").Where("user_id = 'user-1'").Exec(t.Context())
	require.NoError(t, err)
	require.Equal(t, 1, runPushJobs(t, db, service))
	require.Empty(t, port.sent)

	recordFailure(t, service, "gone")
	port.err = ErrPushDeviceGone
	require.Equal(t, 1, runPushJobs(t, db, service))
	require.Len(t, port.sent, 1)
	recordFailure(t, service, "after")
	require.Zero(t, runPushJobs(t, db, service), "a dead phone is forgotten")

	savePhone(t, service, "session-2", "phone-2", "en")
	recordFailure(t, service, "signed-out")
	_, err = db.NewUpdate().Model((*models.UserSession)(nil)).Set("revoked_at = now()").Where("id = 'session-2'").Exec(t.Context())
	require.NoError(t, err)
	require.Equal(t, 1, runPushJobs(t, db, service))
	require.Len(t, port.sent, 1, "an ended session gets nothing")
}

func TestPhoneFollowsWhoeverSignedInLast(t *testing.T) {
	db, service, _ := pushTestService(t)
	savePhone(t, service, "session-1", "same-phone", "en")
	savePhone(t, service, "session-2", "same-phone", "en")
	var devices []models.PushDevice
	require.NoError(t, db.NewSelect().Model(&devices).Scan(t.Context()))
	require.Len(t, devices, 1)
	require.Equal(t, "session-2", devices[0].SessionID)
}

func TestThePhonesLanguageIsKeptForMailsUntilTheWebAppNamesOne(t *testing.T) {
	db, service, _ := pushTestService(t)
	language := func() string {
		var user models.User
		require.NoError(t, db.NewSelect().Model(&user).Where("id = 'user-1'").Scan(t.Context()))
		return user.Language
	}
	savePhone(t, service, "session-1", "phone-1", "tlh")
	require.Empty(t, language())
	savePhone(t, service, "session-1", "phone-1", "zh-Hant")
	require.Equal(t, "zh-TW", language())
	setLanguage(t, db, "de")
	savePhone(t, service, "session-1", "phone-1", "zh-Hant")
	require.Equal(t, "de", language())
}

func TestFreeSlotsAreToldOnceInTheWorkspacesEvening(t *testing.T) {
	db := notificationsTestDB(t)
	service := NewService(db)
	_, err := db.NewUpdate().Model((*models.Workspace)(nil)).Set("timezone = 'Asia/Taipei'").Where("id = 'workspace-1'").Exec(t.Context())
	require.NoError(t, err)
	var from, to time.Time
	service.SetFreeSlotCounter(func(_ context.Context, workspaceID string, start, end time.Time) (int, error) {
		require.Equal(t, "workspace-1", workspaceID)
		from, to = start.UTC(), end.UTC()
		return 2, nil
	})
	sweep := func(at time.Time) int {
		service.now = func() time.Time { return at }
		require.NoError(t, service.HandleJob(t.Context(), jobregistry.TypeQueueReminderSweep, "{}"))
		count, err := db.NewSelect().Model((*models.UserNotification)(nil)).Where("type = ?", TypeFreeSlots).Count(t.Context())
		require.NoError(t, err)
		return int(count)
	}
	evening := time.Date(2026, 9, 5, 11, 0, 0, 0, time.UTC) // 19:00 in Taipei
	require.Zero(t, sweep(evening), "off until the person asks for it")
	_, err = service.UpdatePreferences(t.Context(), "user-1", Preferences{TypeFreeSlots: {InApp: true, EmailFrequency: EmailFrequencyOff}})
	require.NoError(t, err)
	require.Zero(t, sweep(evening.Add(-4*time.Hour)), "not in the afternoon")
	require.Equal(t, 1, sweep(evening))
	require.Equal(t, 1, sweep(evening.Add(time.Hour)), "once an evening")
	require.Equal(t, time.Date(2026, 9, 5, 15, 59, 59, 0, time.UTC), from)
	require.Equal(t, time.Date(2026, 9, 6, 15, 59, 59, 0, time.UTC), to)
}
