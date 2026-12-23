package publicationbuilder

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/openpost/backend/internal/ai"
	"github.com/openpost/backend/internal/jobregistry"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/contentreview"
	"github.com/openpost/backend/internal/services/workspaceaccess"
	"github.com/stretchr/testify/require"
)

func TestFourPostBuildRepairsAChangedVisualAndRetainsDecisionUsage(t *testing.T) {
	t.Parallel()
	writerCalls := 0
	decisionCalls := 0
	service, err := New(generationFunc(func(_ context.Context, request ai.GenerateRequest) (ai.GenerateResult, error) {
		var value any
		switch request.ResponseSchema.Name {
		case "openpost_four_post_directions":
			require.Contains(t, request.UserPrompt, `"language":"Portuguese"`)
			options := make([]plannedOption, 4)
			for i := range options {
				media := MediaPlan{Treatment: "none", Role: "none", Brief: "Text is sufficient."}
				if i == 1 {
					media = MediaPlan{Treatment: "attach_image", Role: "proof", Brief: "Show the pull request with its deleted lines."}
				}
				options[i] = plannedOption{Label: []string{"The result", "The preference", "The confession", "The observation"}[i], Direction: DirectorPlan{CanonicalText: "I deleted 15,000 lines.", FactualKernel: []string{"The author deleted 15,000 lines."}, Thesis: "Less code delivered more features.", Outcome: "shares", Audience: "engineers", Angle: "less code", Route: "artifact_led", Media: media, Destinations: []DestinationDecision{{AccountID: "x-1", Include: true, Reason: "Fits the selected audience."}}}}
			}
			value = optionDirections{Options: options}
		case "openpost_four_complete_posts":
			writerCalls++
			options := make([]PostOption, 4)
			for i, body := range []string{"I deleted 15,000 lines. The product has more features now.", "", "Apparently my best feature this week was the delete key.", "15,000 fewer lines. Somehow, more product."} {
				media := MediaPlan{Treatment: "none", Role: "none", Brief: "Text is sufficient."}
				if i == 1 {
					media = MediaPlan{Treatment: "attach_image", Role: "proof", Brief: "Show the pull request with its deleted lines."}
					if writerCalls == 1 {
						media.Treatment = "attach_video"
					}
				}
				options[i] = PostOption{Destinations: []DestinationPlan{{AccountID: "x-1", Objective: "shares", Archetype: "artifact_joke", OutputProfile: "x.short_text", Preview: "More features, less code.", Segments: []SegmentPlan{{Body: body}}, Media: media}}}
			}
			value = optionOutput{Options: options}
		case "openpost_four_post_review":
			return ai.GenerateResult{Text: `{"approved":true,"issue":""}`}, nil
		default:
			t.Fatalf("unexpected generation schema: %s", request.ResponseSchema.Name)
		}
		data, err := json.Marshal(value)
		require.NoError(t, err)
		return ai.GenerateResult{Text: string(data), Model: "writer", RequestID: "write", Usage: ai.Usage{InputTokens: 10, OutputTokens: 20, TotalTokens: 30}}, nil
	}), Config{Model: "writer", Decisions: contentreview.Checker{Model: "configured-decision-model", Evaluator: evaluationFunc(func(_ context.Context, request ai.EvaluationRequest) (ai.EvaluationResult, error) {
		decisionCalls++
		require.Equal(t, "configured-decision-model", request.Model)
		require.Contains(t, string(request.State), "more features")
		return ai.EvaluationResult{RequestID: "decision-1", Usage: ai.DecisionUsage{TotalTokens: new(int64(4))}}, nil
	})}})
	require.NoError(t, err)
	ctx, trace := withGenerationTrace(t.Context())
	result, err := service.Build(ctx, BuildInput{OptionCount: 4, Idea: "I deleted 15,000 lines and the product has more features now.", DestinationPolicy: DestinationPolicyRequireAll, Destinations: []Destination{{AccountID: "x-1", Platform: "x", Voice: VoiceSnapshot{Definition: VoiceDefinition{Language: "Portuguese"}}, AllowedOutputProfiles: []OutputProfile{{Key: "x.short_text", TextLimit: 280, MaxSegments: 1, MediaMaxCount: 4, AllowedMIMEs: []string{"image/*"}}}}}})
	require.NoError(t, err)
	require.Len(t, result.Options, 4)
	require.Empty(t, result.Options[1].Destinations[0].Segments[0].Body, "a visual can carry the complete post")
	require.Equal(t, "attach_image", result.Options[1].Destinations[0].Media.Treatment)
	require.Equal(t, 2, writerCalls, "repair only the invalid generation stage")
	require.Equal(t, 1, decisionCalls, "do not pay for decision review of invalid output")
	_, _, usage := trace.encoded()
	require.Contains(t, usage, "decision-1")
	require.Contains(t, usage, `"total_tokens":94`)
}

func TestSourceBackedOptionEditsSurviveReloadAndCommit(t *testing.T) {
	t.Parallel()
	db := newBuilderApplicationTestDB(t)
	_, err := db.NewInsert().Model(&models.MediaAttachment{ID: "proof", WorkspaceID: "workspace-1", MimeType: "image/png", ProcessingStatus: "ready"}).Exec(t.Context())
	require.NoError(t, err)
	input := testBuildRequest(time.Now(), "source-option-test")
	input.Input.OptionCount = 4
	input.Input.Destinations[0].AllowedOutputProfiles[0].MediaMaxCount = 4
	input.Input.Destinations[0].AllowedOutputProfiles[0].AllowedMIMEs = []string{"image/*"}
	input.Assets = []BuildAsset{{MediaID: "proof", Role: "evidence", MayPublish: true}}
	app, err := NewApplication(db, packageBuilderFunc(func(_ context.Context, resolved BuildInput) (BuildResult, error) {
		require.Equal(t, "image/png", resolved.Sources[0].MIMEType)
		option := PostOption{ID: "option-1", Destinations: []DestinationPlan{{AccountID: "account-1", Platform: "x", Objective: "shares", Archetype: "artifact_joke", OutputProfile: "x.short_text", Preview: "The screenshot speaks for itself.", Segments: []SegmentPlan{{Body: "what the heck"}}, Media: MediaPlan{Treatment: "use_source", Role: "punchline", Brief: "Use the supplied screenshot.", SourceRef: "media:proof"}, Claims: []Claim{{Text: "The supplied screenshot", Status: "supported", SourceRefs: []string{"media:proof"}}}}}}
		return BuildResult{Options: []PostOption{option}}, nil
	}), ApplicationConfig{AuthorizeStored: func(context.Context, workspaceaccess.StoredAuthority) error { return nil }, AssetLoader: assetLoaderFunc(func(context.Context, string, []BuildAsset) (LoadedAssets, error) {
		return LoadedAssets{Sources: []SourceMaterial{{ID: "media:proof", Kind: "image", MIMEType: "image/png", Label: "proof.png", Publishable: true}}}, nil
	})})
	require.NoError(t, err)
	build, _, err := app.Enqueue(t.Context(), input)
	require.NoError(t, err)
	require.NoError(t, app.HandleJob(t.Context(), jobregistry.TypePublicationBuild, `{"build_id":"`+build.ID+`"}`))
	build, err = app.Get(t.Context(), "user-1", build.ID)
	require.NoError(t, err)
	edits := []OptionEdit{{AccountID: "account-1", Segments: []SegmentPlan{{Body: "someone really shipped this"}}}}
	saved, err := app.SaveOption(t.Context(), "user-1", build.ID, "option-1", build.Revision, edits)
	require.NoError(t, err)
	reloaded, err := app.Get(t.Context(), "user-1", build.ID)
	require.NoError(t, err)
	require.Equal(t, "someone really shipped this", reloaded.Result.Options[0].Destinations[0].Segments[0].Body)
	replayed, err := app.SaveOption(t.Context(), "user-1", build.ID, "option-1", build.Revision, edits)
	require.NoError(t, err, "a lost response must be safely recoverable")
	require.Equal(t, saved.Revision, replayed.Revision)
	_, err = app.SaveOption(t.Context(), "user-1", build.ID, "option-1", build.Revision, []OptionEdit{{AccountID: "account-1", Segments: []SegmentPlan{{Body: "obsolete client text"}}}})
	require.ErrorIs(t, err, ErrBuildNotReady, "stale different edits must not overwrite newer edits")
	publications := &publicationApplicationStub{}
	_, err = app.CommitOption(t.Context(), "user-1", build.ID, "option-1", build.Revision, []OptionEdit{{AccountID: "account-1", Segments: []SegmentPlan{{Body: "obsolete client text"}}}}, publications)
	require.ErrorIs(t, err, ErrBuildNotReady, "stale selection must not overwrite saved edits")
	require.Zero(t, publications.createCalls)
	chosen, err := app.CommitOption(t.Context(), "user-1", build.ID, "option-1", saved.Revision, edits, publications)
	require.NoError(t, err)
	require.Greater(t, chosen.Revision, saved.Revision)
	require.Equal(t, "proof", publications.command.Renditions[0].Segments[0].Media[0].MediaID)
	require.Equal(t, "someone really shipped this", *publications.command.Renditions[0].Segments[0].BodyOverride)
	_, err = app.CommitOption(t.Context(), "user-1", build.ID, "option-1", build.Revision, nil, publications)
	require.NoError(t, err, "a retry of the selected option remains idempotent")
	require.Equal(t, 1, publications.createCalls)
}

func TestFourPostCreativeFeedbackGetsOneRewriteWithConsistencyRechecked(t *testing.T) {
	t.Parallel()
	for _, scenario := range []string{"creative repair", "fact repair", "overlong repair", "decision unavailable"} {
		t.Run(scenario, func(t *testing.T) { testOptionRepair(t, scenario) })
	}
}

func testOptionRepair(t *testing.T, scenario string) {
	writerCalls, reviewCalls, decisionCalls := 0, 0, 0
	service, err := New(generationFunc(func(_ context.Context, request ai.GenerateRequest) (ai.GenerateResult, error) {
		var value any
		switch request.ResponseSchema.Name {
		case "openpost_four_post_directions":
			plans := make([]plannedOption, 4)
			for i := range plans {
				plans[i] = plannedOption{Label: []string{"Result", "Confession", "Observation", "Comparison"}[i], Direction: DirectorPlan{CanonicalText: "Less code, more product.", FactualKernel: []string{"The author deleted 15,000 lines."}, Thesis: "Less code delivered more features.", Outcome: "shares", Audience: "engineers", Angle: "less code", Route: "thesis_led", Media: MediaPlan{Treatment: "none", Role: "none", Brief: "Text is sufficient."}, Destinations: []DestinationDecision{{AccountID: "x-1", Include: true, Reason: "Fits."}}}}
			}
			value = optionDirections{Options: plans}
		case "openpost_four_complete_posts":
			writerCalls++
			if writerCalls == 2 {
				if scenario == "creative repair" {
					require.Contains(t, request.UserPrompt, "Give the confession a different payoff")
				} else {
					require.Contains(t, request.UserPrompt, "invented_evidence")
					require.NotContains(t, request.UserPrompt, "source_appropriation")
				}
			}
			posts := make([]PostOption, 4)
			for i, text := range []string{"Deleted 15,000 lines. More features now.", "The delete key did my product work.", "My refactor added features by removing code.", "Less code to maintain. More product to use."} {
				if writerCalls == 1 && i == 1 && (scenario == "fact repair" || scenario == "overlong repair") {
					text = "We saved 200 hours."
				}
				if writerCalls == 2 && i == 1 {
					text = "My most productive day involved mostly deleting things."
					if scenario == "overlong repair" {
						text = strings.Repeat("x", 281)
					}
				}
				posts[i] = PostOption{Destinations: []DestinationPlan{{AccountID: "x-1", Objective: "shares", Archetype: "technical_opinion", OutputProfile: "x.post", Preview: text, Segments: []SegmentPlan{{Body: text}}, Media: MediaPlan{Treatment: "none", Role: "none", Brief: "Text is sufficient."}}}}
			}
			value = optionOutput{Options: posts}
		case "openpost_four_post_review":
			reviewCalls++
			require.Contains(t, request.UserPrompt, `"platform_policies"`)
			if scenario != "creative repair" {
				return ai.GenerateResult{Text: `{"approved":true,"issue":""}`}, nil
			}
			return ai.GenerateResult{Text: `{"approved":false,"issue":"Give the confession a different payoff."}`}, nil
		default:
			t.Fatalf("unexpected schema %s", request.ResponseSchema.Name)
		}
		data, err := json.Marshal(value)
		require.NoError(t, err)
		return ai.GenerateResult{Text: string(data)}, nil
	}), Config{Model: "writer", Decisions: contentreview.Checker{Model: "decision", Evaluator: evaluationFunc(func(_ context.Context, request ai.EvaluationRequest) (ai.EvaluationResult, error) {
		decisionCalls++
		require.Len(t, request.Questions, 4)
		require.Contains(t, string(request.State), `"angle":"the cleanup"`)
		if scenario == "decision unavailable" {
			return ai.EvaluationResult{}, ai.ErrDecisionUnavailable
		}
		answers := map[string]ai.Answer{}
		for key := range request.Questions {
			probability := 0.01
			if key == "invented_evidence" && (strings.Contains(string(request.State), "200 hours") || (scenario == "creative repair" && decisionCalls == 2)) {
				probability = 0.95
			}
			answers[key] = ai.Answer{Kind: ai.QuestionNoul, Probability: &probability}
		}
		return ai.EvaluationResult{Answers: answers}, nil
	})}})
	require.NoError(t, err)
	result, err := service.Build(t.Context(), BuildInput{OptionCount: 4, Direction: DirectionInput{Angle: " the cleanup "}, Idea: "I deleted 15,000 lines. More features now.", DestinationPolicy: DestinationPolicyRequireAll, Destinations: []Destination{{AccountID: "x-1", Platform: "x", AllowedOutputProfiles: []OutputProfile{{Key: "x.post", TextLimit: 280, MaxSegments: 1}}}}})
	switch scenario {
	case "creative repair":
		require.ErrorContains(t, err, "invented_evidence")
	case "overlong repair":
		require.ErrorContains(t, err, "exceeds x text limit of 280")
		require.Equal(t, 2, writerCalls)
		require.Equal(t, 1, decisionCalls)
		require.Zero(t, reviewCalls)
		return
	default:
		require.NoError(t, err)
		require.Len(t, result.Options, 4)
		require.Equal(t, "the cleanup", result.Options[1].Direction.Angle)
		if scenario == "decision unavailable" {
			require.Equal(t, 1, writerCalls)
			require.Equal(t, 1, reviewCalls)
			require.Equal(t, 1, decisionCalls)
			return
		}
		require.NotContains(t, result.Options[1].CanonicalText, "200 hours")
	}
	require.Equal(t, 2, writerCalls)
	require.Equal(t, 1, reviewCalls, "a subjective critic must not loop after its rewrite")
	require.Equal(t, 2, decisionCalls, "the replacement must be consistency checked without opening another rewrite")
}

// A build saved while the builder still drew memes keeps working: its draft
// asks for the image instead.
func TestSavedMemeOptionBecomesADraftThatAsksForAnImage(t *testing.T) {
	t.Parallel()
	db := newBuilderApplicationTestDB(t)
	request := testBuildRequest(time.Now(), "saved-meme")
	request.Input.OptionCount = 4
	request.Input.Destinations[0].AllowedOutputProfiles[0].MediaMaxCount = 4
	request.Input.Destinations[0].AllowedOutputProfiles[0].AllowedMIMEs = []string{"image/*"}
	app, err := NewApplication(db, packageBuilderFunc(func(context.Context, BuildInput) (BuildResult, error) {
		return BuildResult{Options: []PostOption{{ID: "option-1", Destinations: []DestinationPlan{{AccountID: "account-1", Platform: "x", Objective: "shares", Archetype: "artifact_joke", OutputProfile: "x.short_text", Preview: "Less code.", Segments: []SegmentPlan{{Body: "Less code."}}, Media: MediaPlan{Treatment: "attach_image", Role: "punchline", Brief: "A preference."}}}}}}, nil
	}), ApplicationConfig{AuthorizeStored: func(context.Context, workspaceaccess.StoredAuthority) error { return nil }})
	require.NoError(t, err)
	build, _, err := app.Enqueue(t.Context(), request)
	require.NoError(t, err)
	require.NoError(t, app.HandleJob(t.Context(), jobregistry.TypePublicationBuild, `{"build_id":"`+build.ID+`"}`))
	_, err = db.NewUpdate().Model((*BuildRecord)(nil)).
		Set(`result_json = jsonb_set(result_json, '{options,0,destinations,0,media}', ?::jsonb)`, `{"treatment":"meme","role":"punchline","brief":"A preference.","template_id":"drake","alt_text":"Drake","document":{"schema_version":1,"template_id":"meme"}}`).
		Where("id = ?", build.ID).Exec(t.Context())
	require.NoError(t, err)
	build, err = app.Get(t.Context(), "user-1", build.ID)
	require.NoError(t, err)

	publications := &publicationApplicationStub{}
	edits := []OptionEdit{{AccountID: "account-1", Segments: []SegmentPlan{{Body: "Much less code."}}}}
	_, err = app.CommitOption(t.Context(), "user-1", build.ID, "option-1", build.Revision, edits, publications)
	require.NoError(t, err)
	segment := publications.command.Renditions[0].Segments[0]
	require.Empty(t, segment.Media)
	require.Equal(t, map[string]any{"kind": "image", "brief": "A preference."}, segment.Settings["attachment_requirement"])
}
