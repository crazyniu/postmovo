<script lang="ts">
	// The composer's title bar: the post's tags beside the title, then the save
	// mark, the "…" menu and Close. It stands in the drawer over a page, or on a
	// page of its own. Leaving saves the draft through the composer itself.
	import type { Snippet } from 'svelte';
	import { Button } from '@openpost/ui/components/button';
	import * as Drawer from '@openpost/ui/components/drawer';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { composerHeader } from './composer-header.svelte.ts';
	import { composerModal } from './composer-modal.ts';

	let { title, children }: { title: string; children: Snippet } = $props();
	const modal = composerModal();
</script>

{#snippet tools()}
	<div class="flex shrink-0 items-center gap-2">{@render composerHeader.actions?.()}</div>
{/snippet}

<section
	aria-label={title}
	class="relative flex min-h-0 flex-1 flex-col overflow-hidden bg-card"
	data-testid="composer-frame"
>
	{#if modal}
		<Drawer.Header {title} badge={composerHeader.leading} {tools} />
	{:else}
		<div data-slot="drawer-header">
			<div class="flex min-w-0 items-center gap-2">
				<h1 class="min-w-0 truncate font-medium">{title}</h1>
				<div class="min-w-0 flex-1">{@render composerHeader.leading?.()}</div>
				{@render tools()}
				<Button
					href={resolveAppPath('/publications')}
					variant="outline"
					size="icon-sm"
					aria-label={m.common_close()}
					data-testid="composer-frame-close"
				>
					<ThemeIcon role="close" class="size-4" />
				</Button>
			</div>
		</div>
	{/if}
	{@render children()}
</section>
