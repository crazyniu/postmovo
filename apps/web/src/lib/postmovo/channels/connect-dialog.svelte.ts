// PostMovo fork: the connect dialog opens from anywhere a channel is missing or
// has to sign in again. The app's frame holds the one copy.
let open = $state(false);
let platform = $state('');

export const connectDialog = {
	get open() {
		return open;
	},
	set open(value: boolean) {
		open = value;
	},
	/** The network it signs in to at once; empty shows all of them. */
	get platform() {
		return platform;
	},
	show(network = '') {
		platform = network;
		open = true;
	}
};
