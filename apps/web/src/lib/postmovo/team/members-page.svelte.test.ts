import { afterEach, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { client } from '#lib/api/client.ts';
import { accepted, clearPage, renderPage, type Answers } from '../kit/page.test-support.ts';
import MembersPage from './members-page.svelte';
import '../../../routes/layout.css';

const member = (user_id: string, display_name: string, role: string) => ({
	user_id,
	display_name,
	email: `${user_id}@example.com`,
	role,
	status: 'active',
	created_at: '2026-12-01T00:00:00Z',
	updated_at: '2026-12-01T00:00:00Z'
});
const invitation = {
	id: 'invitation-1',
	workspace_id: 'workspace-1',
	email: 'client@example.com',
	role: 'viewer',
	status: 'sent',
	email_delivery_status: 'sent',
	created_at: '2026-12-01T00:00:00Z',
	expires_at: '2026-12-31T00:00:00Z'
};
const owner = member('ana', 'Ana Lima', 'admin');
const answers = (team: Answers) => ({
	'/workspaces/{id}/team': {
		can_manage: true,
		current_seats: 2,
		members: [owner, member('ben', 'Ben Ode', 'editor')],
		invitations: [invitation],
		...team
	},
	'/workspaces/{id}/plan': { enabled: false },
	'/workspaces/{id}/member-security': { members: [{ user_id: 'ana', two_factor: true }] }
});
const row = (name: string) => page.getByRole('row', { name: new RegExp(name) });

afterEach(clearPage);

it('removes the member it asked about and keeps the last admin', async () => {
	const remove = vi.spyOn(client, 'DELETE').mockResolvedValue(accepted());
	renderPage(MembersPage, answers({}));
	await expect.element(row('Ana Lima')).toBeVisible();
	await expect
		.element(row('Ana Lima').getByRole('button', { name: 'More actions' }))
		.not.toBeInTheDocument();
	await row('Ben Ode').getByRole('button', { name: 'More actions' }).click();
	await page.getByRole('menuitem', { name: 'Remove' }).click();
	await expect.element(page.getByText(/ben@example\.com will lose workspace access/)).toBeVisible();
	await page.getByRole('alertdialog').getByRole('button', { name: 'Remove' }).click();
	await expect.poll(() => remove.mock.calls.length).toBe(1);
	expect(remove).toHaveBeenCalledWith('/workspaces/{id}/members/{user_id}', {
		params: { path: { id: 'workspace-1', user_id: 'ben' } }
	});
});

it('invites the first teammate and shows the link that comes once', async () => {
	const invite = vi
		.spyOn(client, 'POST')
		.mockResolvedValue(accepted({ ...invitation, accept_url: 'https://app.example.com/invite/x' }));
	renderPage(MembersPage, answers({ members: [owner], invitations: [] }));
	await expect.element(page.getByText('Only you are here')).toBeVisible();
	await page.getByTestId('team-invite-open').click();
	const dialog = page.getByRole('dialog');
	await dialog.getByRole('textbox', { name: 'Email' }).fill('client@example.com');
	await dialog.getByRole('button', { name: 'Send invite' }).click();
	await expect.element(dialog.getByText('https://app.example.com/invite/x')).toBeVisible();
	expect(invite).toHaveBeenCalledWith('/workspaces/{id}/invitations', {
		params: { path: { id: 'workspace-1' } },
		body: { email: 'client@example.com', role: 'editor' }
	});
});

it('only lists the team to people who cannot manage it', async () => {
	renderPage(MembersPage, answers({ can_manage: false }), { role: 'editor' });
	await expect.element(row('client@example.com')).toBeVisible();
	await expect.element(page.getByTestId('team-invite-open')).not.toBeInTheDocument();
	await expect.element(page.getByRole('button', { name: 'More actions' })).not.toBeInTheDocument();
});
