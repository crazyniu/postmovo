package publicationbuilder

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
)

var ErrInvalidOption = errors.New("invalid post option changes")

type OptionEdit struct {
	AccountID string        `json:"account_id"`
	Segments  []SegmentPlan `json:"segments" minItems:"1" maxItems:"25"`
}

// CommitOption explicitly chooses one alternative and creates its draft.
func (application *Application) CommitOption(ctx context.Context, userID, buildID, optionID string, expectedRevision int, edits []OptionEdit, publications PublicationApplication) (Build, error) {
	build, err := application.Get(ctx, userID, buildID)
	if err != nil {
		return Build{}, err
	}
	if build.Result == nil {
		return Build{}, ErrBuildNotReady
	}
	if build.Result.SelectedOptionID != "" {
		if build.Result.SelectedOptionID != optionID {
			return Build{}, ErrBuildNotReady
		}
		return application.Commit(ctx, userID, buildID, publications)
	}
	if build.State != BuildStateReady {
		return Build{}, ErrBuildNotReady
	}
	if build.Revision != expectedRevision {
		return Build{}, ErrBuildNotReady
	}
	index := slices.IndexFunc(build.Result.Options, func(option PostOption) bool { return option.ID == optionID })
	if index < 0 {
		return Build{}, ErrInvalidOption
	}
	selected := build.Result.Options[index].Result()
	selected.Sources = build.Result.Sources
	selected.Options = build.Result.Options
	selected.SelectedOptionID = optionID
	if err := applyOptionEdits(&selected, optionValidationInput(build), edits); err != nil {
		return Build{}, errors.Join(ErrInvalidOption, err)
	}
	record, request, err := application.loadOptionRequest(ctx, userID, buildID, build.Revision)
	if err != nil {
		return Build{}, err
	}
	if err := application.validateCommitSourceMedia(ctx, build.WorkspaceID, selectedSourceMediaIDs(request.Assets, selected)); err != nil {
		return Build{}, err
	}
	if err := application.recordOptionSelection(ctx, record, request, selected); err != nil {
		return Build{}, err
	}
	return application.Commit(ctx, userID, buildID, publications)
}

func applyOptionEdits(result *BuildResult, input BuildInput, edits []OptionEdit) error {
	seen := map[string]bool{}
	for _, edit := range edits {
		index := slices.IndexFunc(result.Destinations, func(destination DestinationPlan) bool { return destination.AccountID == edit.AccountID })
		if index < 0 || seen[edit.AccountID] {
			return errors.New("unknown or repeated edited destination")
		}
		seen[edit.AccountID] = true
		plan := &result.Destinations[index]
		plan.Segments = edit.Segments
		account := slices.IndexFunc(input.Destinations, func(destination Destination) bool { return destination.AccountID == edit.AccountID })
		if account < 0 {
			return errors.New("edited account is unavailable")
		}
		policy, _ := policyFor(plan.Platform)
		if err := validateDestinationPlan(*plan, input.Destinations[account], policy, sourceReferenceCatalogFor(input)); err != nil {
			return err
		}
	}
	if len(result.Destinations) > 0 && len(result.Destinations[0].Segments) > 0 {
		result.CanonicalText = result.Destinations[0].Segments[0].Body
	}
	return nil
}

func MediaRequirement(plan MediaPlan) map[string]any {
	kind := ""
	switch plan.Treatment {
	case "attach_image":
		kind = "image"
	case "attach_video":
		kind = "video"
	default:
		return nil
	}
	return map[string]any{"kind": kind, "brief": plan.Brief}
}

func optionValidationInput(build Build) BuildInput {
	input := build.Input
	if build.Result != nil {
		for _, source := range build.Result.Sources {
			if !slices.ContainsFunc(input.Sources, func(existing SourceMaterial) bool { return existing.ID == source.ID }) {
				input.Sources = append(input.Sources, SourceMaterial{ID: source.ID, Kind: source.Kind, Label: source.Label, MIMEType: source.MIMEType, Publishable: source.Publishable})
			}
		}
	}
	return input
}

// SaveOption retains author edits without choosing or publishing an alternative.
func (application *Application) SaveOption(ctx context.Context, userID, buildID, optionID string, revision int, edits []OptionEdit) (Build, error) {
	build, err := application.Get(ctx, userID, buildID)
	if err != nil {
		return Build{}, err
	}
	if build.State != BuildStateReady || build.Result == nil || build.Result.SelectedOptionID != "" {
		return Build{}, ErrBuildNotReady
	}
	index := slices.IndexFunc(build.Result.Options, func(option PostOption) bool { return option.ID == optionID })
	if index < 0 {
		return Build{}, ErrInvalidOption
	}
	if build.Revision != revision {
		if build.Revision == revision+1 && optionEditsMatch(build.Result.Options[index], edits) {
			return build, nil
		}
		return Build{}, ErrBuildNotReady
	}

	edited := build.Result.Options[index].Result()
	if err := applyOptionEdits(&edited, optionValidationInput(build), edits); err != nil {
		return Build{}, errors.Join(ErrInvalidOption, err)
	}
	option := &build.Result.Options[index]
	option.CanonicalText, option.Destinations = edited.CanonicalText, edited.Destinations
	encoded, err := json.Marshal(build.Result)
	if err != nil {
		return Build{}, err
	}
	updated, err := application.db.NewUpdate().Model((*BuildRecord)(nil)).Set("result_json = ?", string(encoded)).Set("revision = revision + 1").Set("updated_at = ?", application.now().UTC()).Where("id = ? AND created_by_id = ? AND state = ? AND phase = ? AND revision = ?", buildID, userID, BuildStateReady, BuildPhaseReady, revision).Exec(ctx)
	if err != nil {
		return Build{}, err
	}
	count, err := updated.RowsAffected()
	if err != nil {
		return Build{}, err
	}
	if count != 1 {
		return Build{}, ErrBuildNotReady
	}
	return application.Get(ctx, userID, buildID)
}

func (application *Application) recordOptionSelection(ctx context.Context, record BuildRecord, request persistedBuildRequest, selected BuildResult) error {
	resultJSON, err := json.Marshal(selected)
	if err != nil {
		return err
	}
	requestJSON, err := json.Marshal(request)
	if err != nil {
		return err
	}
	updated, err := application.db.NewUpdate().Model((*BuildRecord)(nil)).
		Set("result_json = ?", string(resultJSON)).Set("request_json = ?", string(requestJSON)).Set("revision = revision + 1").
		Where("id = ? AND created_by_id = ? AND state = ? AND phase = ? AND revision = ?", record.ID, record.CreatedByID, BuildStateReady, BuildPhaseReady, record.Revision).Exec(ctx)
	if err != nil {
		return err
	}
	count, err := updated.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return ErrBuildNotReady
	}
	return nil
}

func (application *Application) loadOptionRequest(ctx context.Context, userID, buildID string, revision int) (BuildRecord, persistedBuildRequest, error) {
	var record BuildRecord
	if err := application.db.NewSelect().Model(&record).Where("id = ? AND created_by_id = ?", buildID, userID).Scan(ctx); err != nil {
		return BuildRecord{}, persistedBuildRequest{}, err
	}
	var request persistedBuildRequest
	if err := decodeStoredJSON(record.RequestJSON, &request); err != nil {
		return BuildRecord{}, persistedBuildRequest{}, err
	}
	if record.Revision != revision {
		return BuildRecord{}, persistedBuildRequest{}, ErrBuildNotReady
	}
	return record, request, nil
}

// An exact replay after a lost response is a read, never a stale overwrite.
func optionEditsMatch(option PostOption, edits []OptionEdit) bool {
	for _, edit := range edits {
		index := slices.IndexFunc(option.Destinations, func(plan DestinationPlan) bool { return plan.AccountID == edit.AccountID })
		if index < 0 {
			return false
		}
		if !slices.Equal(option.Destinations[index].Segments, edit.Segments) {
			return false
		}
	}
	return true
}
