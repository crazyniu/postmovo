// PostMovo fork: who may open which Settings destination, shared by the
// Settings page and the Settings menu that replaces the app sidebar there.
import { createQuery } from '@tanstack/svelte-query';
import { ownsAnyOrganization, type SettingsAccess } from '#lib/settings-navigation.ts';
import { auth } from '#lib/stores/auth.ts';
import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
import { fromStore } from 'svelte/store';
import { featureVisibilityQueryOptions } from './shell.ts';

export function createSettingsAccess() {
	const user = fromStore(auth);
	// Hosted (Paddle) billing exists only on the cloud edition, which the
	// server marks in the page. Default to visible during SSR.
	const hostedBilling =
		typeof document === 'undefined' ||
		document.querySelector('meta[name="openpost-edition"]')?.getAttribute('content') === 'cloud';
	const visibility = createQuery(() => featureVisibilityQueryOptions());
	const current = $derived<SettingsAccess>({
		hiddenAreas: visibility.data?.hidden ?? undefined,
		instanceAdmin: Boolean(user.current.user?.is_admin),
		hostedBilling,
		workspace: workspaceCtx.currentWorkspace,
		workspaceLoading: workspaceCtx.loading,
		ownsAnyOrganization: ownsAnyOrganization(workspaceCtx.workspaces)
	});
	return {
		get current(): SettingsAccess {
			return current;
		}
	};
}
