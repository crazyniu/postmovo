<script lang="ts">
	// PostMovo fork: what Publish, Community, Insights and Settings › Channels
	// show while the workspace has no channel: the networks, and what the page
	// is for once one is connected.
	import { m } from '#lib/paraglide/messages.js';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import ConnectHere from './connect-here.svelte';

	let { text }: { text: string } = $props();
	const uid = $props.id();
	const canConnect = $derived(workspaceCtx.currentWorkspace?.can_connect === true);
</script>

<section
	class="mx-auto flex w-full max-w-5xl flex-col gap-6 py-4 md:py-8"
	aria-labelledby={`${uid}-title`}
	data-testid="first-channel"
>
	<div class="text-center">
		<h2 id={`${uid}-title`} class="text-lg font-semibold">
			{canConnect ? m.postmovo_first_channel_title() : m.postmovo_first_channel_none()}
		</h2>
		<p class="mt-1 text-sm text-muted-foreground">
			{canConnect ? text : m.postmovo_first_channel_ask()}
		</p>
	</div>
	{#if canConnect}<ConnectHere firstChannel />{/if}
</section>
