import { afterEach, expect, it, vi } from 'vitest';
import { OpenPostQueryError } from '@openpost/query-catalog';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { Toaster } from '@openpost/ui/components/sonner';
import { queryClient } from '#lib/query/client.ts';
import { auth } from '#lib/stores/auth.ts';
import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
import { userProfileDefaults } from '#lib/test-fixtures/user-profile.ts';
import { clearPage, serve } from '../kit/page.test-support.ts';
import { watchWorkspaceAccess } from './access-watch.ts';

let stop = () => {};
afterEach(() => {
	stop();
	workspaceCtx.workspaces = [];
	clearPage();
});

const refused = (id: string, status: number) =>
	queryClient
		.fetchQuery({
			queryKey: ['test', id, status],
			queryFn: () => Promise.reject(new OpenPostQueryError('Refused', { status })),
			retry: false
		})
		.catch(() => undefined);

it('says that the open workspace is no longer theirs once the server refuses it', async () => {
	serve({});
	render(Toaster);
	const workspace = workspaceCtx.currentWorkspace!;
	workspaceCtx.workspaces = [workspace];
	auth.setUser({
		...userProfileDefaults,
		id: 'person',
		email: 'person@example.com',
		username: 'person',
		is_admin: false,
		is_managed: false,
		has_password: true,
		legal_acceptance_required: false,
		email_verified: true,
		created_at: workspace.created_at
	});
	const reload = vi.spyOn(workspaceCtx, 'loadWorkspaces').mockImplementation(async () => {
		workspaceCtx.workspaces = [];
		return undefined;
	});
	stop = watchWorkspaceAccess();
	await refused('another-workspace', 403);
	await refused(workspace.id, 500);
	expect(reload).not.toHaveBeenCalled();
	await refused(workspace.id, 403);
	await refused(workspace.id, 404);
	await expect.element(page.getByText('You no longer have access to Page test.')).toBeVisible();
	expect(reload).toHaveBeenCalledOnce();
});
