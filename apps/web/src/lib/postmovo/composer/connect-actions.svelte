<script lang="ts">
	// PostMovo fork: the composer's footer while the workspace has no channel. A
	// post can be written and kept; sending it starts with connecting one.
	import type { Snippet } from 'svelte';
	import { goto } from '$app/navigation';
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { m } from '#lib/paraglide/messages.js';

	type Props = {
		saveIndicator: Snippet;
		// Whether there is something to keep.
		canSave: boolean;
		busy: boolean;
		// Absent for somebody who may not connect channels.
		onConnect?: () => void;
		// Absent until the post is stored.
		onDelete?: (event: MouseEvent) => void;
	};
	let { saveIndicator, canSave, busy, onConnect, onDelete }: Props = $props();

	const actionClass = 'h-11 px-4 max-sm:flex-1 md:h-8';
</script>

<div
	class="flex w-full min-w-0 flex-wrap items-center gap-2 md:gap-3"
	data-testid="composer-connect-actions"
>
	<div class="flex min-w-0 flex-1 items-center gap-2 max-sm:basis-full">
		<p class="min-w-0 flex-1 text-sm text-muted-foreground">
			{onConnect ? m.postmovo_composer_no_channel() : m.postmovo_first_channel_ask()}
		</p>
		{@render saveIndicator()}
	</div>
	{#if onDelete}
		<Button
			type="button"
			variant="ghost"
			size="icon"
			class="size-11 shrink-0 text-muted-foreground md:size-8"
			disabled={busy}
			onclick={onDelete}
			aria-label={m.common_delete()}
			data-testid="composer-delete"
		>
			<ThemeIcon role="delete" class="size-4" />
		</Button>
	{/if}
	<!-- Leaving the composer saves the draft first. -->
	<Button
		type="button"
		variant="outline"
		size="sm"
		class={actionClass}
		disabled={busy || !canSave}
		onclick={() => void goto(resolveAppPath('/publications?tab=drafts'))}
		data-testid="composer-save-draft"
	>
		{m.common_save_draft()}
	</Button>
	{#if onConnect}
		<Button
			type="button"
			variant="focal"
			size="sm"
			class={actionClass}
			onclick={onConnect}
			data-testid="composer-connect-channel"
		>
			{m.postmovo_sidebar_connect_channel()}
		</Button>
	{/if}
</div>
