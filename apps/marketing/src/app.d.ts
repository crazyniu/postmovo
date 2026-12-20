import type { Messages } from './routes/_postmovo/i18n/messages/en/index';

// What the root layout loads for every page: its language and that language's texts.
declare global {
	namespace App {
		interface PageData {
			// Optional because a page's own load returns only its own data, and a page rendered
			// without the root load reads as English.
			locale?: string;
			messages?: Messages;
		}
	}
}

export {};
