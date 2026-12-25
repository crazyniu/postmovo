import type { SocialAccount, Workspace } from '#lib/api/client.ts';

export type AccountManagementFeedback = {
	message: string;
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
	/** What the list of networks says about each besides its name. */
	factsOf?: (platform: string) => { connected: number; posts: readonly string[] };
	/** PostMovo fork: signs this account in again; its network is then the only one here. */
	reconnecting?: SocialAccount;
	/** PostMovo fork: the network whose sign-in opens at once, over the others. */
	starting?: string;
	/** PostMovo fork: that sign-in was closed before it finished. */
	onCancel?: () => void;
}
