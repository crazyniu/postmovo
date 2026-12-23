package voiceprofiles

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/openpost/backend/internal/database"
	"github.com/uptrace/bun"
)

type profileRow struct {
	bun.BaseModel `bun:"table:voice_profiles"`

	ID             string    `bun:",pk"`
	WorkspaceID    string    `bun:"workspace_id,notnull"`
	Name           string    `bun:"name,notnull"`
	NormalizedName string    `bun:"normalized_name,notnull"`
	IsDefault      bool      `bun:"is_default,notnull"`
	Revision       int       `bun:"revision,notnull"`
	SchemaVersion  int       `bun:"schema_version,notnull"`
	DefinitionJSON string    `bun:"definition_json,notnull,default:'{}'"`
	CreatedByID    string    `bun:"created_by_id,notnull"`
	CreatedAt      time.Time `bun:"created_at,notnull"`
	UpdatedAt      time.Time `bun:"updated_at,notnull"`
}

type assignmentRow struct {
	bun.BaseModel `bun:"table:voice_profile_account_assignments"`

	SocialAccountID string    `bun:"social_account_id,pk"`
	WorkspaceID     string    `bun:"workspace_id,notnull"`
	VoiceProfileID  string    `bun:"voice_profile_id,notnull"`
	CreatedAt       time.Time `bun:"created_at,notnull"`
	UpdatedAt       time.Time `bun:"updated_at,notnull"`
}

type socialAccountRow struct {
	bun.BaseModel `bun:"table:social_accounts"`

	ID          string `bun:"id,pk"`
	WorkspaceID string `bun:"workspace_id"`
	IsActive    bool   `bun:"is_active"`
}

// Service resolves the voice a Workspace writes in, for the publication builder
// and the MCP writing context.
type Service struct {
	db *bun.DB
}

func New(db *bun.DB) *Service {
	return &Service{db: db}
}

func (s *Service) Get(ctx context.Context, workspaceID, profileID string) (Profile, error) {
	row, err := s.loadProfile(ctx, s.db, workspaceID, profileID)
	if err != nil {
		return Profile{}, err
	}
	return profileFromRow(row)
}

func (s *Service) Default(ctx context.Context, workspaceID string) (Profile, error) {
	workspaceID, err := requiredID(workspaceID, "workspace_id")
	if err != nil {
		return Profile{}, err
	}
	if s == nil || s.db == nil {
		return Profile{}, ErrUnavailable
	}
	var row profileRow
	err = s.db.NewSelect().Model(&row).
		Where("workspace_id = ? AND is_default = ?", workspaceID, true).
		Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return Profile{}, ErrDefaultRequired
	}
	if err != nil {
		return Profile{}, fmt.Errorf("%w: load default profile", ErrUnavailable)
	}
	return profileFromRow(row)
}

//nolint:gocyclo // Resolution joins workspace ownership, account assignments, and the frozen default fallback.
func (s *Service) Resolve(ctx context.Context, input ResolveInput) ([]EffectiveProfile, error) {
	workspaceID, err := requiredID(input.WorkspaceID, "workspace_id")
	if err != nil {
		return nil, err
	}
	accountIDs, err := uniqueIDs(input.AccountIDs, "account_ids")
	if err != nil {
		return nil, err
	}
	if len(accountIDs) == 0 {
		return []EffectiveProfile{}, nil
	}
	if s == nil || s.db == nil {
		return nil, ErrUnavailable
	}
	if err := requireAccounts(ctx, s.db, workspaceID, accountIDs); err != nil {
		return nil, err
	}
	if overrideID := strings.TrimSpace(input.PublicationVoiceProfileID); overrideID != "" {
		profile, err := s.Get(ctx, workspaceID, overrideID)
		if err != nil {
			return nil, err
		}
		out := make([]EffectiveProfile, 0, len(accountIDs))
		for _, accountID := range accountIDs {
			out = append(out, EffectiveProfile{AccountID: accountID, Source: ResolutionPublicationOverride, Profile: profile})
		}
		return out, nil
	}

	defaultProfile, err := s.Default(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	var assignments []assignmentRow
	err = s.db.NewSelect().Model(&assignments).
		Where("workspace_id = ?", workspaceID).
		Where("social_account_id IN (?)", bun.List(accountIDs)).
		Scan(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: load account assignments", ErrUnavailable)
	}
	assignmentByAccount := make(map[string]string, len(assignments))
	profileIDs := make([]string, 0, len(assignments))
	for _, assignment := range assignments {
		assignmentByAccount[assignment.SocialAccountID] = assignment.VoiceProfileID
		profileIDs = append(profileIDs, assignment.VoiceProfileID)
	}
	profileByID := map[string]Profile{}
	if len(profileIDs) > 0 {
		var rows []profileRow
		if err := s.db.NewSelect().Model(&rows).
			Where("workspace_id = ?", workspaceID).
			Where("id IN (?)", bun.List(profileIDs)).
			Scan(ctx); err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%w: load assigned profiles", ErrUnavailable)
		}
		profiles, err := profilesFromRows(rows)
		if err != nil {
			return nil, err
		}
		for _, profile := range profiles {
			profileByID[profile.ID] = profile
		}
	}

	out := make([]EffectiveProfile, 0, len(accountIDs))
	for _, accountID := range accountIDs {
		if profileID := assignmentByAccount[accountID]; profileID != "" {
			profile, ok := profileByID[profileID]
			if !ok {
				return nil, fmt.Errorf("%w: account assignment references a missing profile", ErrUnavailable)
			}
			out = append(out, EffectiveProfile{AccountID: accountID, Source: ResolutionAccountOverride, Profile: profile})
			continue
		}
		out = append(out, EffectiveProfile{AccountID: accountID, Source: ResolutionWorkspaceDefault, Profile: defaultProfile})
	}
	return out, nil
}

// SeedDefault inserts the default Voice Profile inside a Workspace-creation
// transaction. It is idempotent if the caller retries the transaction.
func SeedDefault(ctx context.Context, db bun.IDB, input DefaultSeed) (Profile, error) {
	workspaceID, err := requiredID(input.WorkspaceID, "workspace_id")
	if err != nil {
		return Profile{}, err
	}
	if db == nil {
		return Profile{}, ErrUnavailable
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		name = "Default voice"
	}
	name, normalizedName, err := normalizeName(name)
	if err != nil {
		return Profile{}, err
	}
	now := input.Now.UTC()
	if now.IsZero() {
		now = time.Now().UTC()
	}
	var existing profileRow
	err = db.NewSelect().Model(&existing).
		Where("workspace_id = ? AND is_default = ?", workspaceID, true).
		Scan(ctx)
	if err == nil {
		return profileFromRow(existing)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return Profile{}, fmt.Errorf("%w: inspect default profile", ErrUnavailable)
	}
	definition, definitionJSON, err := normalizeDefinition(Definition{})
	if err != nil {
		return Profile{}, err
	}
	row := profileRow{
		ID: "default:" + workspaceID, WorkspaceID: workspaceID, Name: name, NormalizedName: normalizedName,
		IsDefault: true, Revision: 1, SchemaVersion: DefinitionSchemaVersion,
		DefinitionJSON: definitionJSON, CreatedByID: strings.TrimSpace(input.CreatedByID),
		CreatedAt: now, UpdatedAt: now,
	}
	if _, err := db.NewInsert().Model(&row).Exec(ctx); err != nil {
		if isUniqueViolation(err) {
			if loadErr := db.NewSelect().Model(&existing).
				Where("workspace_id = ? AND is_default = ?", workspaceID, true).
				Scan(ctx); loadErr == nil {
				return profileFromRow(existing)
			}
		}
		return Profile{}, writeError(err, "seed default profile")
	}
	return Profile{
		ID: row.ID, WorkspaceID: workspaceID, Name: name, IsDefault: true,
		Revision: 1, SchemaVersion: DefinitionSchemaVersion, Definition: definition,
		CreatedAt: now, UpdatedAt: now,
	}, nil
}

func (s *Service) loadProfile(ctx context.Context, db bun.IDB, workspaceID, profileID string) (profileRow, error) {
	workspaceID, err := requiredID(workspaceID, "workspace_id")
	if err != nil {
		return profileRow{}, err
	}
	profileID, err = requiredID(profileID, "profile_id")
	if err != nil {
		return profileRow{}, err
	}
	if db == nil {
		return profileRow{}, ErrUnavailable
	}
	var row profileRow
	err = db.NewSelect().Model(&row).
		Where("id = ? AND workspace_id = ?", profileID, workspaceID).
		Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return profileRow{}, ErrNotFound
	}
	if err != nil {
		return profileRow{}, fmt.Errorf("%w: load profile", ErrUnavailable)
	}
	return row, nil
}

func profilesFromRows(rows []profileRow) ([]Profile, error) {
	profiles := make([]Profile, 0, len(rows))
	for _, row := range rows {
		profile, err := profileFromRow(row)
		if err != nil {
			return nil, err
		}
		profiles = append(profiles, profile)
	}
	return profiles, nil
}

func profileFromRow(row profileRow) (Profile, error) {
	if row.SchemaVersion != DefinitionSchemaVersion {
		return Profile{}, fmt.Errorf("%w: unsupported definition schema version", ErrUnavailable)
	}
	decoder := json.NewDecoder(strings.NewReader(row.DefinitionJSON))
	decoder.DisallowUnknownFields()
	var definition Definition
	if err := decoder.Decode(&definition); err != nil {
		return Profile{}, fmt.Errorf("%w: invalid stored definition", ErrUnavailable)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		return Profile{}, fmt.Errorf("%w: invalid stored definition", ErrUnavailable)
	}
	normalized, _, err := normalizeDefinition(definition)
	if err != nil {
		return Profile{}, fmt.Errorf("%w: invalid stored definition", ErrUnavailable)
	}
	return Profile{
		ID: row.ID, WorkspaceID: row.WorkspaceID, Name: row.Name, IsDefault: row.IsDefault,
		Revision: row.Revision, SchemaVersion: row.SchemaVersion, Definition: normalized,
		CreatedAt: row.CreatedAt.UTC(), UpdatedAt: row.UpdatedAt.UTC(),
	}, nil
}

func requireAccounts(ctx context.Context, db bun.IDB, workspaceID string, accountIDs []string) error {
	if len(accountIDs) == 0 {
		return nil
	}
	var rows []socialAccountRow
	err := db.NewSelect().Model(&rows).
		Column("id", "workspace_id", "is_active").
		Where("workspace_id = ? AND is_active = ?", workspaceID, true).
		Where("id IN (?)", bun.List(accountIDs)).
		Scan(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%w: load accounts", ErrUnavailable)
	}
	if len(rows) != len(accountIDs) {
		return fmt.Errorf("%w: account is inactive, missing, or outside the workspace", ErrNotFound)
	}
	return nil
}

func requiredID(value, field string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" || len(value) > 128 {
		return "", fmt.Errorf("%w: %s is required", ErrInvalidInput, field)
	}
	return value, nil
}

func uniqueIDs(values []string, field string) ([]string, error) {
	out := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		id, err := requiredID(value, field)
		if err != nil {
			return nil, err
		}
		if _, exists := seen[id]; exists {
			return nil, fmt.Errorf("%w: %s must be unique", ErrInvalidInput, field)
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out, nil
}

func writeError(err error, action string) error {
	if errors.Is(err, ErrInvalidInput) || errors.Is(err, ErrNotFound) || errors.Is(err, ErrDefaultRequired) {
		return err
	}
	if isUniqueViolation(err) {
		return fmt.Errorf("%w: profile name or default already exists", ErrConflict)
	}
	return fmt.Errorf("%w: %s", ErrUnavailable, action)
}

func isUniqueViolation(err error) bool {
	return database.IsUniqueViolation(err)
}
