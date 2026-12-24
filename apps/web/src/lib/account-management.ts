import type { Workspace } from '#lib/api/client.ts';

export type AccountManagementFeedback = {
	message: string;
	retry?: () => void;
	tone: 'error' | 'success' | 'warning' | 'info';
};
export type AccountManagementLinks = {
	billingHref: string;
	mastodonCallbackHref: string;
	pixelfedCallbackHref: string;
};
export type CompatOAuthProvider = 'mastodon' | 'pixelfed';
export type AccountManagementContinuation =
	| {
			kind: 'external-oauth';
			url: string;
			workspaceID: string;
			fediverse?: { provider: CompatOAuthProvider; serverName?: string; instanceURL?: string };
	  }
	| {
			kind: 'fediverse-code';
			href: string;
			workspaceID: string;
			fediverse: { provider: CompatOAuthProvider; serverName?: string; instanceURL?: string };
	  };

export interface AccountManagementProps {
	workspace: Workspace | null;
	links: AccountManagementLinks;
	onContinue: (continuation: AccountManagementContinuation) => void;
	/**
	 * Called with the new account IDs when a connection finishes in place; also
	 * when the new channel already replaced the page part that connected it.
	 */
	onConnected: (accountIDs: string[]) => void;
	/** PostMovo fork: the workspace has no channel yet, so the networks are fewer and calmer. */
	firstChannel?: boolean;
	/** PostMovo fork: starts connecting this platform at once, as a channel's Refresh connection. */
	startPlatform?: string;
}
