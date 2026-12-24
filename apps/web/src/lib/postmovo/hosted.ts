/**
 * Whether this is the hosted PostMovo. Any other address is a server of
 * somebody's own, without our support mailbox and our phone app. Plans say the
 * rest (`plan.enabled`); this is for what sign-in and the API cannot tell yet.
 */
export function isHostedApp(host: string | undefined = globalThis.location?.hostname): boolean {
	return host === 'app.postmovo.com';
}
