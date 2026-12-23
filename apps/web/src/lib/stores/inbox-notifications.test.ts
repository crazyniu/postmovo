import type { NotificationPage, NotificationQueryAPI } from '@openpost/query-catalog';
import { QueryClient } from '@tanstack/query-core';
import { describe, expect, it, vi } from 'vitest';
import {
	captureQueryMutationSession,
	registerQueryAuthorizationBoundary
} from '#lib/query/authorization-boundary.ts';
import { NotificationInboxStore } from './notifications.svelte';

function bell() {
	const listNotifications = vi.fn<NotificationQueryAPI['listNotifications']>().mockResolvedValue({
		items: [],
		unread_count: 2
	});
	const store = new NotificationInboxStore(new QueryClient(), {
		listNotifications,
		getNotificationPreferences: vi.fn(),
		getQueueReminderSettings: vi.fn()
	});
	return { store, listNotifications };
}

describe('notifications after an Inbox read or reply', () => {
	it('replaces an in-flight initial bell response with the committed count', async () => {
		const { store, listNotifications } = bell();
		const earlier = Promise.withResolvers<NotificationPage>();
		listNotifications.mockReturnValueOnce(earlier.promise);
		const loading = store.ensureLoaded('a');
		const view = { workspaceID: 'a', session: captureQueryMutationSession() };
		const refresh = store.reconcileInboxRead(view);
		earlier.resolve({ items: [], unread_count: 5 });
		await Promise.all([loading, refresh]);
		expect(store.snapshot('a').unreadCount).toBe(2);
	});

	it('leaves the active Workspace subscribed when an older Workspace finishes', async () => {
		const { store, listNotifications } = bell();
		await store.ensureLoaded('a');
		const view = { workspaceID: 'a', session: captureQueryMutationSession() };
		await store.ensureLoaded('b');
		await store.reconcileInboxRead(view);
		expect(listNotifications).toHaveBeenCalledTimes(2);
		await store.reconcileInboxRead({ ...view, workspaceID: 'b' });
		expect(listNotifications.mock.calls.map(([id]) => id)).toEqual(['a', 'b', 'b']);
	});

	it('ignores a previous session after a new actor signs in to the same Workspace', async () => {
		const { store, listNotifications } = bell();
		const view = { workspaceID: 'a', session: captureQueryMutationSession() };
		const restore = registerQueryAuthorizationBoundary(undefined);
		try {
			await store.ensureLoaded('a');
			await store.reconcileInboxRead(view);
			expect(listNotifications).toHaveBeenCalledTimes(1);
		} finally {
			restore();
		}
	});
});
