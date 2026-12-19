<script lang="ts">
	// PostMovo fork: frames the composer like Buffer's Create Post dialog, with
	// a title bar and a close button back to Publish, or back to the page
	// underneath when it is open as a dialog. Leaving saves the draft through
	// the composer's own navigation guard.
	import type { Snippet } from 'svelte';
	import { Button } from '@openpost/ui/components/button';
	import * as Dialog from '@openpost/ui/components/dialog';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { composerModal } from './composer-modal.ts';

	let { title, children }: { title: string; children: Snippet } = $props();
	const modal = composerModal();
	const titleClass = 'min-w-0 flex-1 truncate text-base font-semibold';
	const closeClass = 'size-11 shrink-0 text-muted-foreground md:size-8';
</script>

<section
	aria-labelledby="composer-frame-title"
	class="flex min-h-0 flex-1 flex-col overflow-hidden bg-background"
	data-testid="composer-frame"
>
	<header class="flex shrink-0 items-center gap-3 border-b px-3 py-2 md:px-5 md:py-3">
		{#if modal}
			<Dialog.Title id="composer-frame-title" class={titleClass}>{title}</Dialog.Title>
			<Button
				onclick={modal.close}
				variant="ghost"
				size="icon"
				class={closeClass}
				aria-label={m.common_close()}
				data-testid="composer-frame-close"
			>
				<ThemeIcon role="close" class="size-4" />
			</Button>
		{:else}
			<h1 id="composer-frame-title" class={titleClass}>{title}</h1>
			<Button
				href={resolveAppPath('/publications')}
				variant="ghost"
				size="icon"
				class={closeClass}
				aria-label={m.common_close()}
				data-testid="composer-frame-close"
			>
				<ThemeIcon role="close" class="size-4" />
			</Button>
		{/if}
	</header>
	{@render children()}
</section>
