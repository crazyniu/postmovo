import { QueryClientProvider } from '@tanstack/svelte-query';
import { afterEach, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { client, type SocialAccount, type Workspace } from '#lib/api/client.ts';
import { queryClient } from '#lib/query/client.ts';
import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
import ChannelsPanel from './channels-panel.svelte';
import '../../../routes/layout.css';

const workspace = {
	id: 'workspace-channels',
	name: 'Channels test',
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

function renderPanel(fields: Partial<SocialAccount>, access: Partial<Workspace> = {}) {
	const channel = {
		id: 'ch-1',
		platform: 'instagram',
		is_active: true,
		account_username: 'littlejoy',
		grant_destination_count: 1,
		...fields
	};
	vi.spyOn(client, 'GET').mockImplementation(async (url) => ({
		data: url === '/accounts' ? [channel] : { items: [] },
		response: new Response()
	}));
	const remove = vi
		.spyOn(client, 'DELETE')
		.mockResolvedValue({ data: undefined, response: new Response(null, { status: 204 }) });
	workspaceCtx.currentWorkspace = { ...workspace, ...access };
	render(
		ChannelsPanel,
		{},
		{ wrapper: QueryClientProvider, wrapperProps: { client: queryClient } }
	);
	return remove;
}

it.each([
	['a Zernio channel', { publishing_backend: 'zernio' }, '/accounts/{account_id}'],
	['a channel that shares its sign-in', { grant_destination_count: 2 }, '/accounts/{account_id}'],
	['a channel with its own sign-in', {}, '/accounts/{account_id}/grant']
] as const)('disconnects %s through the operation that accepts it', async (_name, fields, path) => {
	const remove = renderPanel(fields);
	await page.getByRole('button', { name: 'More actions' }).click();
	await page.getByRole('menuitem', { name: 'Disconnect' }).click();
	await page.getByRole('dialog').getByRole('button', { name: 'Disconnect' }).click();
	await expect.poll(() => remove.mock.calls.length).toBe(1);
	expect(remove).toHaveBeenCalledWith(path, { params: { path: { account_id: 'ch-1' } } });
});

it.each([
	['an editor a Zernio channel', { publishing_backend: 'zernio' }, 'editor', true],
	['an approver any channel', {}, 'approver', false]
] as const)('does not offer %s to disconnect', async (_name, fields, role, canEdit) => {
	renderPanel(fields, { role, can_edit: canEdit });
	await page.getByRole('button', { name: 'More actions' }).click();
	await expect.element(page.getByRole('menuitem', { name: 'Pause queue' })).toBeVisible();
	await expect.element(page.getByRole('menuitem', { name: 'Disconnect' })).not.toBeInTheDocument();
});
