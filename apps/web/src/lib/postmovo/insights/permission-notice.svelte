<script lang="ts">
	// Names the channels whose numbers are missing because PostMovo was not
	// allowed to read them, and connects them again.
	import { Button } from '@openpost/ui/components/button';
	import type { SocialAccount } from '#lib/api/client.ts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { commaList } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { socialAccountName } from '#lib/utils.ts';
	import { connectDialog } from '../channels/connect-dialog.svelte.ts';

	let { channels }: { channels: readonly SocialAccount[] } = $props();
	const [first, ...others] = $derived(channels);
</script>

{#if first}
	<InlineNotice
		tone="warning"
		message={m.postmovo_analytics_no_permission({
			channels: commaList(channels.map(socialAccountName))
		})}
	>
		{#snippet actions()}
			<Button
				variant="outline"
				href={others.length ? resolveAppPath('/connections') : undefined}
				onclick={others.length ? undefined : () => connectDialog.reconnect(first)}
				data-testid="insights-reconnect">{m.video_editor_gate_reconnect_cta()}</Button
			>
		{/snippet}
	</InlineNotice>
{/if}
