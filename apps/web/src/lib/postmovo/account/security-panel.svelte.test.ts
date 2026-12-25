import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { get } from 'svelte/store';
import { client, type User } from '#lib/api/client.ts';
import { auth } from '#lib/stores/auth.ts';
import { accepted, clearPage, renderPage, type Answers } from '../kit/page.test-support.ts';
import SecurityPanel from './security-panel.svelte';
import ProfilePanel from './profile-panel.svelte';
import '../../../routes/layout.css';

const user = {
	id: 'ana',
	email: 'ana@example.com',
	email_verified: true,
	display_name: 'Ana Lima',
	username: 'ana',
	avatar_url: '',
	composer_experience: 'unified',
	is_admin: false,
	is_managed: false,
	legal_acceptance_required: false,
	has_password: true,
	password_usable: true,
	created_at: '2026-12-01T00:00:00Z'
} satisfies User;
const status = { passkeys: [], passkeys_enabled: true, totp_enabled: false, user };
const session = (id: string, current: boolean) => ({
	id,
	current,
	user_agent: 'Mozilla/5.0 (Macintosh) Chrome/143.0',
	ip_address: '203.0.113.4',
	created_at: '2026-12-01T00:00:00Z',
	expires_at: '2027-12-01T00:00:00Z',
	last_used_at: '2026-12-20T00:00:00Z'
});
const answers = {
	'/auth/security': status,
	'/auth/oidc/identities': [],
	'/auth/sessions': [session('this', true), session('phone', false), session('office', false)]
};
const dialogButton = (name: string) =>
	page.getByRole('dialog').getByRole('button', { name, exact: true });

beforeEach(() => auth.setUser(user));
afterEach(() => {
	clearPage();
	auth.setUser(null);
});

it('turns two-step sign-in on only after the recovery codes are saved', async () => {
	const given = new Map<string, Answers>([
		[
			'/auth/security/totp/setup',
			{ challenge_id: 'first', manual_entry_key: 'KEY', qr_code_data_url: 'data:image/gif;base64,' }
		],
		[
			'/auth/security/totp/confirm',
			{ challenge_id: 'second', recovery_codes: ['aaaa-1111', 'bbbb-2222'] }
		],
		['/auth/security/totp/enable', { ...status, totp_enabled: true }]
	]);
	const post = vi.spyOn(client, 'POST').mockImplementation(async (url) => accepted(given.get(url)));
	renderPage(SecurityPanel, answers);

	await page.getByRole('button', { name: 'Set up' }).click();
	await page.getByLabelText('Current password').fill('correct horse');
	await dialogButton('Continue').click();
	await page.getByLabelText('Enter the 6-digit code from your app').fill('123456');
	await page.getByTestId('authenticator-dialog').getByRole('button', { name: 'Continue' }).click();

	await expect.element(page.getByText('bbbb-2222')).toBeVisible();
	await userEvent.keyboard('{Escape}');
	await expect.element(dialogButton('Enable authenticator app')).toBeDisabled();
	await page.getByRole('checkbox').click();
	await dialogButton('Enable authenticator app').click();

	await expect.element(page.getByRole('button', { name: 'Turn off' })).toBeVisible();
	expect(post.mock.calls).toEqual([
		[
			'/auth/security/totp/setup',
			{ body: { current_password: 'correct horse', reauth_grant: undefined } }
		],
		['/auth/security/totp/confirm', { body: { challenge_id: 'first', code: '123456' } }],
		['/auth/security/totp/enable', { body: { challenge_id: 'second', recovery_codes_saved: true } }]
	]);
});

it('ends this session last when signing out everywhere', async () => {
	const end = vi.spyOn(client, 'DELETE').mockResolvedValue(accepted());
	const leave = vi.spyOn(auth, 'clearLocal').mockImplementation(() => undefined);
	renderPage(SecurityPanel, answers);

	await page.getByTestId('sign-out-everywhere').click();
	await page
		.getByRole('alertdialog')
		.getByRole('button', { name: 'Sign out everywhere', exact: true })
		.click();

	await expect.poll(() => leave.mock.calls.length).toBe(1);
	expect(end).toHaveBeenCalledTimes(3);
	expect(end).toHaveBeenLastCalledWith('/auth/sessions/{session_id}', {
		params: { path: { session_id: 'this' } }
	});
});

it('keeps both profile fields when independent saves finish in reverse response order', async () => {
	const stored = { ...user };
	const finish: (() => void)[] = [];
	const patch = vi.spyOn(client, 'PATCH').mockImplementation(async (_url, options) => {
		const change = options?.body;
		if (change && typeof change === 'object') {
			if ('display_name' in change && typeof change.display_name === 'string')
				stored.display_name = change.display_name;
			if ('username' in change && typeof change.username === 'string')
				stored.username = change.username;
		}
		const result = accepted({ ...stored });
		return new Promise((resolve) => finish.push(() => resolve(result)));
	});
	renderPage(ProfilePanel, answers);
	await page.getByLabelText('Name', { exact: true }).fill('New Name');
	await page.getByLabelText('Username', { exact: true }).fill('new_name');
	await page.getByRole('button', { name: 'Save', exact: true }).first().click();
	await page.getByRole('button', { name: 'Save', exact: true }).click();
	await expect.poll(() => finish.length).toBe(2);
	finish[1]();
	await expect.poll(() => get(auth).user?.username).toBe('new_name');
	finish[0]();
	await expect.poll(() => patch.mock.calls.map(([, options]) => options?.body)).toEqual([
		{ display_name: 'New Name' },
		{ username: 'new_name' }
	]);
	await expect.poll(() => get(auth).user).toMatchObject({
		display_name: 'New Name',
		username: 'new_name'
	});
	await expect.element(page.getByLabelText('Name', { exact: true })).toHaveValue('New Name');
	await expect.element(page.getByLabelText('Username', { exact: true })).toHaveValue('new_name');
});
