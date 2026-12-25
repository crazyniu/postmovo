import { get } from 'svelte/store';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { z } from 'zod';
import { client, type User } from '#lib/api/client.ts';
import { auth } from '#lib/stores/auth.ts';
import { userProfileDefaults } from '#lib/test-fixtures/user-profile.ts';
import { accepted, clearPage, renderPage } from '../kit/page.test-support.ts';
import ProfilePanel from './profile-panel.svelte';
import '../../../routes/layout.css';

const person = (id: string): User => ({
	...userProfileDefaults,
	id,
	email: `${id}@example.com`,
	email_verified: true,
	display_name: `${id} before`,
	username: id,
	is_admin: false,
	is_managed: false,
	legal_acceptance_required: false,
	has_password: true,
	created_at: '2026-12-01T00:00:00Z'
});
const answers = {
	'/auth/security': {
		passkeys: [],
		passkeys_enabled: true,
		totp_enabled: false,
		user: person('ana')
	},
	'/auth/oidc/identities': [],
	'/auth/oidc/link-providers': []
};
const sent = z.object({
	body: z.object({ display_name: z.string(), username: z.string() }).partial()
});

/** A server that stores each change as it comes in, and answers when the test lets it. */
function heldServer() {
	const stored = person('ana');
	const waiting: (() => void)[] = [];
	const patch = vi.spyOn(client, 'PATCH').mockImplementation((_url, options) => {
		const answer = accepted({ ...Object.assign(stored, sent.parse(options).body) });
		return new Promise((resolve) => waiting.push(() => resolve(answer)));
	});
	return { stored, waiting, patch };
}

async function change(label: string, text: string) {
	const field = page.getByLabelText(label, { exact: true });
	await field.fill(text);
	const form = page.elementLocator(field.element().closest('form') ?? document.body);
	await form.getByRole('button', { name: 'Save', exact: true }).click();
}

beforeEach(() => auth.setUser(person('ana')));
afterEach(() => {
	clearPage();
	auth.setUser(null);
});

it.each([
	['first', [0, 1]],
	['last', [1, 0]]
])('keeps both names when the first one saved is answered %s', async (_when, order) => {
	const { stored, waiting, patch } = heldServer();
	renderPage(ProfilePanel, answers);

	await change('Name', 'Ana Prado');
	await change('Username', 'anaprado');
	await expect.poll(() => waiting.length).toBe(2);
	for (const index of order) waiting[index]();

	await expect.element(page.getByRole('button', { name: 'Saving…' })).not.toBeInTheDocument();
	expect(patch.mock.calls).toEqual([
		['/auth/profile', { body: { display_name: 'Ana Prado' } }],
		['/auth/profile', { body: { username: 'anaprado' } }]
	]);
	const both = { display_name: 'Ana Prado', username: 'anaprado' };
	expect(stored).toMatchObject(both);
	expect(get(auth).user).toMatchObject(both);
});

it('leaves the next person as they are when the answer comes after a change of account', async () => {
	const { waiting } = heldServer();
	renderPage(ProfilePanel, answers);

	await change('Name', 'Ana Prado');
	await expect.poll(() => waiting.length).toBe(1);
	auth.setUser(person('ben'));
	waiting[0]();

	await expect.element(page.getByRole('button', { name: 'Saving…' })).not.toBeInTheDocument();
	expect(get(auth).user).toEqual(person('ben'));
});
