import { expect, it } from 'vitest';
import { refusalsOf, rememberRefusals } from './refusals.ts';

it('tells the draft made from a refused post why each account refused it', () => {
	rememberRefusals('draft', {
		renditions: [
			{
				social_account_id: 'lemmy',
				error_message: 'Only moderators can post in this community.',
				error_action: 'edit'
			},
			{
				social_account_id: 'x',
				error_message: 'X is not answering.',
				delivery: { error_kind: 'transient' }
			},
			{ social_account_id: 'bluesky', delivery: { error_kind: 'validation' } }
		]
	});
	expect(refusalsOf('draft')).toEqual({ lemmy: 'Only moderators can post in this community.' });
	expect(refusalsOf('another draft')).toEqual({});
	expect(refusalsOf(undefined)).toEqual({});
});
