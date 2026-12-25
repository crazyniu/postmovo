// PostMovo fork: the connect dialog opens from anywhere a channel is missing or
// has to sign in again. The app's frame holds the one copy.
import type { SocialAccount } from '#lib/api/client.ts';

let open = $state(false);
let account = $state.raw<SocialAccount>();

export const connectDialog = {
	get open() {
		return open;
	},
	set open(value: boolean) {
		open = value;
	},
	/** The account that signs in again; without one the dialog shows every network. */
	get account() {
		return account;
	},
	/** Connects another account. */
	show() {
		account = undefined;
		open = true;
	},
	/** Goes straight to the sign-in of this account. */
	reconnect(signedOut: SocialAccount) {
		account = signedOut;
		open = true;
	}
};
