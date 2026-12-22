import { describe, expect, it } from 'vitest';
import type { ObjectMenuEntry } from '#lib/components/object-menu-entries.svelte';
import {
	networkDeleteMenuEntry,
	offNetwork,
	offNetworkStatus,
	withNetworkDeleteEntry
} from './network-deletion.ts';

const run = () => {};
const remove: ObjectMenuEntry = {
	kind: 'item',
	id: 'delete',
	label: 'Remove from PostMovo',
	run
};
const menu: ObjectMenuEntry[] = [
	{ kind: 'item', id: 'duplicate', label: 'Duplicate', run },
	{ kind: 'separator', id: 'before-delete' },
	remove
];

describe('network deletion menu', () => {
	it('offers the network by name just before Remove from PostMovo', () => {
		const entry = networkDeleteMenuEntry(
			{
				platform: 'facebook',
				network_deletion: { supported: true, reconnect_required: false }
			},
			run
		);
		const ids = withNetworkDeleteEntry(menu, entry).map((item) => item.id);

		expect(ids).toEqual(['duplicate', 'before-delete', 'delete-from-network', 'delete']);
		expect(entry).toMatchObject({
			label: 'Delete from Facebook…',
			destructive: true
		});
	});

	it('keeps a network that cannot delete visible, disabled, with the reason', () => {
		const reason = "TikTok doesn't let apps delete posts. Delete it in the TikTok app.";
		const entry = networkDeleteMenuEntry(
			{
				platform: 'tiktok',
				network_deletion: {
					supported: false,
					reconnect_required: false,
					unsupported_reason: reason
				}
			},
			run
		);

		expect(entry).toMatchObject({
			disabled: true,
			reason,
			label: 'Delete from TikTok'
		});
	});

	it('offers nothing once the post is off its network or being deleted', () => {
		for (const state of ['deleting', 'deleted', 'gone'] as const) {
			const rendition = {
				platform: 'facebook',
				network_deletion: { supported: true, reconnect_required: false, state }
			};
			expect(networkDeleteMenuEntry(rendition, run)).toBeNull();
			expect(offNetwork(rendition)).toBe(state !== 'deleting');
		}
		expect(withNetworkDeleteEntry(menu, null)).toBe(menu);
	});
});

describe('the state chip of a post taken off its network', () => {
	const on = (platform: string, state?: 'deleting' | 'deleted' | 'gone') => ({
		platform,
		network_deletion: { supported: true, reconnect_required: false, state }
	});

	it('says where the post was deleted, once nothing of it is left', () => {
		expect(offNetworkStatus([on('youtube', 'deleted')])).toBe('Deleted from YouTube');
		expect(offNetworkStatus([on('facebook', 'gone')])).toBe('No longer on Facebook');
		expect(offNetworkStatus([on('facebook', 'deleted'), on('facebook', 'gone')])).toBe(
			'No longer on Facebook'
		);
		expect(offNetworkStatus([on('facebook', 'deleted'), on('youtube', 'deleted')])).toBe(
			'No longer on any network'
		);
	});

	it('leaves a post alone while one destination still has it', () => {
		expect(offNetworkStatus([])).toBe('');
		expect(offNetworkStatus([on('youtube')])).toBe('');
		expect(offNetworkStatus([on('youtube', 'deleting')])).toBe('');
		expect(offNetworkStatus([on('facebook', 'deleted'), on('youtube')])).toBe('');
	});
});
