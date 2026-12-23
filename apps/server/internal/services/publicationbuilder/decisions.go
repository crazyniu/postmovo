package publicationbuilder

import (
	"context"
	"time"

	"github.com/openpost/backend/internal/ai"
	"github.com/openpost/backend/internal/services/contentreview"
)

func postQuestions() map[string]ai.Question {
	return map[string]ai.Question{
		"source_contradiction":       contentreview.Question("Does any rendered post or visual contradict a fact explicitly supplied in source_ledger? Omissions and different angles are allowed."),
		"invented_evidence":          contentreview.Question("Does any rendered post or visual present unsupported numbers, testimonials, quotes or real-world claims as evidence? Use source_ledger as evidence, never generated plans or voice examples. Do not assume unavailable attachment contents."),
		"locked_direction_violation": contentreview.Question("Does any rendered post or visual conflict with an explicit author choice in locked_direction or the author's idea? Ignore inferred preferences and unlocked choices."),
		"source_appropriation":       contentreview.Question(contentreview.SourceAppropriation),
	}
}

func (service *Service) checkPosts(ctx context.Context, stage string, state any) ([]string, error) {
	started := time.Now()
	result, err := service.decisions.Check(ctx, "publication_builder", stage, state, postQuestions())
	if result.Outcome != "" {
		recordGeneration(ctx, stage, "", result.Generation, generationMetrics{LatencyMS: time.Since(started).Milliseconds(), Outcome: result.Outcome, Defects: result.Defects})
	}
	return result.Defects, err
}
