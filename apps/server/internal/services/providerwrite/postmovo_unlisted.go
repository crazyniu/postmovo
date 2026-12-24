package providerwrite

import (
	"time"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
)

// PostMovo fork: TikTok can report a post as published and name no public
// address for it: while its check still runs, and for good when the person
// chose friends or only me in the TikTok app. The post is out either way, so
// it must not end as an outcome nobody knows.

// addressWait is the last pause before a post counts as published without its
// address. Every pause is twice the one before it.
const addressWait = 4 * time.Minute

func publishedUnlisted(attempt *models.ProviderWriteAttempt) bool {
	return attempt.ProviderState == platform.ProviderStateUnlisted
}

// waitForAddress takes one more check of a published post that brought no
// address, and settles the post after the last one.
func waitForAddress(attempt *models.ProviderWriteAttempt, result platform.PublishResult, checkErr error) (platform.PublishResult, error) {
	if !publishedUnlisted(attempt) || result.SubmissionState == platform.PublishSubmissionAccepted || result.SubmissionState == platform.PublishSubmissionRejected {
		return result, checkErr
	}
	result.ProviderState = platform.ProviderStateUnlisted
	pause := attempt.ReconcileAfter.Sub(attempt.UpdatedAt)
	if pause < addressWait {
		result.ReconcileAfter = max(result.ReconcileAfter, 2*pause)
		return result, checkErr
	}
	accepted := platform.AcceptedPublishResult(attempt.ProviderReference)
	accepted.ProviderState = platform.ProviderStateUnlisted
	accepted.ProviderReference = attempt.ProviderReference
	return accepted, nil
}
