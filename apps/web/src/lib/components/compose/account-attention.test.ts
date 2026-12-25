import { describe, expect, it } from 'vitest';
import type { components } from '#lib/api/types.js';
import { withoutMissingChoices } from './account-attention.ts';

function warning(code: string, message: string): components['schemas']['ValidationIssue'] {
	return { severity: 'warning', code, message, fallback_message: message };
}

describe('a channel that has to be connected again', () => {
	it('says so once and keeps what else is wrong', () => {
		const reconnect = 'Reconnect this YouTube channel and allow the access it needs.';
		const lists = 'Reconnect this channel, then publish again.';

		expect(
			withoutMissingChoices(
				[reconnect, lists, 'Add a video.'],
				[warning('dynamic_options_unavailable', lists), warning('missing_media', 'Add a video.')]
			)
		).toEqual([reconnect, 'Add a video.']);
	});
});
