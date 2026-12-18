package oauthstate

import (
	"context"
	"encoding/json"
	"time"

	"github.com/openpost/backend/internal/models"
)

// Peek reads an unexpired state without consuming it (PostMovo: a callback
// learns whether it belongs to a hosted connect link before the OAuth flow
// consumes the state).
func (s *Store) Peek(ctx context.Context, state string) (*Payload, error) {
	challenge := new(models.AuthChallenge)
	if err := s.db.NewSelect().Model(challenge).
		Where("id = ?", state).Where("type = ?", challengeType).Where("expires_at > ?", time.Now().UTC()).
		Scan(ctx); err != nil {
		return nil, ErrInvalidState
	}
	var payload Payload
	if err := json.Unmarshal([]byte(challenge.Payload), &payload); err != nil {
		return nil, err
	}
	return &payload, nil
}
