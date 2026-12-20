import { describe, expect, it } from 'vitest';
import { groupAccountsInput, matchingGroup, type ChannelGroup } from './groups.ts';

function group(id: string, accounts: string[]): ChannelGroup {
	// SAFETY: the fixture sets every field these helpers read; the rest of the
	// generated account response does not affect them.
	return {
		id,
		workspace_id: 'w',
		name: id,
		is_default: false,
		created_at: '',
		updated_at: '',
		accounts: accounts.map((social_account_id, display_order) => ({
			social_account_id,
			display_order,
			platform: 'youtube',
			account_username: social_account_id,
			default_output_profile: `${social_account_id}-profile`,
			default_settings: { privacy: 'private' }
		}))
	} as ChannelGroup;
}

describe('groupAccountsInput', () => {
	it('keeps the defaults of channels that stay and adds new ones bare, in the chosen order', () => {
		expect(groupAccountsInput(group('g', ['a', 'b']), ['c', 'a'])).toEqual([
			{ social_account_id: 'c' },
			{
				social_account_id: 'a',
				default_output_profile: 'a-profile',
				default_settings: { privacy: 'private' },
				default_segment_settings: undefined
			}
		]);
	});

	it('starts a new group with bare channels', () => {
		expect(groupAccountsInput(undefined, ['a'])).toEqual([{ social_account_id: 'a' }]);
	});
});

describe('matchingGroup', () => {
	const groups = [group('video', ['a', 'b']), group('all', ['a', 'b', 'c'])];

	it('names the group whose channels are exactly the selection', () => {
		expect(matchingGroup(groups, ['b', 'a'])?.id).toBe('video');
		expect(matchingGroup(groups, ['a', 'b', 'c'])?.id).toBe('all');
	});

	it('names none once the selection differs', () => {
		expect(matchingGroup(groups, ['a'])).toBeUndefined();
		expect(matchingGroup(groups, [])).toBeUndefined();
	});
});
