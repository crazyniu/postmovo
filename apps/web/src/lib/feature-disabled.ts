import { m } from '#lib/paraglide/messages.js';
import type { components } from '#lib/api/types.js';

type FeatureKey = 'engagement' | 'analytics';
type FeatureState = components['schemas']['FeatureStateResponse'];

export function allFeatureEffectiveDisabled(
	features: FeatureState[],
	feature: FeatureKey
): boolean {
	const subset = features.filter((f) => f.feature === feature);
	if (subset.length === 0) return false;
	return subset.every((f) => !f.effective_enabled);
}

export function collectiveDisabledReason(
	features: FeatureState[],
	feature: FeatureKey,
	{ includeGeneric = true }: { includeGeneric?: boolean } = {}
): string | null {
	const subset = features.filter((f) => f.feature === feature && !f.effective_enabled);
	if (subset.length === 0) return null;
	const hasMissing = subset.find((f) => f.availability === 'missing_scope');
	if (hasMissing) {
		const scopes = (hasMissing.missing_scopes ?? hasMissing.required_scopes ?? []).join(', ');
		return m.feature_disabled_reason_missing_scope({ scopes });
	}
	const hasPlan = subset.find((f) => f.availability === 'plan_restricted');
	if (hasPlan) return m.feature_disabled_reason_plan_restricted();
	// Off and not-yet-decided add nothing to an empty state that already says
	// the feature is off; callers that need them pass `includeGeneric`.
	if (!includeGeneric) return null;
	const hasUndecided = subset.find((f) => !f.stored_exists);
	if (hasUndecided) return m.feature_disabled_reason_undecided();
	return m.feature_disabled_reason_off();
}
