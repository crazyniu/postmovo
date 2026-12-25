import { afterEach, expect, test, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
import Fixture from './workspace-menu-items.fixture.svelte';

afterEach(() => {
	vi.restoreAllMocks();
	workspaceCtx.reset();
});

test('says why a workspace is closed and does not open it', async () => {
	const open = vi.spyOn(workspaceCtx, 'setWorkspace');
	workspaceCtx.pausedWorkspaces = [{ id: 'team', name: 'Team', avatar_url: '' }];
	await render(Fixture);

	const team = page.getByRole('menuitem', { name: 'Team' });
	await expect.element(team).toHaveTextContent('Paused');
	await expect.element(team).toHaveAttribute('aria-disabled', 'true');
	await expect.element(team).toHaveAccessibleDescription(/covers fewer people.+Nothing is deleted/);
	await team.click({ force: true });
	expect(open).not.toHaveBeenCalled();
});
