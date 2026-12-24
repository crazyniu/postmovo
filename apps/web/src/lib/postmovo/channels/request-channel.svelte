<script lang="ts">
	// "Don't see your network?" line under the connect list: it writes to support.
	// On a server of one's own a network is missing until its app keys are set.
	import { m } from '#lib/paraglide/messages.js';
	import { isHostedApp } from '#lib/postmovo/hosted.ts';
	import { SUPPORT_URL } from '#lib/postmovo/support.ts';

	const hosted = isHostedApp();
	const href = hosted
		? `${SUPPORT_URL}?subject=${encodeURIComponent(m.postmovo_request_channel())}`
		: 'https://postmovo.com/docs/self-hosting/channels';
</script>

<p
	class="flex flex-wrap items-center gap-x-2 border-t pt-3 text-sm"
	data-testid="request-channel-line"
>
	<span class="text-muted-foreground">{m.postmovo_request_channel_missing()}</span>
	<a
		{href}
		target={hosted ? undefined : '_blank'}
		rel={hosted ? undefined : 'noreferrer'}
		class="rounded-sm font-semibold text-primary hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
		>{hosted ? m.postmovo_request_channel() : m.postmovo_add_app_keys()}</a
	>
</p>
