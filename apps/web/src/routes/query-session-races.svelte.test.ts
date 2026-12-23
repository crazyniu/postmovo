import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { userProfileDefaults } from '#lib/test-fixtures/user-profile.ts';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { QueryClientProvider, type InfiniteData } from '@tanstack/svelte-query';
import {
	inboxQueryKeys,
	type ConversationPage,
	type MessagePage
} from '@openpost/query-catalog';
import { client, type User, type Workspace } from '#lib/api/client.ts';
import type { components } from '#lib/api/types.js';
import { queryClient } from '#lib/query/client.ts';
import { inboxUpdateAPI } from '#lib/query/inbox.ts';
import { pendingInboxChanges } from '#lib/test-fixtures/inbox.ts';
import { auth, registerAuthQueryAuthorizationBoundary } from '#lib/stores/auth.ts';
import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
import MessagesPage from './inbox/messages/+page.svelte';
import MediaPage from './media/+page.svelte';
import './layout.css';

const getMock = vi.spyOn(client, 'GET');
const postMock = vi.spyOn(client, 'POST');
const putMock = vi.spyOn(client, 'PUT');
const initializeMock = vi.spyOn(workspaceCtx, 'initialize');
const updatesMock = vi.spyOn(inboxUpdateAPI, 'inboxChanges');
const activityMock = vi.spyOn(inboxUpdateAPI, 'inboxActivity');

function deferred<T>() {
	let resolve!: (value: T) => void;
	const promise = new Promise<T>((done) => {
		resolve = done;
	});
	return { promise, resolve };
}

function actionPosts(path: string) {
	// NOTE: postMock.mock.calls is typed as never[] because the spied
	// openapi-fetch POST overloads resolve call parameters to never, so
	// index instead of destructuring (never has no iterator).
	return postMock.mock.calls.filter((call) => call[0] === path);
}

async function settleLateResponse(response: Promise<unknown>) {
	// A guarded late response leaves no cache effect to await, so give its
	// continuation a macrotask before the following absence checks run.
	await response;
	await new Promise((resolve) => setTimeout(resolve, 0));
}

function cachedConversations() {
	const data = queryClient.getQueryData<InfiniteData<ConversationPage>>(
		inboxQueryKeys.conversations(workspace.id, { unreadOnly: true, limit: 100 })
	);
	return data?.pages.flatMap((page) => page.items ?? []) ?? [];
}

function cachedMessages(conversationID: string) {
	const data = queryClient.getQueryData<InfiniteData<MessagePage>>(
		inboxQueryKeys.messages(workspace.id, conversationID, { limit: 200 })
	);
	return data?.pages.flatMap((page) => page.items ?? []) ?? [];
}

describe('route mutation sessions', () => {
	// The root layout registers the signed-in session as the query boundary; these routes render
	// without it, so the test registers it the same way.
	let restoreBoundary: () => void = () => {};
	afterEach(() => restoreBoundary());

	beforeEach(() => {
		restoreBoundary = registerAuthQueryAuthorizationBoundary(auth);
		// These cases control authored mutations, not the realtime transport.
		updatesMock.mockImplementation((_workspaceId, _cursor, signal) => pendingInboxChanges(signal));
		activityMock.mockResolvedValue();
		queryClient.clear();
		auth.setUser(user('user-a'));
		workspaceCtx.currentWorkspace = workspace;
		workspaceCtx.workspaces = [workspace];
		workspaceCtx.settingsWorkspaceID = workspace.id;
		initializeMock.mockReset();
		initializeMock.mockResolvedValue();
		getMock.mockReset();
		postMock.mockReset();
		putMock.mockReset();
	});

	it("does not mark the next actor's conversation as read", async () => {
		// The conversation list and thread share the desktop two-pane layout.
		await page.viewport(1280, 900);
		let activeConversation = conversation('Ada', 1);
		getMock.mockImplementation(async (path) => {
			if (path === '/messages') {
				return {
					data: {
						items: [activeConversation],
						total: 1,
						sync_states: [],
						next_cursor: ''
					}
				};
			}
			if (path === '/messages/{conversation_id}') {
				return {
					data: { items: [], next_cursor: '' },
					response: new Response()
				};
			}
			if (path === '/accounts') return { data: [] };
			return { data: [] };
		});
		const oldActorRead = deferred<{
			data: Record<string, never>;
			response: Response;
		}>();
		const currentActorRead = deferred<{
			data: Record<string, never>;
			response: Response;
		}>();
		const reads = [oldActorRead, currentActorRead];
		postMock.mockImplementation(async (path) =>
			path === '/messages/{conversation_id}/state'
				? reads.shift()!.promise
				: { data: {}, response: new Response() }
		);

		const screen = await renderWithQuery(MessagesPage);
		const oldConversation = screen.getByRole('button', { name: /Ada/ });
		await expect.element(oldConversation).toHaveAttribute('data-unread', 'true');
		await oldConversation.click();
		await vi.waitFor(() => expect(postMock).toHaveBeenCalledOnce());

		activeConversation = conversation('Bea', 4);
		await screen.unmount();
		auth.setUser(user('user-b'));
		restoreWorkspace();
		const currentScreen = await renderWithQuery(MessagesPage);
		const currentConversation = currentScreen.getByRole('button', {
			name: /Bea/
		});
		await expect.element(currentConversation).toHaveAttribute('data-unread', 'true');
		await vi.waitFor(() =>
			expect(cachedConversations().find((item) => item.id === 'conversation-1')?.unread_count).toBe(
				4
			)
		);

		oldActorRead.resolve({ data: {}, response: new Response() });
		await settleLateResponse(oldActorRead.promise);
		await expect.element(currentConversation).toHaveAttribute('data-unread', 'true');
		expect(cachedConversations().find((item) => item.id === 'conversation-1')?.unread_count).toBe(
			4
		);

		// Same-session control: this actor's own read still clears the shared entry.
		await currentConversation.click();
		await vi.waitFor(() => expect(postMock).toHaveBeenCalledTimes(2));
		currentActorRead.resolve({ data: {}, response: new Response() });
		await expect.element(currentConversation).toHaveAttribute('data-unread', 'false');
		expect(cachedConversations().find((item) => item.id === 'conversation-1')?.unread_count).toBe(
			0
		);
	});

	it('keeps the current conversation draft when an earlier send completes', async () => {
		// The conversation switcher collapses below desktop widths.
		await page.viewport(1280, 900);
		const conversations = [
			conversation('Ada', 0, 'conversation-a'),
			conversation('Bea', 0, 'conversation-b')
		];
		getMock.mockImplementation(async (path, options) => {
			if (path === '/messages') {
				return {
					data: {
						items: conversations,
						total: 2,
						sync_states: [],
						next_cursor: ''
					}
				};
			}
			if (path === '/messages/{conversation_id}') {
				// SAFETY: This generated client path always carries its conversation path parameter.
				const conversationID = (options as { params: { path: { conversation_id: string } } }).params
					.path.conversation_id;
				return {
					data: {
						items: [
							directMessage(
								`message-${conversationID}`,
								conversationID === 'conversation-a' ? 'Ada thread' : 'Bea thread',
								conversationID
							)
						],
						next_cursor: ''
					},
					response: new Response()
				};
			}
			if (path === '/accounts') return { data: [] };
			return { data: [] };
		});
		const send = deferred<{
			data: ReturnType<typeof directMessage>;
			response: Response;
		}>();
		postMock.mockReturnValue(send.promise);

		const screen = await renderWithQuery(MessagesPage);
		await screen.getByRole('button', { name: /Ada/ }).click();
		await expect.element(screen.getByText('Ada thread')).toBeVisible();
		const composer = screen.getByPlaceholder('Write a message…');
		await composer.fill('Reply to Ada');
		await screen.getByRole('button', { name: 'Send', exact: true }).click();
		await vi.waitFor(() => expect(postMock).toHaveBeenCalledOnce());

		await screen.getByRole('button', { name: /Bea/ }).click();
		await expect.element(screen.getByText('Bea thread')).toBeVisible();
		await composer.fill('Keep this Bea draft');
		await expect.element(screen.getByText('Queueing…')).toBeVisible();
		send.resolve({
			data: directMessage('message-sent-a', 'Reply to Ada', 'conversation-a'),
			response: new Response()
		});

		// The origin conversation receiving the sent message is the reconcile barrier;
		// the composer's pending status disappearing is the send-message settlement
		// barrier, so the draft is read only after the whole send flow finished.
		await vi.waitFor(() =>
			expect(cachedMessages('conversation-a').map((message) => message.body)).toContain(
				'Reply to Ada'
			)
		);
		await expect.element(screen.getByText('Queueing…')).not.toBeInTheDocument();
		expect(cachedMessages('conversation-b').map((message) => message.body)).not.toContain(
			'Reply to Ada'
		);
		await expect.element(composer).toHaveValue('Keep this Bea draft');
		await expect.element(screen.getByText('Bea thread')).toBeVisible();
	});

	it("does not restore old actor Media into the next actor's library", async () => {
		let activeMedia = mediaItem('media-a', 'actor-a.png');
		let mediaGets = 0;
		getMock.mockImplementation(async (path) => {
			if (path === '/media') {
				mediaGets += 1;
				return { data: { media: [activeMedia], total: 1 } };
			}
			if (path === '/media/tags') return { data: { tags: [], can_edit: true } };
			if (path === '/media/storage') {
				return {
					data: {
						used_bytes: 0,
						asset_count: 1,
						internal_bytes: 0,
						limit_bytes: 0
					}
				};
			}
			if (path === '/image-editor/presets') {
				return {
					data: {
						enabled: true,
						schema_version: 1,
						background_model_base_url: '',
						presets: []
					}
				};
			}
			return { data: [] };
		});
		const oldActorRestore = deferred<{
			data: Record<string, never>;
			response: Response;
		}>();
		const currentActorRestore = deferred<{
			data: Record<string, never>;
			response: Response;
		}>();
		const restores = [oldActorRestore, currentActorRestore];
		postMock.mockImplementation(async (path) =>
			path === '/media/{id}/restore'
				? restores.shift()!.promise
				: { data: {}, response: new Response() }
		);

		const screen = await renderWithQuery(MediaPage);
		await screen.getByRole('tab', { name: 'Trash', exact: true }).click();
		await expect.element(screen.getByText('actor-a.png')).toBeVisible();
		await screen.getByRole('button', { name: 'Restore', exact: true }).click();
		await vi.waitFor(() => expect(postMock).toHaveBeenCalledOnce());

		activeMedia = mediaItem('media-b', 'actor-b.png');
		await screen.unmount();
		auth.setUser(user('user-b'));
		restoreWorkspace();
		const currentScreen = await renderWithQuery(MediaPage);
		await currentScreen.getByRole('tab', { name: 'Trash', exact: true }).click();
		await expect.element(currentScreen.getByText('actor-b.png')).toBeVisible();
		const mediaGetsBeforeStaleRestore = mediaGets;

		oldActorRestore.resolve({ data: {}, response: new Response() });
		await settleLateResponse(oldActorRestore.promise);
		expect(mediaGets, 'old actor restore must not reload the current media list').toBe(
			mediaGetsBeforeStaleRestore
		);
		await expect.element(currentScreen.getByText('actor-b.png')).toBeVisible();
		await expect.element(currentScreen.getByText('actor-a.png')).not.toBeInTheDocument();
		// AppToast writes through svelte-sonner's Toaster, which component tests do not
		// mount; the observable success effect of a restore here is the library reload.

		// Same-session control: restoring here reloads the current library.
		const mediaGetsBeforeControl = mediaGets;
		await currentScreen.getByRole('button', { name: 'Restore', exact: true }).click();
		await vi.waitFor(() => expect(postMock).toHaveBeenCalledTimes(2));
		currentActorRestore.resolve({ data: {}, response: new Response() });
		await vi.waitFor(() => expect(mediaGets).toBe(mediaGetsBeforeControl + 1));
	});
});

function restoreWorkspace() {
	workspaceCtx.currentWorkspace = workspace;
	workspaceCtx.workspaces = [workspace];
	workspaceCtx.settingsWorkspaceID = workspace.id;
}

function renderWithQuery(
	component: typeof MessagesPage | typeof MediaPage
) {
	return render(
		component,
		{},
		{
			wrapper: QueryClientProvider,
			wrapperProps: { client: queryClient }
		}
	);
}

function mediaItem(id: string, originalFilename: string) {
	return {
		id,
		workspace_id: workspace.id,
		alt_text: '',
		analysis_status: 'ready',
		asset_kind: 'attachment',
		audio_channels: 0,
		bit_rate: 0,
		can_delete: true,
		created_at: '2026-09-01T10:00:00Z',
		duration_ms: 0,
		frame_rate: 0,
		height: 100,
		is_favorite: false,
		mime_type: 'image/png',
		original_filename: originalFilename,
		processing_progress: 100,
		processing_status: 'ready',
		public_url_status: 200,
		purge_after: '2035-09-08T10:00:00Z',
		retention_class: 'library',
		rotation: 0,
		size: 128,
		source: 'upload',
		tags: [],
		thumbnail_url: `/api/v1/media/${id}`,
		trashed_at: '2026-09-01T10:00:00Z',
		url: `/api/v1/media/${id}`,
		usage_count: 0,
		width: 100
	} satisfies components['schemas']['MediaListItem'];
}

function conversation(name: string, unreadCount: number, id = 'conversation-1') {
	return {
		id,
		workspace_id: workspace.id,
		social_account_id: 'account-a',
		platform: 'bluesky',
		remote_conversation_id: `remote-${id}`,
		counterpart_remote_id: 'person-1',
		counterpart_name: name,
		counterpart_handle: `@${name.toLowerCase()}`,
		counterpart_avatar_url: '',
		last_message_preview: `Message from ${name}`,
		last_remote_message_id: 'remote-message-1',
		unread_count: unreadCount,
		last_message_at: '2026-09-01T10:00:00Z',
		created_at: '2026-09-01T10:00:00Z',
		updated_at: '2026-09-01T10:00:00Z'
	};
}

function directMessage(id: string, body: string, conversationID = 'conversation-1') {
	return {
		id,
		workspace_id: workspace.id,
		conversation_id: conversationID,
		remote_message_id: id,
		author_remote_id: 'person-1',
		direction: 'inbound',
		body,
		attachments_json: '[]',
		send_status: 'sent',
		error_message: '',
		remote_created_at: '2026-09-01T10:00:00Z',
		created_at: '2026-09-01T10:00:00Z',
		updated_at: '2026-09-01T10:00:00Z'
	};
}

const workspace = {
	id: 'workspace-a',
	name: 'Workspace A',
	avatar_url: '',
	color: '#f97316',
	created_at: '2026-09-01T10:00:00Z',
	organization_id: '',
	organization_name: '',
	organization_role: 'owner',
	role: 'admin',
	can_edit: true,
	can_connect: true,
	can_approve: true,
	sso_required: false,
	sso_authenticated: true,
	sso_identity_linked: true,
	review_only_access: false
} satisfies Workspace;

const workspaceB = {
	...workspace,
	id: 'workspace-b',
	name: 'Workspace B'
} satisfies Workspace;

function user(id: string): User {
	return {
		...userProfileDefaults,
		id,
		email: `${id}@example.com`,
		username: id,
		public_profile_enabled: false,
		is_admin: false,
		is_managed: false,
		has_password: true,
		legal_acceptance_required: false,
		email_verified: true,
		created_at: '2026-09-01T10:00:00Z'
	};
}
