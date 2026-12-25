import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { QueryClientProvider } from '@tanstack/svelte-query';
import { OpenPostQueryError } from '@openpost/query-catalog';
import { m } from '#lib/paraglide/messages.js';
import { client, type Workspace } from '#lib/api/client.ts';
import { queryClient } from '#lib/query/client.ts';
import { queryAPI } from '#lib/query/api.ts';
import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
import PublishPage from './publish-page.svelte';
import type { Publication } from './queue.ts';
import '../../../routes/layout.css';

const route = vi.hoisted(() => ({
	url: new URL('https://app.example/posts'),
	route: { id: '/posts' },
	shallow: null
}));
// oxlint-disable-next-line anti-slop/no-module-mocking
vi.mock('$app/state', () => ({ page: route }));
const goto = vi.hoisted(() => vi.fn(async () => {}));
// oxlint-disable-next-line anti-slop/no-module-mocking
vi.mock('$app/navigation', async (load) => ({ ...(await load<object>()), goto }));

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

function post(id: string, workspaceId = workspace.id): Publication {
	return {
		id,
		workspace_id: workspaceId,
		created_by: 'fixture-user',
		creation_source: 'web',
		creation_preset: '',
		content_profile: '',
		intent: '',
		random_delay_minutes: 0,
		random_delay_inherited: false,
		metadata: {},
		segments: [],
		media: [],
		status: 'draft',
		revision: 1,
		created_at: '2026-12-24T12:00:00Z',
		updated_at: '2026-12-24T12:00:00Z',
		source_text: id,
		title: '',
		renditions: []
	};
}

function deferred<T>() {
	let resolve!: (value: T) => void;
	const promise = new Promise<T>((done) => {
		resolve = done;
	});
	return { promise, resolve };
}
const list = vi.spyOn(queryAPI, 'listActivityPublications');
const get = vi.spyOn(client, 'GET');
const remove = vi.spyOn(client, 'DELETE');
const create = vi.spyOn(client, 'POST');

beforeEach(() => {
	queryClient.clear();
	workspaceCtx.currentWorkspace = workspace;
	workspaceCtx.workspaces = [workspace];
	workspaceCtx.settingsWorkspaceID = workspace.id;
	get.mockReset();
	get.mockImplementation(async (path) => ({
		data: path === '/posting-schedules/queue-pauses' ? { items: [] } : [],
		response: new Response()
	}));
	remove.mockReset();
	remove.mockRejectedValue(new Error('Unexpected DELETE in selection test'));
	create.mockReset();
	create.mockRejectedValue(new Error('Unexpected POST in selection test'));
	list.mockReset();
	goto.mockClear();
	route.url = new URL('https://app.example/posts');
});
afterEach(() => {
	queryClient.clear();
	workspaceCtx.currentWorkspace = null;
	workspaceCtx.workspaces = [];
	workspaceCtx.settingsWorkspaceID = '';
});

it('waits for the draft bucket before selecting all matching posts', async () => {
	const second = deferred<{ items: Publication[]; total: number; nextCursor: string }>();
	list.mockImplementation(async (_id, bucket, { cursor }) => {
		if (bucket !== 'draft') return { items: [], total: 0, nextCursor: '' };
		return cursor ? second.promise : { items: [post('First draft')], total: 2, nextCursor: 'next' };
	});
	const screen = await render(
		PublishPage,
		{},
		{ wrapper: QueryClientProvider, wrapperProps: { client: queryClient } }
	);
	await screen.getByRole('checkbox', { name: 'First draft' }).click();
	await screen.getByRole('button', { name: 'Select all matching posts' }).click();
	await expect.element(screen.getByRole('button', { name: 'Delete', exact: true })).toBeDisabled();
	second.resolve({ items: [post('Late draft')], total: 2, nextCursor: '' });
	await expect.element(screen.getByRole('checkbox', { name: 'Late draft' })).toBeChecked();
	await expect.element(screen.getByRole('checkbox', { name: 'First draft' })).toBeChecked();
	await expect.element(screen.getByRole('button', { name: 'Delete', exact: true })).toBeEnabled();
	expect(remove).not.toHaveBeenCalled();
	expect(create).not.toHaveBeenCalled();
});

it('does not select posts in a new workspace after the old page returns', async () => {
	const second = deferred<{ items: Publication[]; total: number; nextCursor: string }>();
	list.mockImplementation(async (id, bucket, { cursor }) => {
		if (bucket !== 'draft') return { items: [], total: 0, nextCursor: '' };
		if (id === 'workspace-b') return { items: [post('Other draft', id)], total: 1, nextCursor: '' };
		return cursor ? second.promise : { items: [post('First draft')], total: 2, nextCursor: 'next' };
	});
	const screen = await render(
		PublishPage,
		{},
		{ wrapper: QueryClientProvider, wrapperProps: { client: queryClient } }
	);
	await screen.getByRole('checkbox', { name: 'First draft' }).click();
	await screen.getByRole('button', { name: 'Select all matching posts' }).click();
	await expect.element(screen.getByRole('button', { name: 'Delete', exact: true })).toBeDisabled();
	workspaceCtx.currentWorkspace = { ...workspace, id: 'workspace-b' };
	workspaceCtx.settingsWorkspaceID = 'workspace-b';
	second.resolve({ items: [post('Old late draft')], total: 2, nextCursor: '' });
	await expect.element(screen.getByRole('checkbox', { name: 'Other draft' })).not.toBeChecked();
	expect(remove).not.toHaveBeenCalled();
	expect(create).not.toHaveBeenCalled();
});

it('keeps a loaded-only selection when an independent bucket reaches its safety cap', async () => {
	list.mockImplementation(async (_id, bucket, { cursor }) => {
		if (bucket !== 'draft') return { items: [], total: 0, nextCursor: '' };
		const n = Number(cursor || '1');
		return { items: [post(`Draft ${n}`)], total: 11, nextCursor: String(n + 1) };
	});
	const screen = await render(
		PublishPage,
		{},
		{ wrapper: QueryClientProvider, wrapperProps: { client: queryClient } }
	);
	await expect
		.element(screen.getByRole('checkbox', { name: 'Draft 10', exact: true }))
		.toBeVisible();
	await screen.getByRole('checkbox', { name: 'Draft 1', exact: true }).click();
	await screen.getByRole('button', { name: 'Select all', exact: true }).click();
	await screen.getByRole('button', { name: 'Select all matching posts' }).click();
	await expect
		.element(screen.getByRole('button', { name: 'Select all matching posts' }))
		.toBeEnabled();
	await expect
		.element(screen.getByRole('checkbox', { name: 'Draft 10', exact: true }))
		.toBeChecked();
	expect(list.mock.calls.filter(([, bucket]) => bucket === 'draft')).toHaveLength(10);
	expect(remove).not.toHaveBeenCalled();
	expect(create).not.toHaveBeenCalled();
});

it('keeps the previous selection when a later page fails after new rows arrived', async () => {
	const second = deferred<{ items: Publication[]; total: number; nextCursor: string }>();
	list.mockImplementation(async (_id, bucket, { cursor }) => {
		if (bucket !== 'draft') return { items: [], total: 0, nextCursor: '' };
		if (!cursor) return { items: [post('First draft')], total: 2, nextCursor: 'next' };
		if (cursor === 'next') return second.promise;
		throw new OpenPostQueryError('Fixture page refused', { status: 400 });
	});
	const screen = await render(
		PublishPage,
		{},
		{ wrapper: QueryClientProvider, wrapperProps: { client: queryClient } }
	);
	await screen.getByRole('checkbox', { name: 'First draft' }).click();
	await screen.getByRole('button', { name: 'Select all matching posts' }).click();
	await expect.element(screen.getByRole('button', { name: 'Delete', exact: true })).toBeDisabled();
	second.resolve({ items: [post('Late draft')], total: 2, nextCursor: 'failed' });
	await expect.element(screen.getByRole('button', { name: 'Delete', exact: true })).toBeEnabled();
	await expect.element(screen.getByRole('checkbox', { name: 'First draft' })).toBeChecked();
	await expect.element(screen.getByRole('checkbox', { name: 'Late draft' })).not.toBeChecked();
	expect(remove).not.toHaveBeenCalled();
	expect(create).not.toHaveBeenCalled();
});

it('selects every draft although more sent posts are on the server than are read', async () => {
	route.url = new URL('https://app.example/posts?status=draft');
	const second = deferred<{ items: Publication[]; total: number; nextCursor: string }>();
	list.mockImplementation(async (_id, bucket, { cursor }) => {
		if (bucket === 'published') {
			const sent = post(`Sent ${cursor || '1'}`);
			return {
				items: [{ ...sent, status: 'published', created_at: '2026-12-25T12:00:00Z' }],
				total: 5000,
				nextCursor: String(Number(cursor || '1') + 1)
			};
		}
		if (bucket !== 'draft') return { items: [], total: 0, nextCursor: '' };
		return cursor ? second.promise : { items: [post('First draft')], total: 2, nextCursor: 'next' };
	});
	const screen = await render(
		PublishPage,
		{},
		{ wrapper: QueryClientProvider, wrapperProps: { client: queryClient } }
	);
	await screen.getByRole('checkbox', { name: 'First draft' }).click();
	await screen.getByRole('button', { name: 'Select all matching posts' }).click();
	second.resolve({ items: [post('Late draft')], total: 2, nextCursor: '' });
	await expect.element(screen.getByRole('checkbox', { name: 'Late draft' })).toBeChecked();
	await expect.element(screen.getByRole('checkbox', { name: 'First draft' })).toBeChecked();
	const sentPages = list.mock.calls.filter(([, bucket]) => bucket === 'published');
	expect(sentPages.map(([, , { cursor }]) => cursor ?? '')).toEqual(['']);
});

const openAt = async (search: string) => {
	route.url = new URL(`https://app.example/posts${search}`);
	return render(
		PublishPage,
		{},
		{ wrapper: QueryClientProvider, wrapperProps: { client: queryClient } }
	);
};
const only = (bucket: string, item: Publication) =>
	list.mockImplementation(async (_id, asked) => ({
		items: asked === bucket ? [item] : [],
		total: asked === bucket ? 1 : 0,
		nextCursor: ''
	}));

it('shows the post the address names, from the list or from the server', async () => {
	only('published', { ...post('Out since Monday'), status: 'published' });
	const read = vi
		.spyOn(queryAPI, 'getPublication')
		.mockImplementation(async (_workspace, id) => ({ ...post(id), status: 'published' }));
	const screen = await openAt('?open=Out+since+Monday');
	const drawer = screen.getByTestId('post-drawer');
	await expect.element(drawer.getByText('Out since Monday').first()).toBeVisible();
	expect(read).not.toHaveBeenCalled();
	await screen.unmount();

	const other = await openAt('?open=Not+on+the+list');
	await expect
		.element(other.getByTestId('post-drawer').getByText('Not on the list').first())
		.toBeVisible();
	expect(read).toHaveBeenCalledOnce();
	read.mockRestore();
});

it('tells a post that is gone from one that could not be read', async () => {
	only('draft', post('First draft'));
	const read = vi.spyOn(queryAPI, 'getPublication');
	read.mockRejectedValue(new OpenPostQueryError('Not here', { status: 404 }));
	const screen = await openAt('?open=gone');
	const drawer = screen.getByTestId('post-drawer');
	await expect.element(drawer.getByText(m.postmovo_post_gone())).toBeVisible();
	expect(drawer.getByRole('button', { name: m.common_retry() }).elements()).toHaveLength(0);
	await screen.unmount();

	read.mockRejectedValue(new OpenPostQueryError('Refused', { status: 400 }));
	const other = await openAt('?open=unread');
	const retry = other.getByTestId('post-drawer').getByRole('button', { name: m.common_retry() });
	await expect.element(retry).toBeVisible();
	read.mockResolvedValue({ ...post('Read at last'), id: 'unread', status: 'published' });
	await retry.click();
	await expect
		.element(other.getByTestId('post-drawer').getByText('Read at last').first())
		.toBeVisible();
	read.mockRestore();
});

it('opens a draft to be written on and any other post to be looked at', async () => {
	only('draft', post('First draft'));
	const screen = await openAt('');
	await screen.getByTestId('post-grid-open').click();
	await vi.waitFor(() =>
		expect(goto).toHaveBeenCalledWith('/publications/First%20draft', { shallow: true })
	);
	await screen.unmount();
	goto.mockClear();
	queryClient.clear();

	only('published', { ...post('Out since Monday'), status: 'published' });
	const other = await openAt('?view=grid');
	await other.getByTestId('post-grid-open').click();
	await vi.waitFor(() => expect(goto).toHaveBeenCalledOnce());
	expect(String(goto.mock.calls.flat()[0])).toBe(
		'https://app.example/posts?view=grid&open=Out+since+Monday'
	);
});
