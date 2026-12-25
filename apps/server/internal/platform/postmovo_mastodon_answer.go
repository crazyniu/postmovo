package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
)

// answerStatus answers a status the way Mastodon's own apps do. It names the
// author, since Mastodon tells only people who are named about an answer, and
// it stays with the audience of the status instead of going out in public.
func (m *MastodonAdapter) answerStatus(ctx context.Context, accessToken, accountID, statusID, message string) (string, error) {
	body, err := DoRequest(ctx, http.MethodGet, m.compat.instanceURL+"/api/v1/statuses/"+url.PathEscape(statusID), nil, bearerHeaders(accessToken))
	if err != nil {
		return "", fmt.Errorf("reading the Mastodon post to answer: %w", err)
	}
	var status mastodonStatus
	if err := json.Unmarshal(body, &status); err != nil {
		return "", fmt.Errorf("decoding the Mastodon post to answer: %w", err)
	}
	if author := status.Account; author.Acct != "" && author.ID != accountID && !namesHandle(message, author.Acct) {
		message = "@" + author.Acct + " " + message
	}
	settings := map[string]any{}
	if status.Visibility != "" {
		settings["visibility"] = status.Visibility
	}
	result, err := m.Publish(ctx, accessToken, accountID, &PublishRequest{Content: message, ReplyToID: statusID, Settings: settings})
	return result.ExternalID, err
}

// namesHandle reports whether a text names exactly this account: "@maria" is
// neither "@maria2" nor "@maria@elsewhere.example".
func namesHandle(text, handle string) bool {
	return regexp.MustCompile(`(?i)(^|[^\w@/])@` + regexp.QuoteMeta(handle) + `($|[^\w@])`).MatchString(text)
}
