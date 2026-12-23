package publicationbuilder

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/openpost/backend/internal/ai"
)

const optionPlanningPrompt = `ROLE: creative director
Turn the author's idea into exactly four genuinely different, complete post concepts. Preserve the same facts and stance, and honor locked direction and account voice before creative preferences. Privately identify the intended reader, what the supplied source can genuinely help that reader understand or do differently, and which source-supported method, decision, trade-off, result, or implication can deliver that benefit. Consider a concrete keep reason (useful again for a real task), share reason (useful to a specific person in a recognizable situation), or discuss reason (a genuine decision boundary peers can clarify), but require none of them and never turn them into a forced public CTA. Do not expose this private reasoning or invent usefulness the source does not contain.
Build each concept around an honest opening that the post actually pays off. Differences must come from a meaningfully different observation, useful takeaway, delivery, joke mechanism, opening, or medium, not synonym rewrites. Serious releases and technical updates should normally lead with their most useful supported detail, decision, prerequisite, or consequence. Humor is welcome when the source and voice earn it, but it is one possible delivery rather than the default definition of creativity. Do not force a tutorial, demo, CTA, or any other format quota. Four good text posts are better than a weak visual. Every concept must be strong enough to use. Privately explore more possibilities and keep four with different payoffs. A new label, changelog styling, or line breaks around the same point does not make a new concept. If the author's own wording is already good, preserve it as one alternative and find three additional supported observations, decisions, trade-offs, demonstrations, or turns. The visual must add a second layer rather than repeat the caption. The factual kernel constrains truth, not wording: each option need not repeat every supplied fact. You may write clearly fictional dialogue, personifications, and absurd metaphors without inventing real events. For a source that genuinely supports a paradoxical result, a confession, disagreement between fictional characters, unexpected visual comparison, or concrete demonstration can work. These are possibilities, not a quota. Mere reframing of the same line as a weekly award, equation, or announcement is still one idea.
For integration announcements, use only supplied setup steps, settings, prerequisites, limitations, and results. A sparse announcement can remain a concise announcement; never fill it out with plausible tutorial details, commands, configuration, compatibility, metrics, or outcomes that were not supplied. Do not promise virality, use bait, or invent ranking and distribution hacks. Facts and explicit author instructions outrank platform guidance and creative preferences.
Route the medium before writing and gate it against each account's allowed output profiles and this response schema. Text must carry a complete thought rather than depend on missing media. Use only the existing supported media treatments below. For video, put the actual first shot, progression, proof or payoff, and required assets in the media brief; a caption is not a video. For a useful reference image, specify a readable layout and what the reader can reuse. Add a title or thumbnail concept only when the selected surface supports it, and keep it honest to the delivered content. If required media is missing, explicitly request the supported image or video upload instead of implying that it exists.
Real proof and demos must use a supplied publishable source or explicitly request an image/video upload.
Use only none, use_source, attach_image, attach_video. Give a precise visual brief. Each destination decision also chooses its own media plan. Keep the concept coherent, adapting media only when native capabilities require it. A video-only destination may need a real upload while the text-led version uses no media. Avoid output profiles requiring multiple attachments. Avoid decorative illustration. Keep all selected supported destinations under require_all. Generate only unlocked direction fields.`

const optionWritingPrompt = `ROLE: writer
Write the four complete alternatives in planned_options. Write in each account's voice and preferred language. Preserve the author's stance, explicit locks, and specific supplied facts. Deliver the planned reader benefit with source-supported specificity: retain the useful method, decision, trade-off, prerequisite, consequence, or evidence instead of replacing it with generic launch language. Make the visible opening truthful to the body and repay it without bait, inflated certainty, or a promised payoff the source cannot support. Facts and explicit author instructions outrank platform guidance and stylistic preferences.
For integration announcements, include only supplied steps, settings, prerequisites, limitations, and results. If the source is sparse, write a concise honest announcement rather than inventing a tutorial, commands, configuration, compatibility, metrics, or outcomes. Do not promise virality or add ranking hacks. There is no mandatory tutorial, CTA, hashtag, or humor quota.
Use ordinary words and concise delivery. When humor is earned, use understatement where natural, and stop after the punchline. No generic marketing conclusion, unsolicited hashtag list, or engagement bait. Do not explain a visual joke. Never use the same distinctive payoff in several alternatives. When the image says the whole thing, prefer an empty caption or a short reaction. Do not paste the author's original line above every visual. A media-led post may have an empty caption if its selected output profile accepts images.
Never fabricate real proof, quotations, metrics or actual correspondence.
Only uploaded source media may have a source_ref. attach_image or attach_video is a required user upload, not a generated asset. Text must be a complete thought. A video brief must contain the actual first shot, progression, proof or payoff, and required assets; the caption cannot stand in for the video. A useful reference image must have a readable layout. Mention a title or thumbnail only for a surface that supports it, and never promise content it does not deliver. All supported destinations planned as included must have a rendition; list exclusions explicitly. Reuse wording across platforms when it fits. Adapt only for concrete voice, audience, native length or format reasons; different platform wording is not mandatory. Every option must be publication-ready except explicit upload requirements. The plan is a starting point: if several plans repeat the same payoff, find genuinely different observations while retaining their selected media. Do not force all source details into every post. Return no strategy essay.`

type plannedOption struct {
	ID        string       `json:"id"`
	Label     string       `json:"label"`
	Direction DirectorPlan `json:"direction"`
}

type optionDirections struct {
	Options []plannedOption `json:"options"`
}
type optionOutput struct {
	Options []PostOption `json:"options"`
}

func (service *Service) buildOptions(ctx context.Context, input BuildInput, report func(string) error) (BuildResult, error) {
	// Four alternatives share a source/voice snapshot and one bounded generation
	// pipeline, rather than starting four unrelated durable builds.
	ctx, cancel := context.WithTimeout(ctx, service.timeout)
	defer cancel()
	supported, skipped := partitionDestinations(input.Destinations)
	if len(supported) == 0 {
		return BuildResult{}, errors.New("none of the selected destinations can be adapted")
	}
	input.Destinations = supported
	if err := reportBuildProgress(report, BuildPhaseDirecting); err != nil {
		return BuildResult{}, err
	}
	contextData := map[string]any{"source_ledger": generationSources(input), "candidate_destinations": supported, "platform_policies": policiesFor(supported), "locked_direction": input.Direction, "destination_policy": input.DestinationPolicy}
	prompt, err := encodeGenerationInput("creative_input", contextData)
	if err != nil {
		return BuildResult{}, err
	}
	directions, err := generateValidated(ctx, service, "options_director", "", ai.GenerateRequest{
		SystemPrompt: optionPlanningPrompt, UserPrompt: prompt, ResponseSchema: optionsDirectionSchema(input),
		Parts: input.Parts, Images: input.Images, Files: input.Files, Audio: input.Audio, Videos: input.Videos,
		MaxOutputTokens: 8_000, ReasoningEffort: ai.ReasoningEffortMedium,
	}, func(output *optionDirections) error {
		return validateOptionDirections(output, input)
	})
	if err != nil {
		return BuildResult{}, err
	}
	contextData["planned_options"] = directions.Options
	prompt, err = encodeGenerationInput("post_options_input", contextData)
	if err != nil {
		return BuildResult{}, err
	}
	if err := reportBuildProgress(report, BuildPhaseDrafting); err != nil {
		return BuildResult{}, err
	}
	creativeReviewed := false
	output, err := generateValidated(ctx, service, "options_writer", "", ai.GenerateRequest{
		SystemPrompt: optionWritingPrompt, UserPrompt: prompt, ResponseSchema: optionsOutputSchema(input),
		Parts: input.Parts, Images: input.Images, Files: input.Files, Audio: input.Audio, Videos: input.Videos, MaxOutputTokens: 32_000, ReasoningEffort: ai.ReasoningEffortMedium,
	}, func(output *optionOutput) error {
		if err := validatePostOptions(output.Options, directions.Options, input); err != nil {
			return err
		}
		if err := reportBuildProgress(report, BuildPhaseReviewing); err != nil {
			return err
		}
		if err := service.reviewPostOptions(ctx, input, output.Options); err != nil {
			return err
		}
		if creativeReviewed {
			return nil
		}
		// One creative critique guides a bounded rewrite. The replacement still
		// passes structural and factual checks; subjective critique does not loop.
		creativeReviewed = true
		return service.reviewOptionSet(ctx, input, output.Options)
	})
	if err != nil {
		return BuildResult{}, err
	}
	for i := range output.Options {
		output.Options[i].Skipped = append(output.Options[i].Skipped, skipped...)
	}
	return BuildResult{Options: output.Options, Sources: resolvedSourceIndex(input)}, nil
}

func policiesFor(destinations []Destination) []platformPolicy {
	policies := make([]platformPolicy, 0, len(destinations))
	for _, destination := range destinations {
		policy, _ := policyFor(destination.Platform)
		policies = append(policies, policy)
	}
	return policies
}

func restoreLockedDirection(plan *DirectorPlan, input DirectionInput) {
	if value := strings.TrimSpace(input.Outcome); value != "" {
		plan.Outcome = value
	}
	if value := strings.TrimSpace(input.Audience); value != "" {
		plan.Audience = value
	}
	if value := strings.TrimSpace(input.Angle); value != "" {
		plan.Angle = value
	}
}

func validateOptionTreatment(plan MediaPlan) error {
	if !slices.Contains(optionMediaTreatments, plan.Treatment) {
		return errors.New("choose no visual, a supplied source, or an explicit image/video upload")
	}
	return nil
}

func validatePostOptions(options []PostOption, planned []plannedOption, input BuildInput) error {
	if len(options) != 4 {
		return errors.New("exactly four complete post options are required")
	}
	seen := map[string]bool{}
	for i := range options {
		option := &options[i]
		option.ID = planned[i].ID
		option.Label = planned[i].Label
		option.Direction = planned[i].Direction
		option.CanonicalText = option.Direction.CanonicalText
		if len(option.Destinations) == 0 {
			return errors.New("each option needs a destination")
		}
		accounts := map[string]bool{}
		for j := range option.Destinations {
			plan := &option.Destinations[j]
			index := slices.IndexFunc(input.Destinations, func(destination Destination) bool { return destination.AccountID == plan.AccountID })
			if index < 0 || accounts[plan.AccountID] {
				return errors.New("unknown or repeated destination in option")
			}
			accounts[plan.AccountID] = true
			if err := validatePostOptionDestination(plan, option.Direction, input.Destinations[index], sourceReferenceCatalogFor(input)); err != nil {
				return err
			}
		}
		option.CanonicalText = option.Destinations[0].Segments[0].Body
		if input.DestinationPolicy == DestinationPolicyRequireAll && len(accounts) != len(input.Destinations) {
			return errors.New("every selected account requires a complete rendition")
		}
		authored := make([]any, 0, len(option.Destinations))
		for _, plan := range option.Destinations {
			authored = append(authored, struct {
				Segments []SegmentPlan
				Media    MediaPlan
			}{plan.Segments, MediaPlan{Treatment: plan.Media.Treatment, SourceRef: plan.Media.SourceRef}})
		}
		key, _ := json.Marshal(authored)
		if seen[string(key)] {
			return errors.New("options must be distinct rather than identical drafts")
		}
		seen[string(key)] = true
	}
	return nil
}

func (service *Service) reviewPostOptions(ctx context.Context, input BuildInput, options []PostOption) error {
	state := map[string]any{"source_ledger": generationSources(input), "locked_direction": input.Direction, "candidate_destinations": input.Destinations, "options": options}
	defects, err := service.checkPosts(ctx, "options_decision", state)
	if err != nil {
		return err
	}
	if len(defects) > 0 {
		return fmt.Errorf("decision review found %s. Correct the affected post text or visual against the source ledger and author choices", strings.Join(defects, ", "))
	}
	return nil
}

func (service *Service) reviewOptionSet(ctx context.Context, input BuildInput, options []PostOption) error {
	state, err := json.Marshal(map[string]any{"source_ledger": generationSources(input), "locked_direction": input.Direction, "candidate_destinations": input.Destinations, "platform_policies": policiesFor(input.Destinations), "options": options})
	if err != nil {
		return err
	}
	type critique struct {
		Approved bool   `json:"approved"`
		Issue    string `json:"issue"`
	}
	result, err := generateValidated(ctx, service, "options_review", "", ai.GenerateRequest{
		SystemPrompt: `Review these four complete post alternatives together. Preserve source facts, locked direction, explicit author choices, voice, language, and destination limits; facts and author instructions outrank preferences and platform guidance. Use platform_policies only as bounded presentation context, never as permission to invent provider behavior or distribution outcomes.
Check whether each option delivers an identifiable reader benefit or earned humor from the supplied source, retains useful supported specificity, and opens honestly into a payoff the post actually delivers without bait or inflated certainty. Privately assess whether someone could keep it for a real task, share it with a specific person who needs it, or discuss a genuine decision boundary; these are possible motives, not required public CTAs or predicted engagement. For an integration announcement, reject invented setup steps, settings, prerequisites, compatibility, commands, metrics, or tutorial detail; a sparse source may stay concise.
Check the medium against the selected output profile and allowed schema treatments. Text must be a complete thought. Video requires an actual first shot, progression, proof or payoff, and required assets in the existing brief; a caption is not a video. A reference image must specify a useful readable layout. Titles or thumbnails belong only to supported surfaces and must honestly match the content. Missing required media must be an explicit supported upload request, never an implied existing asset.
Check whether caption and image work together and whether the four alternatives offer meaningfully different observations, useful takeaways, deliveries, or joke mechanisms. Reject merely rearranged wording with the same delivery and payoff. Shared premises, facts, and wording that already fit are expected; do not demand platform-specific rewrites. A different visual joke mechanism can make a distinct treatment of the same premise. Do not demand four unrelated jokes, a tutorial, CTA, or humor quota. A strong text-only set is fine. Fictional names, dialogue, receipts, personifications and absurd details are permitted creative material, not invented factual evidence. Do not demand external evidence for author assertions. Do not predict virality, promise reach, or prescribe ranking hacks. Return approved and, only when rejected, a concise actionable issue identifying what the writer should change.`,
		UserPrompt: string(state), MaxOutputTokens: 1200, ReasoningEffort: ai.ReasoningEffortLow,
		ResponseSchema: &ai.JSONSchema{Name: "openpost_four_post_review", Schema: map[string]any{"type": "object", "additionalProperties": false, "required": []string{"approved", "issue"}, "properties": map[string]any{"approved": map[string]any{"type": "boolean"}, "issue": map[string]any{"type": "string", "maxLength": 1600}}}},
	}, func(result *critique) error {
		if !result.Approved && strings.TrimSpace(result.Issue) == "" {
			return errors.New("rejected review requires actionable feedback")
		}
		return nil
	})
	if err != nil {
		return err
	}
	if !result.Approved {
		return fmt.Errorf("creative review: %s", result.Issue)
	}
	return nil
}

func validateOptionDirections(output *optionDirections, input BuildInput) error {
	if len(output.Options) != 4 {
		return errors.New("exactly four creative options are required")
	}
	for i := range output.Options {
		option := &output.Options[i]
		option.ID = fmt.Sprintf("option-%d", i+1)
		if strings.TrimSpace(option.Label) == "" {
			return errors.New("option label is required")
		}
		restoreLockedDirection(&option.Direction, input.Direction)
		if err := validateDirector(option.Direction, input.Destinations, sourceReferenceCatalogFor(input), input.DestinationPolicy); err != nil {
			return err
		}
		if err := validateOptionTreatment(option.Direction.Media); err != nil {
			return err
		}
		for _, destination := range option.Direction.Destinations {
			if destination.Media != nil {
				if err := validateOptionTreatment(*destination.Media); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func validatePostOptionDestination(plan *DestinationPlan, direction DirectorPlan, destination Destination, sources sourceReferenceCatalog) error {
	plan.Platform = destination.Platform
	policy, _ := policyFor(plan.Platform)
	if err := validateDestinationPlan(*plan, destination, policy, sources); err != nil {
		return err
	}
	plannedMedia := direction.Media
	for _, decision := range direction.Destinations {
		if decision.AccountID == plan.AccountID && decision.Media != nil {
			plannedMedia = *decision.Media
		}
	}
	if plan.Media.Treatment != plannedMedia.Treatment {
		return errors.New("keep the planned visual treatment")
	}
	profile, _ := allowedOutputProfile(destination, plan.OutputProfile)
	if profile.MediaMinCount > 1 {
		return errors.New("choose a single-attachment output profile")
	}
	if profile.MediaMinCount > 0 && plan.Media.Treatment == "none" {
		return errors.New("this destination requires a visual or explicit attachment slot")
	}
	return nil
}
