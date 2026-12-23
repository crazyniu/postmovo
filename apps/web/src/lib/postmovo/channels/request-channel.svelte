<script lang="ts">
	// "Don't see your network?" line under the connect list: it writes to support.
	import { m } from '#lib/paraglide/messages.js';
	import { SUPPORT_URL } from '#lib/postmovo/support.ts';

	const href = `${SUPPORT_URL}?subject=${encodeURIComponent(m.postmovo_request_channel())}`;
</script>

<p
	class="flex flex-wrap items-center gap-x-2 border-t pt-3 text-sm"
	data-testid="request-channel-line"
>
	<span class="text-muted-foreground">{m.postmovo_request_channel_missing()}</span>
	<a
		{href}
		class="rounded-sm font-semibold text-primary hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
		>{m.postmovo_request_channel()}</a
	>
</p>
