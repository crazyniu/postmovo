import { SvelteURL } from 'svelte/reactivity';
import { page as app } from '$app/state';
import { QueryClientProvider } from '@tanstack/svelte-query';
import { afterEach, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { m } from '#lib/paraglide/messages.js';
import { client, type SocialAccount, type Workspace } from '#lib/api/client.ts';
import { queryClient } from '#lib/query/client.ts';
import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
import ConnectionsPage from './connections-page.svelte';
import '../../../routes/layout.css';

// oxlint-disable-next-line anti-slop/no-module-mocking
vi.mock('$app/state', async () => {
	const { SvelteURL } = await import('svelte/reactivity');
	return { page: { url: new SvelteURL('https://app.example/connections'), shallow: null } };
});
// oxlint-disable-next-line anti-slop/no-module-mocking
vi.mock('$app/navigation', () => ({
	goto: async (url: URL) => {
		address().search = url.search;
	}
}));

function address(): SvelteURL {
	if (!(app.url instanceof SvelteURL)) throw new Error('Expected the reactive fixture URL');
	return app.url;
}

const workspace = {
	id: 'workspace-connections',
	name: 'Connections test',
	avatar_url: '',
	color: '',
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

afterEach(() => {
	address().search = '';
	workspaceCtx.currentWorkspace = null;
	vi.restoreAllMocks();
	queryClient.clear();
});

function renderPage(
	accounts: Partial<SocialAccount>[],
	{
		access = {},
		conflictOn = '',
		queued = []
	}: {
		access?: Partial<Workspace>;
		conflictOn?: string;
		queued?: { social_account_id: string; queued: number }[];
	} = {}
) {
	const list = accounts.map((fields, index) => ({
		id: `account-${index + 1}`,
		platform: 'instagram',
		is_active: true,
		account_username: 'littlejoy',
		display_name: 'Little Joy',
		grant_destination_count: 1,
		...fields
	}));
	const provider = (platform: string) => ({
		platform,
		auth_mode: 'oauth',
		configured: true,
		status: 'available',
		readiness: { state: 'healthy', connectable: true }
	});
	const answers = new Map<string, object>([
		['/accounts', list],
		['/accounts/providers', [provider('instagram'), provider('bluesky')]],
		['/social-sets', []],
		['/connect-links', { items: [], platforms: ['youtube'] }],
		['/posting-schedules/channel-queue-counts', { items: queued }],
		[
			'/capabilities',
			{
				capabilities: [
					{ provider: 'bluesky', media_shapes: ['text', 'single_image'] },
					{ provider: 'bluesky', media_shapes: ['multiple_images', 'video'] },
					{ provider: 'instagram', media_shapes: ['document'], unavailable_reason: 'Not yet' }
				]
			}
		]
	]);
	vi.spyOn(client, 'GET').mockImplementation(async (url) => ({
		data: answers.get(url) ?? { items: [] },
		response: new Response()
	}));
	const remove = vi.spyOn(client, 'DELETE').mockImplementation(async (url) => {
		const status = url === conflictOn ? 409 : 204;
		return {
			data: undefined,
			error: status === 409 ? { status, detail: 'last account' } : undefined,
			response: new Response(null, { status })
		};
	});
	workspaceCtx.currentWorkspace = { ...workspace, ...access };
	render(
		ConnectionsPage,
		{},
		{ wrapper: QueryClientProvider, wrapperProps: { client: queryClient } }
	);
	return remove;
}

it.each([
	['an account that shares its sign-in', { grant_destination_count: 2 }, '/accounts/{account_id}'],
	['an account with its own sign-in', {}, '/accounts/{account_id}/grant']
] as const)('disconnects %s through the operation that accepts it', async (_name, fields, path) => {
	const remove = renderPage([fields]);
	await page.getByRole('button', { name: 'More actions' }).click();
	await page.getByRole('menuitem', { name: 'Disconnect' }).click();
	await page.getByRole('alertdialog').getByRole('button', { name: 'Disconnect' }).click();
	await expect.poll(() => remove.mock.calls.length).toBe(1);
	expect(remove).toHaveBeenCalledWith(path, { params: { path: { account_id: 'account-1' } } });
});

it('takes a shared sign-in along with the last account chosen', async () => {
	const remove = renderPage([{ grant_destination_count: 2 }], {
		conflictOn: '/accounts/{account_id}'
	});
	await page.getByRole('checkbox', { name: 'Little Joy' }).click();
	await page.getByRole('toolbar').getByRole('button', { name: 'Disconnect' }).click();
	await page.getByRole('alertdialog').getByRole('button', { name: 'Disconnect' }).click();
	await expect
		.poll(() => remove.mock.calls.map((call) => String(call[0])))
		.toEqual(['/accounts/{account_id}', '/accounts/{account_id}/grant']);
});

it('lets an approver sign an account in again, not pause or disconnect it', async () => {
	renderPage([{}], { access: { role: 'approver', can_edit: false } });
	await page.getByRole('button', { name: 'More actions' }).click();
	await expect.element(page.getByRole('menuitem', { name: 'Refresh connection' })).toBeVisible();
	await expect.element(page.getByRole('menuitem', { name: 'Pause queue' })).not.toBeInTheDocument();
	await expect.element(page.getByRole('menuitem', { name: 'Disconnect' })).not.toBeInTheDocument();
});

it('offers the sign-in beside an account that lost it', async () => {
	renderPage([{ needs_reconnect: true }, { platform: 'youtube', display_name: 'Joy TV' }]);
	await expect.element(page.getByTestId('connection-needs-reconnect')).toBeVisible();
	await expect.element(page.getByRole('button', { name: 'Reconnect' })).toBeVisible();
	await page.getByRole('searchbox', { name: 'Search', exact: true }).fill('joy tv');
	await expect.element(page.getByTestId('connection-needs-reconnect')).not.toBeInTheDocument();
	await expect.element(page.getByRole('button', { name: 'Joy TV YouTube' })).toBeVisible();
});

it('says what happens to the posts that wait on the disconnected channels', async () => {
	renderPage([{}, { display_name: 'Joy Shop' }, { display_name: 'Joy Lab' }], {
		queued: [
			{ social_account_id: 'account-1', queued: 1 },
			{ social_account_id: 'account-2', queued: 3 },
			{ social_account_id: 'account-3', queued: 8 }
		]
	});
	const question = page.getByRole('alertdialog');
	await page.getByRole('checkbox', { name: 'Little Joy' }).click();
	await page.getByRole('toolbar').getByRole('button', { name: 'Disconnect' }).click();
	await expect.element(question).toHaveTextContent(m.postmovo_connections_disconnect_posts_one());
	await question.getByRole('button', { name: 'Cancel' }).click();
	await page.getByRole('checkbox', { name: 'Joy Shop' }).click();
	await page.getByRole('toolbar').getByRole('button', { name: 'Disconnect' }).click();
	await expect
		.element(question)
		.toHaveTextContent(m.postmovo_connections_disconnect_posts({ count: 4 }));
});

it('keeps the filters and the order in the address', async () => {
	address().search = '?platform=youtube';
	renderPage([
		{ display_name: 'Joy Shop' },
		{ display_name: 'Joy TV', platform: 'youtube' },
		{ display_name: 'A Channel', platform: 'youtube' }
	]);
	const names = () =>
		page
			.getByTestId('connection')
			.elements()
			.map((row) => row.querySelector('button:not([role])')?.textContent?.trim() ?? '');
	await expect.poll(names).toHaveLength(2);
	expect(names()[0]).toContain('Joy TV');
	await page.getByRole('button', { name: 'Channel', exact: true }).click();
	await expect.poll(() => address().search).toBe('?platform=youtube&sort=account');
	await expect.poll(() => names()[0]).toContain('A Channel');

	await page.getByTestId('connections-filter').click();
	await page.getByRole('menuitem', { name: 'Clear filters' }).click();
	await expect.poll(() => address().search).toBe('?sort=account');
	await expect.poll(names).toHaveLength(3);
});

it('lists the networks to connect below the channels until a filter narrows them', async () => {
	renderPage([{}, {}]);
	const instagram = page.getByTestId('provider-card-instagram');
	await expect.element(instagram).toHaveTextContent('2 connected');
	await expect.element(instagram).not.toHaveTextContent('Documents');
	const bluesky = page.getByTestId('provider-card-bluesky');
	await expect.element(bluesky).toHaveTextContent('Text, Images, Videos');
	await expect.element(bluesky).not.toHaveTextContent('connected');
	address().search = '?status=paused';
	await expect.element(bluesky).not.toBeInTheDocument();
});

it('offers a reconnect link where the network can sign in from one', async () => {
	const copied = vi.spyOn(navigator.clipboard, 'writeText').mockResolvedValue();
	const create = vi.spyOn(client, 'POST').mockResolvedValue({
		data: { url: 'https://app.example/connect/new' },
		response: new Response()
	});
	renderPage([
		{ platform: 'youtube', needs_reconnect: true },
		{ platform: 'bluesky', needs_reconnect: true },
		{ platform: 'youtube' }
	]);
	const more = page.getByRole('button', { name: 'More actions' });
	const item = page.getByRole('menuitem', { name: 'Copy reconnect link' });
	for (const row of [1, 2]) {
		await more.nth(row).click();
		await expect.element(page.getByRole('menuitem', { name: 'Disconnect' })).toBeVisible();
		await expect.element(item).not.toBeInTheDocument();
		await userEvent.keyboard('{Escape}');
	}
	await more.first().click();
	await item.click();
	await expect.poll(() => copied.mock.calls).toEqual([['https://app.example/connect/new']]);
	expect(create).toHaveBeenCalledExactlyOnceWith('/connect-links', {
		body: { workspace_id: 'workspace-connections', platforms: ['youtube'], expires_in_days: 7 }
	});
});
