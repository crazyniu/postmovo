package oauthstate

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/openpost/backend/internal/models"
	"github.com/uptrace/bun"
)

const (
	challengeType = "oauth_state"
	defaultTTL    = 10 * time.Minute
	// cloudTTL outlasts the 30 minutes PostMovo's sign-in page stays open.
	cloudTTL = 35 * time.Minute
)

type Store struct {
	db  *bun.DB
	ttl time.Duration
}

type Payload struct {
	UserID          string `json:"user_id"`
	WorkspaceID     string `json:"workspace_id"`
	Platform        string `json:"platform"`
	ServerName      string `json:"server_name,omitempty"`
	ExecutionIntent string `json:"execution_intent"`
	// CodeVerifierEncrypted is a PKCE code verifier encrypted with the token
	// encryptor. It is never stored in plaintext.
	CodeVerifierEncrypted []byte `json:"code_verifier_encrypted,omitempty"`
	// ConnectLinkID is the PostMovo hosted connect link this authorization
	// started from, if any.
	ConnectLinkID string `json:"connect_link_id,omitempty"`
	// ConnectAttempt names the link's start this authorization belongs to.
	ConnectAttempt string `json:"connect_attempt,omitempty"`
	// App marks a sign-in the PostMovo phone app started and will finish.
	App bool `json:"app,omitempty"`
	// CloudWorkspaceID is the PostMovo account's workspace a self-hosted
	// server's channel signs in to, when it does so with an API key.
	CloudWorkspaceID string `json:"cloud_workspace_id,omitempty"`
}

func NewStore(db *bun.DB) *Store {
	return &Store{db: db, ttl: defaultTTL}
}

func (s *Store) Create(ctx context.Context, payload Payload) (string, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	ttl := s.ttl
	if payload.CloudWorkspaceID != "" {
		ttl = max(ttl, cloudTTL)
	}
	state := uuid.NewString()
	challenge := &models.AuthChallenge{
		ID:        state,
		UserID:    payload.UserID,
		Type:      challengeType,
		Payload:   string(raw),
		ExpiresAt: time.Now().UTC().Add(ttl),
		CreatedAt: time.Now().UTC(),
	}

	if _, err := s.db.NewInsert().Model(challenge).Exec(ctx); err != nil {
		return "", err
	}

	return state, nil
}

func (s *Store) Consume(ctx context.Context, state string) (*Payload, error) {
	challenge := new(models.AuthChallenge)
	if err := s.db.NewDelete().
		Model(challenge).
		Where("id = ?", state).
		Where("type = ?", challengeType).
		Returning("*").
		Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrInvalidState
		}
		return nil, err
	}

	if time.Now().UTC().After(challenge.ExpiresAt) {
		return nil, ErrExpiredState
	}

	var payload Payload
	if err := json.Unmarshal([]byte(challenge.Payload), &payload); err != nil {
		return nil, err
	}

	return &payload, nil
}

var (
	ErrInvalidState = errors.New("invalid oauth state")
	ErrExpiredState = errors.New("expired oauth state")
)
