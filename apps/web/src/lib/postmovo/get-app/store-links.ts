// PostMovo fork: where the phone app can be installed. A store without an address does not have the
// app yet: its phones keep the web, and /get-app says "coming soon". Filling in the address is all
// it takes to lead that kind of phone to the app.
export interface StoreLinks {
	readonly iphone: string;
	readonly android: string;
}

export const storeLinks: StoreLinks = {
	iphone: '',
	android: ''
};
