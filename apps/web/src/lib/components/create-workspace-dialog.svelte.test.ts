import { afterEach, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { client } from '#lib/api/client.ts';
import { planDialog } from '#lib/postmovo/billing/plan-dialog-state.svelte.ts';
import { auth } from '#lib/stores/auth.ts';
import { userProfileDefaults } from '#lib/test-fixtures/user-profile.ts';
import CreateWorkspaceDialog from './create-workspace-dialog.svelte';

afterEach(() => {
	planDialog.open = false;
	vi.restoreAllMocks();
});

it('opens the plans when the plan holds no further workspace', async () => {
	auth.setUser({
		...userProfileDefaults,
		id: 'owner',
		email: 'owner@example.com',
		username: 'owner',
		is_admin: false,
		is_managed: false,
		has_password: true,
		legal_acceptance_required: false,
		email_verified: true,
		created_at: '2026-12-01T10:00:00Z'
	});
	const detail = 'More than one workspace comes with Team and Agency.';
	vi.spyOn(client, 'POST').mockResolvedValue({
		error: { status: 402, detail },
		response: new Response(null, { status: 402 })
	});
	render(CreateWorkspaceDialog, { open: true });

	await page.getByRole('textbox').fill('Second shop');
	await page.getByRole('button', { name: 'Create workspace' }).click();
	await expect.element(page.getByText(detail)).toBeVisible();
	expect(planDialog.open).toBe(true);
});
