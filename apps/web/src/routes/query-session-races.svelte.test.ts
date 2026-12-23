import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { userProfileDefaults } from '#lib/test-fixtures/user-profile.ts';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { QueryClientProvider, type InfiniteData } from '@tanstack/svelte-query';
import { inboxQueryKeys, type EngagementPage as EngagementPageData } from '@openpost/query-catalog';
import { client, type User, type Workspace } from '#lib/api/client.ts';
import type { components } from '#lib/api/types.js';
import { queryClient } from '#lib/query/client.ts';
import { inboxUpdateAPI } from '#lib/query/inbox.ts';
import { pendingInboxChanges } from '#lib/test-fixtures/inbox.ts';
import { auth, registerAuthQueryAuthorizationBoundary } from '#lib/stores/auth.ts';
import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
import EngagementPage from './inbox/engagement/+page.svelte';
import MediaPage from './media/+page.svelte';
import './layout.css';

const getMock = vi.spyOn(client, 'GET');
const postMock = vi.spyOn(client, 'POST');
const putMock = vi.spyOn(client, 'PUT');
const initializeMock = vi.spyOn(workspaceCtx, 'initialize');
const updatesMock = vi.spyOn(inboxUpdateAPI, 'inboxChanges');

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

function cachedEngagement(itemID: string) {
	const data = queryClient.getQueryData<InfiniteData<EngagementPageData>>(
		inboxQueryKeys.engagement(workspace.id, { limit: 100, unreadOnly: true })
	);
	return data?.pages.flatMap((page) => page.items ?? []).find((item) => item.id === itemID);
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

	it('does not apply an old publication search to the next Workspace', async () => {
		const publicationQueries: { workspaceID: string; search?: string }[] = [];
		getMock.mockImplementation(async (path, options) => {
			if (path === '/engagement') {
				return {
					data: { items: [], total: 0, sync_states: [], next_cursor: '' }
				};
			}
			if (path === '/publications') {
				// SAFETY: The path check identifies the /publications query request.
				const query = (
					options as {
						params: { query: { workspace_id: string; search?: string } };
					}
				).params.query;
				publicationQueries.push({
					workspaceID: query.workspace_id,
					search: query.search
				});
				return {
					data: [],
					response: new Response(null, { headers: { 'X-Next-Cursor': '' } })
				};
			}
			if (path === '/accounts') return { data: [] };
			return { data: [] };
		});
		const screen = await renderWithQuery(EngagementPage);
		await vi.waitFor(() =>
			expect(publicationQueries.some(({ workspaceID }) => workspaceID === workspace.id)).toBe(true)
		);
		await screen.getByRole('button', { name: 'Filters', exact: true }).click();
		await screen.getByRole('combobox', { name: 'All posts' }).click();
		await screen.getByPlaceholder('Search posts').fill('old workspace search');
		workspaceCtx.currentWorkspace = workspaceB;
		workspaceCtx.workspaces = [workspaceB];
		workspaceCtx.settingsWorkspaceID = workspaceB.id;
		await vi.waitFor(() =>
			expect(
				publicationQueries.some(
					({ workspaceID, search }) => workspaceID === workspaceB.id && !search
				)
			).toBe(true)
		);
		await new Promise((resolve) => setTimeout(resolve, 300));
		const nextWorkspaceSearches = publicationQueries
			.filter(({ workspaceID }) => workspaceID === workspaceB.id)
			.map(({ search }) => search ?? '');
		expect(nextWorkspaceSearches).not.toContain('old workspace search');

		// Positive control: the picker still searches the Workspace it now shows. A Workspace
		// switch remounts the view, so its filters start closed and empty.
		await screen.getByRole('button', { name: 'Filters', exact: true }).click();
		await screen.getByRole('combobox', { name: 'All posts' }).click();
		await screen.getByPlaceholder('Search posts').fill('fresh workspace search');
		await vi.waitFor(
			() =>
				expect(publicationQueries).toContainEqual({
					workspaceID: workspaceB.id,
					search: 'fresh workspace search'
				}),
			{ timeout: 3000 }
		);
	});

	it("does not apply an old actor's queued Engagement action to the current queue", async () => {
		let activeItem = engagementItem('Ada', false);
		getMock.mockImplementation(async (path) => {
			if (path === '/engagement') {
				return {
					data: {
						items: [activeItem],
						total: 1,
						sync_states: [],
						next_cursor: ''
					}
				};
			}
			if (path === '/publications') {
				return {
					data: [],
					response: new Response(null, { headers: { 'X-Next-Cursor': '' } })
				};
			}
			if (path === '/accounts') return { data: [] };
			return { data: [] };
		});
		const oldActorLike = deferred<{
			data: Record<string, never>;
			response: Response;
		}>();
		const currentActorLike = deferred<{
			data: Record<string, never>;
			response: Response;
		}>();
		const likes = [oldActorLike, currentActorLike];
		postMock.mockImplementation(async (path) =>
			path === '/engagement/{item_id}/actions'
				? likes.shift()!.promise
				: { data: {}, response: new Response() }
		);

		const screen = await renderWithQuery(EngagementPage);
		await expect.element(screen.getByText('Comment from Ada')).toBeVisible();
		await screen.getByRole('button', { name: 'Like' }).click();
		await vi.waitFor(() => expect(postMock).toHaveBeenCalledOnce());

		activeItem = engagementItem('Bea', false);
		await screen.unmount();
		auth.setUser(user('user-b'));
		restoreWorkspace();
		const currentScreen = await renderWithQuery(EngagementPage);
		await expect.element(currentScreen.getByText('Comment from Bea')).toBeVisible();
		await vi.waitFor(() => expect(cachedEngagement('engagement-1')?.liked).toBe(false));

		oldActorLike.resolve({ data: {}, response: new Response() });
		await settleLateResponse(oldActorLike.promise);
		expect(actionPosts('/engagement/state')).toHaveLength(0);
		expect(cachedEngagement('engagement-1')).toMatchObject({
			liked: false,
			can_like: true
		});
		await expect.element(currentScreen.getByRole('button', { name: 'Like' })).toBeVisible();
		await expect.element(currentScreen.getByText('Comment from Bea')).toBeVisible();

		// Same-session control: the same action applies once the actor is current.
		await currentScreen.getByRole('button', { name: 'Like' }).click();
		await vi.waitFor(() => expect(actionPosts('/engagement/{item_id}/actions')).toHaveLength(2));
		currentActorLike.resolve({ data: {}, response: new Response() });
		await vi.waitFor(() =>
			expect(cachedEngagement('engagement-1')).toMatchObject({
				liked: true,
				can_like: false
			})
		);
		await expect.element(currentScreen.getByRole('button', { name: 'Unlike' })).toBeVisible();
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

function renderWithQuery(component: typeof EngagementPage | typeof MediaPage) {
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

function engagementItem(name: string, liked: boolean) {
	return {
		id: 'engagement-1',
		workspace_id: workspace.id,
		rendition_id: 'rendition-1',
		social_account_id: 'account-a',
		platform: 'bluesky',
		remote_id: 'remote-engagement-1',
		parent_remote_id: '',
		conversation_remote_id: '',
		author_remote_id: 'person-1',
		author_name: name,
		author_handle: `@${name.toLowerCase()}`,
		author_avatar_url: '',
		body: `Comment from ${name}`,
		attachments: [],
		is_ours: false,
		can_reply: true,
		can_hide: true,
		can_delete: true,
		can_like: !liked,
		can_unlike: liked,
		hidden: false,
		liked,
		last_seen_at: '2026-09-01T10:00:00Z',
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
