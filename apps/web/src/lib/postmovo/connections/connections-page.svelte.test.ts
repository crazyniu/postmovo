import { QueryClientProvider } from '@tanstack/svelte-query';
import { afterEach, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { client, type SocialAccount, type Workspace } from '#lib/api/client.ts';
import { queryClient } from '#lib/query/client.ts';
import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
import ConnectionsPage from './connections-page.svelte';
import '../../../routes/layout.css';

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
	workspaceCtx.currentWorkspace = null;
	vi.restoreAllMocks();
	queryClient.clear();
});

function renderPage(
	accounts: Partial<SocialAccount>[],
	{ access = {}, conflictOn = '' }: { access?: Partial<Workspace>; conflictOn?: string } = {}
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
	vi.spyOn(client, 'GET').mockImplementation(async (url) => ({
		data: url === '/accounts' ? list : url === '/social-sets' ? [] : { items: [] },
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
	await page.getByRole('searchbox', { name: 'Search' }).fill('joy tv');
	await expect.element(page.getByTestId('connection-needs-reconnect')).not.toBeInTheDocument();
	await expect.element(page.getByRole('button', { name: 'Joy TV YouTube' })).toBeVisible();
});
