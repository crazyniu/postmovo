package publisher

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/notifications"
)

func TestReminderDestinationIsNeverSentAndRemindsItsAuthor(t *testing.T) {
	adapter := &fakePublisherAdapter{externalID: "never"}
	srv := newPublisherLifecycleTestServer(t, adapter)
	srv.service.SetNotificationService(notifications.NewService(srv.db))
	_, err := srv.db.NewUpdate().Model((*models.Rendition)(nil)).
		Set("delivery_mode = ?", models.DeliveryReminder).Set("status = ?", models.RenditionStatusScheduled).
		Where("id = 'rendition-1'").Exec(t.Context())
	require.NoError(t, err)

	require.NoError(t, srv.publishPublication(t))
	require.Zero(t, adapter.publishCalls)

	var rendition models.Rendition
	require.NoError(t, srv.db.NewSelect().Model(&rendition).Where("id = 'rendition-1'").Scan(t.Context()))
	require.Equal(t, models.RenditionStatusScheduled, rendition.Status)
	require.Empty(t, rendition.ErrorMessage)
	var publication models.Publication
	require.NoError(t, srv.db.NewSelect().Model(&publication).Where("id = 'publication-1'").Scan(t.Context()))
	require.Equal(t, models.PublicationStatusScheduled, publication.Status, "waiting is neither sent nor failed")

	var notes []models.UserNotification
	require.NoError(t, srv.db.NewSelect().Model(&notes).Scan(t.Context()))
	require.Len(t, notes, 1)
	require.Equal(t, notifications.TypePostReminder, notes[0].Type)

	// "In 30 min": the later reminder asks again, once.
	later := time.Now().UTC().Add(30 * time.Minute).Truncate(time.Second)
	_, err = srv.db.NewUpdate().Model((*models.Rendition)(nil)).Set("remind_at = ?", later).Where("id = 'rendition-1'").Exec(t.Context())
	require.NoError(t, err)
	require.NoError(t, notifications.ScheduleReminder(t.Context(), srv.db, "rendition-1", later))
	require.NoError(t, notifications.ScheduleReminder(t.Context(), srv.db, "rendition-1", later.Add(-time.Minute)))
	var jobs []models.Job
	require.NoError(t, srv.db.NewSelect().Model(&jobs).Where("type = 'postmovo_post_reminder'").Scan(t.Context()))
	require.Len(t, jobs, 2)
	for _, job := range jobs {
		require.NoError(t, notifications.NewService(srv.db).HandleJob(t.Context(), job.Type, job.Payload))
	}
	count, err := srv.db.NewSelect().Model((*models.UserNotification)(nil)).Count(t.Context())
	require.NoError(t, err)
	require.EqualValues(t, 2, count, "the replaced time stays silent")
}
