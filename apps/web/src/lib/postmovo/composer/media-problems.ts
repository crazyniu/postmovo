import type { SocialAccount } from '#lib/api/client.ts';
import type { components } from '#lib/api/types.js';

type Issue = components['schemas']['ValidationIssue'];

export interface MediaProblem {
	message: string;
	/** The post cannot go out like this. */
	blocking: boolean;
	accounts: SocialAccount[];
}

/**
 * Problems with the files of one post, one entry for all channels that say the
 * same, the blocking ones first.
 */
export function mediaProblems(
	accounts: readonly SocialAccount[],
	capabilities: Readonly<Record<string, { issues?: Issue[] | null }>>,
	postKey: string
): MediaProblem[] {
	const problems = new Map<string, MediaProblem>();
	for (const account of accounts) {
		for (const issue of capabilities[account.id]?.issues ?? []) {
			// A missing file is asked for with the other required details.
			if (!issue.code.startsWith('media_') || issue.code === 'media_required') continue;
			if (issue.segment_id && issue.segment_id !== postKey) continue;
			const problem = problems.get(issue.message) ?? {
				message: issue.message,
				blocking: false,
				accounts: []
			};
			problem.blocking ||= issue.severity === 'error';
			if (!problem.accounts.includes(account)) problem.accounts.push(account);
			problems.set(issue.message, problem);
		}
	}
	return [...problems.values()].sort((a, b) => Number(b.blocking) - Number(a.blocking));
}
