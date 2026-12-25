package notifications

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/jobregistry"
	"github.com/openpost/backend/internal/models"
)

// PostMovo: mails about an organization's plan, such as the one before its
// free trial costs money. They go to the billing address, which may belong to
// nobody with an account, and no setting turns them off.

// EmailClassificationPlan marks a mail about a plan.
const EmailClassificationPlan = "plan"

// PlanMail is a mail about a plan, in its reader's words. The links are paths
// in the app.
type PlanMail struct {
	// Key names what the mail is about. The same key sends one mail, however
	// often it is asked for within a month.
	Key       string
	Language  string
	Recipient string
	Title     string
	Body      string
	// Label and Href are the button, the second ones a quiet link below it.
	Label, Href             string
	SecondLabel, SecondHref string
}

func planMailJobID(key string) string {
	return uuid.NewSHA1(uuid.NameSpaceOID, []byte("plan-mail\x00"+key)).String()
}

// PlanMailAsked reports whether the mail of the key is on its way or out.
func (s *Service) PlanMailAsked(ctx context.Context, key string) (bool, error) {
	return s.db.NewSelect().Model((*models.Job)(nil)).Where("id = ?", planMailJobID(key)).Exists(ctx)
}

// PlanMailState reports whether the mail of the key went out, and whether it still
// may. Neither means that it failed for good or was never written.
func (s *Service) PlanMailState(ctx context.Context, key string) (sent, waiting bool, err error) {
	var status string
	err = s.db.NewSelect().Model((*models.Job)(nil)).Column("status").Where("id = ?", planMailJobID(key)).Scan(ctx, &status)
	if errors.Is(err, sql.ErrNoRows) {
		return false, false, nil
	}
	return status == jobregistry.StatusCompleted, status == jobregistry.StatusPending || status == jobregistry.StatusProcessing, err
}

// SendPlanMail queues the mail. A server that sends no mail has nothing to do.
func (s *Service) SendPlanMail(ctx context.Context, db bun.IDB, mail PlanMail) error {
	if s.email == nil || strings.TrimSpace(mail.Recipient) == "" {
		return nil
	}
	id := planMailJobID(mail.Key)
	payload, err := json.Marshal(emailDeliveryJob{
		DeliveryID: id, Classification: EmailClassificationPlan, Language: mail.Language, Recipient: strings.TrimSpace(mail.Recipient),
		Title: mail.Title, Body: mail.Body, ActionLabel: mail.Label, Href: mail.Href, SecondLabel: mail.SecondLabel, SecondHref: mail.SecondHref,
	})
	if err != nil {
		return fmt.Errorf("encode plan mail: %w", err)
	}
	_, _, err = jobregistry.Enqueue(ctx, db, jobregistry.Spec{Type: JobTypeEmailDelivery, Payload: string(payload), RunAt: s.now(), ID: id, Coalesce: true})
	return err
}

func (s *Service) handlePlanMail(ctx context.Context, job emailDeliveryJob) error {
	link := func(href string) string {
		if s.publicURL == "" || !isSafeLocalNotificationHref(href) {
			return ""
		}
		return s.publicURL + href
	}
	err := s.email.DeliverNotificationEmail(ctx, EmailMessage{
		Language: job.Language, Recipient: job.Recipient, Title: job.Title, Body: job.Body,
		ActionLabel: job.ActionLabel, ActionURL: link(job.Href), SecondLabel: job.SecondLabel, SecondURL: link(job.SecondHref),
		IdempotencyKey: "notification-" + job.DeliveryID,
	})
	if err != nil {
		// Provider responses may echo the address or the amount.
		return errors.New("plan email delivery failed")
	}
	return nil
}
