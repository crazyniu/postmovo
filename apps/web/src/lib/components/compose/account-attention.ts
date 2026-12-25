import type { components } from '#lib/api/types.js';

type ValidationIssue = components['schemas']['ValidationIssue'];

const informationalIssueCodes = new Set(['quota_warning']);

export function isActionableAccountIssue(issue: ValidationIssue): boolean {
	return issue.severity !== 'info' && !informationalIssueCodes.has(issue.code);
}

/** The lists of a network, such as playlists, that did not load. */
const missingChoices = new Set([
	'dynamic_options_unavailable',
	'required_dynamic_options_unavailable'
]);

/** For a channel that has to be connected again: that is said already, and is why its lists are missing. */
export function withoutMissingChoices(
	messages: string[],
	issues: readonly ValidationIssue[]
): string[] {
	const repeated = new Set(
		issues.filter((issue) => missingChoices.has(issue.code)).map((issue) => issue.message)
	);
	return messages.filter((message) => !repeated.has(message));
}
