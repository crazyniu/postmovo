<script lang="ts" module>
	/** The banner's height, which the frame below it gives up. */
	export const reconnectBannerHeight = '2.75rem';
</script>

<script lang="ts">
	// PostMovo fork: the strip above the whole app while a channel has lost its
	// sign-in. Closing it holds until another channel breaks or the app reloads.
	import { goto } from '$app/navigation';
	import { TriangleAlert, X } from '@lucide/svelte';
	import { Button } from '@openpost/ui/components/button';
	import { createQuery } from '@tanstack/svelte-query';
	import { workspaceAccountsQueryOptions } from '@openpost/query-catalog';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { queryAPI } from '#lib/query/api.ts';
	import { getPlatformName } from '#lib/utils.ts';
	import { connectDialog } from '../channels/connect-dialog.svelte.ts';
	import { channelNeedsReconnect } from '../shell.ts';

	let { workspaceId, shown = $bindable(false) }: { workspaceId: string; shown?: boolean } =
		$props();

	const accounts = createQuery(() => ({
		...workspaceAccountsQueryOptions(queryAPI, workspaceId),
		enabled: Boolean(workspaceId)
	}));
	let dismissed = $state.raw<ReadonlySet<string>>(new Set());
	const broken = $derived((accounts.data ?? []).filter(channelNeedsReconnect));
	const visible = $derived(broken.some((channel) => !dismissed.has(channel.id)));
	$effect.pre(() => {
		shown = visible;
	});

	function reconnect() {
		if (broken.length === 1) connectDialog.show(broken[0].platform);
		else void goto(resolveAppPath('/connections'));
	}
</script>

{#if visible}
	<div
		role="status"
		class="hidden shrink-0 items-center gap-2 bg-destructive/15 px-3 text-sm text-foreground md:flex"
		style:height={reconnectBannerHeight}
		data-testid="reconnect-banner"
	>
		<TriangleAlert class="size-4 shrink-0 text-destructive" aria-hidden="true" />
		<p class="min-w-0 flex-1 truncate">
			{broken.length === 1
				? m.postmovo_publish_reconnect_banner({
						channel:
							broken[0].alias || broken[0].account_username || getPlatformName(broken[0].platform)
					})
				: m.postmovo_frame_reconnect_many({ count: broken.length })}
		</p>
		<Button variant="outline" size="sm" onclick={reconnect}
			>{m.video_editor_gate_reconnect_cta()}</Button
		>
		<Button
			variant="ghost"
			size="icon-sm"
			aria-label={m.common_dismiss()}
			onclick={() => (dismissed = new Set(broken.map((channel) => channel.id)))}
		>
			<X class="size-4" aria-hidden="true" />
		</Button>
	</div>
{/if}
