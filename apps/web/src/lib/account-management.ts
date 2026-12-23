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
	onAccountsChanged: () => void;
	/** Called with the new account IDs when a connection finishes in place. */
	onConnected: (accountIDs: string[]) => void;
	/** PostMovo fork: starts connecting this platform at once, as a channel's Refresh connection. */
	startPlatform?: string;
}
