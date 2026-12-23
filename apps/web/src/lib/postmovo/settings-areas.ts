import type { components } from '#lib/api/types.js';
import { queryClient } from '#lib/query/client.ts';
import { featureVisibilityQueryOptions } from './shell.ts';

// The features this instance cannot serve, for code outside components.
export function cachedHiddenAreas(): readonly string[] {
	const features = queryClient.getQueryData<components['schemas']['FeatureVisibilityResponse']>(
		featureVisibilityQueryOptions().queryKey
	);
	return features?.hidden ?? [];
}

// Shown once the answer has loaded, so a section this instance cannot serve never flashes in.
export function settingsSectionShown(area: string, hiddenAreas: readonly string[] | undefined) {
	return hiddenAreas !== undefined && !hiddenAreas.includes(area);
}
