package platform

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

// PostMovo fork: TikTok names a post's public video only once everyone can see
// it and TikTok has checked it. Until then PostMovo holds the id of the
// submission, which opens no link and has no numbers.

// ProviderStateUnlisted is the provider state of a post its network reports as
// published without naming a public address for it.
const ProviderStateUnlisted = "published_unresolved"

// AnalyticsCodeNotPublic marks a post without numbers because not everyone can
// see it on its network.
const AnalyticsCodeNotPublic = "post_not_public"

// PublicIDResolver finds the id a network gives a post once it is public, for
// posts that went out without one. While there is none, the error is an
// AnalyticsError with AnalyticsCodeNotPublic.
type PublicIDResolver interface {
	ResolvePublicID(ctx context.Context, accessToken, externalID string) (string, error)
}

func (t *TikTokAdapter) publishStatus(ctx context.Context, accessToken, publishID string) (tiktokPublishStatusResponse, error) {
	var response tiktokPublishStatusResponse
	body, err := DoJSON(ctx, http.MethodPost, tiktokPublishStatusURL, map[string]any{"publish_id": publishID}, map[string]string{headerAuthorization: bearerPrefix + accessToken})
	if err != nil {
		return response, fmt.Errorf("tiktok publish status: %w", err)
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return response, fmt.Errorf("decoding tiktok publish status: %w", err)
	}
	return response, response.Error.err("tiktok publish status")
}

func (r tiktokPublishStatusResponse) publicIDs() []string {
	return firstNonEmptyStringSlice(r.Data.PubliclyAvailablePostID, r.Data.PublicalyAvailablePostID)
}

// ResolvePublicID asks TikTok for the public video of a submission.
func (t *TikTokAdapter) ResolvePublicID(ctx context.Context, accessToken, externalID string) (string, error) {
	if numericContent.MatchString(externalID) {
		return externalID, nil
	}
	status, err := t.publishStatus(ctx, accessToken, externalID)
	var httpErr *HTTPError
	// TikTok may have forgotten the submission; the post never became public before.
	if err != nil && (!errors.As(err, &httpErr) || httpErr.Code != "invalid_publish_id") {
		return "", err
	}
	if ids := status.publicIDs(); len(ids) > 0 {
		return ids[0], nil
	}
	return "", NewAnalyticsError(AnalyticsStatusPending, AnalyticsCodeNotPublic)
}

// AnalyticsFailureMessage words the reason only TikTok gives.
func (t *TikTokAdapter) AnalyticsFailureMessage(_ AnalyticsStatus, code string) string {
	if code != AnalyticsCodeNotPublic {
		return ""
	}
	return "TikTok gives numbers only for posts everyone can see."
}
