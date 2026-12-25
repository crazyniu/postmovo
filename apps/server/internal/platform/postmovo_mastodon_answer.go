package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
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

// A mention includes the whole username and its optional federation domain.
// Dots and hyphens inside those names are not sentence punctuation.
var mastodonAnswerMentionPattern = regexp.MustCompile(`(?i)@[a-z0-9_]+(?:[.-]+[a-z0-9_]+)*(?:@[\p{L}\p{N}\p{M}_ßς۽۾་〇]+(?:[.-]+[\p{L}\p{N}\p{M}_ßς۽۾་〇]+)*)?`)

// namesHandle reports whether the text names exactly this account, excluding
// email addresses and URL paths, and leaving trailing punctuation outside it.
func namesHandle(text, handle string) bool {
	for _, match := range mastodonAnswerMentionPattern.FindAllStringIndex(text, -1) {
		if match[0] > 0 {
			before, _ := utf8.DecodeLastRuneInString(text[:match[0]])
			if before == '@' || before == '/' || before == '=' || before == '_' || unicode.IsLetter(before) || unicode.IsNumber(before) || unicode.IsMark(before) {
				continue
			}
		}
		if strings.EqualFold(text[match[0]+1:match[1]], handle) {
			return true
		}
	}
	return false
}
