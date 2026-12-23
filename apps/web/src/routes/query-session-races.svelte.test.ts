import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { userProfileDefaults } from '#lib/test-fixtures/user-profile.ts';
import { render } from 'vitest-browser-svelte';
import { QueryClientProvider } from '@tanstack/svelte-query';
import { client, type User, type Workspace } from '#lib/api/client.ts';
import type { components } from '#lib/api/types.js';
import { queryClient } from '#lib/query/client.ts';
import { auth, registerAuthQueryAuthorizationBoundary } from '#lib/stores/auth.ts';
import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
import MediaPage from './media/+page.svelte';
import './layout.css';

const getMock = vi.spyOn(client, 'GET');
const postMock = vi.spyOn(client, 'POST');
const initializeMock = vi.spyOn(workspaceCtx, 'initialize');

function deferred<T>() {
	let resolve!: (value: T) => void;
	const promise = new Promise<T>((done) => {
		resolve = done;
	});
	return { promise, resolve };
}

async function settleLateResponse(response: Promise<unknown>) {
	// A guarded late response leaves no cache effect to await, so give its
	// continuation a macrotask before the following absence checks run.
	await response;
	await new Promise((resolve) => setTimeout(resolve, 0));
}

describe('route mutation sessions', () => {
	// The root layout registers the signed-in session as the query boundary; these routes render
	// without it, so the test registers it the same way.
	let restoreBoundary: () => void = () => {};
	afterEach(() => restoreBoundary());

	beforeEach(() => {
		restoreBoundary = registerAuthQueryAuthorizationBoundary(auth);
		queryClient.clear();
		auth.setUser(user('user-a'));
		workspaceCtx.currentWorkspace = workspace;
		workspaceCtx.workspaces = [workspace];
		workspaceCtx.settingsWorkspaceID = workspace.id;
		initializeMock.mockReset();
		initializeMock.mockResolvedValue();
		getMock.mockReset();
		postMock.mockReset();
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

function renderWithQuery(component: typeof MediaPage) {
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

function user(id: string): User {
	return {
		...userProfileDefaults,
		id,
		email: `${id}@example.com`,
		username: id,
		is_admin: false,
		is_managed: false,
		has_password: true,
		legal_acceptance_required: false,
		email_verified: true,
		created_at: '2026-09-01T10:00:00Z'
	};
}
