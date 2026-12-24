import { describe, expect, it } from 'vitest';
import type { SocialAccount } from '#lib/api/client.ts';
import type { ChannelGroup } from '../channel-groups/groups.ts';
import {
	accountGroups,
	connectionStatus,
	everyConnection,
	filterConnections
} from './connections.ts';

const account = (id: string, fields: Partial<SocialAccount>): SocialAccount => ({
	id,
	platform: 'instagram',
	is_active: true,
	account_id: `remote-${id}`,
	account_username: id,
	slug: id,
	account_avatar_url: '',
	grant_destination_count: 1,
	instance_url: '',
	shared_grant: false,
	thread_replies_supported: false,
	...fields
});
const studio = account('studio', {
	display_name: 'North Studio',
	account_username: 'north.photos'
});
const videos = account('videos', { platform: 'youtube', display_name: 'North Videos' });
const signedOut = account('signed-out', { platform: 'wordpress', needs_reconnect: true });
const all = [studio, videos, signedOut];

function group(id: string, members: string[]): ChannelGroup {
	return {
		id,
		workspace_id: 'workspace',
		name: id,
		is_default: false,
		created_at: '',
		updated_at: '',
		accounts: members.map((social_account_id, display_order) => ({
			social_account_id,
			display_order,
			platform: 'instagram',
			account_username: social_account_id
		}))
	};
}
const groups = [group('launch', ['videos', 'studio']), group('blog', ['signed-out'])];
const left = (filter: Partial<typeof everyConnection>, paused = new Set<string>()) =>
	filterConnections(all, groups, paused, { ...everyConnection, ...filter }).map(({ id }) => id);

describe('the connections a search and the filters leave', () => {
	it('finds an account by its name, its handle and its network', () => {
		expect(left({ search: 'studio' })).toEqual(['studio']);
		expect(left({ search: 'north.PHOTOS' })).toEqual(['studio']);
		expect(left({ search: ' youtube ' })).toEqual(['videos']);
		expect(left({ search: 'nothing' })).toEqual([]);
	});

	it('keeps the order of the list for the accounts of a group', () => {
		expect(left({ group: 'launch' })).toEqual(['studio', 'videos']);
		expect(left({ group: 'gone' })).toEqual(['studio', 'videos', 'signed-out']);
	});

	it('takes any choice of one filter and every filter at once', () => {
		expect(left({ types: ['video', 'writing'] })).toEqual(['videos', 'signed-out']);
		expect(left({ types: ['video', 'writing'], platforms: ['wordpress'] })).toEqual(['signed-out']);
		expect(left({ statuses: ['paused'] }, new Set(['videos', 'signed-out']))).toEqual(['videos']);
	});

	it('says first that an account must sign in again', () => {
		expect(connectionStatus(signedOut, new Set(['signed-out']))).toBe('reconnect');
		expect(connectionStatus(studio, new Set(['studio']))).toBe('paused');
		expect(connectionStatus(studio, new Set())).toBe('connected');
	});

	it('names every group an account is in', () => {
		expect(
			accountGroups([...groups, group('all', ['studio'])], 'studio').map(({ id }) => id)
		).toEqual(['launch', 'all']);
	});
});
