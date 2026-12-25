// PostMovo fork: the connect dialog opens from anywhere a channel is missing or
// has to sign in again. The app's frame holds the one copy.
import type { SocialAccount } from '#lib/api/client.ts';

let open = $state(false);
let account = $state.raw<SocialAccount>();
let network = $state('');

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
	/** The network whose sign-in opens at once; empty shows every network first. */
	get network() {
		return network;
	},
	/** Connects another account, on this network when one is named. */
	show(platform = '') {
		account = undefined;
		network = platform;
		open = true;
	},
	/** Goes straight to the sign-in of this account. */
	reconnect(signedOut: SocialAccount) {
		account = signedOut;
		network = '';
		open = true;
	}
};
