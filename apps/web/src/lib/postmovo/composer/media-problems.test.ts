import { expect, it } from 'vitest';
import type { SocialAccount } from '#lib/api/client.ts';
import type { components } from '#lib/api/types.js';
import { mediaProblems } from './media-problems.ts';

type Issue = components['schemas']['ValidationIssue'];

// SAFETY: the list reads only these fields of an account.
const account = (id: string) => ({ id, platform: id }) as SocialAccount;
const issue = (code: string, message: string, more: Partial<Issue> = {}): Issue => ({
	code,
	message,
	fallback_message: message,
	severity: 'error',
	...more
});

it('writes each problem with the files once, the blocking ones first', () => {
	const shape = issue('media_aspect', 'Made for 9:16.', { severity: 'warning' });
	const issues = new Map([
		['instagram', [shape]],
		['tiktok', [shape, issue('media_duration', 'Too long.')]],
		[
			'youtube',
			[
				issue('media_required', 'Add a video.'),
				issue('setting_required', 'Choose an audience.'),
				issue('media_size', 'Too large.', { segment_id: 'another-post' })
			]
		]
	]);
	const problems = mediaProblems(
		[account('instagram'), account('tiktok'), account('youtube')],
		({ id }) => issues.get(id) ?? [],
		'post'
	);
	expect(
		problems.map(({ message, blocking, accounts }) => [
			message,
			blocking,
			accounts.map(({ id }) => id)
		])
	).toEqual([
		['Too long.', true, ['tiktok']],
		['Made for 9:16.', false, ['instagram', 'tiktok']]
	]);
});
