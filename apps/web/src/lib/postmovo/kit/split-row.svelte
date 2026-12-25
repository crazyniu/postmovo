<script lang="ts">
	// One entry of a split view's list; the open one is marked.
	import type { Snippet } from 'svelte';
	import { Badge } from '@openpost/ui/components/badge';

	let {
		title,
		detail = '',
		count = 0,
		countLabel = '',
		open,
		onopen,
		lead,
		testId
	}: {
		title: string;
		/** A quiet line under the title. */
		detail?: string;
		/** What waits in it; nothing is shown for none. */
		count?: number;
		countLabel?: string;
		open: boolean;
		onopen: () => void;
		/** Its picture. */
		lead: Snippet;
		testId?: string;
	} = $props();
</script>

<li>
	<button
		type="button"
		data-slot="pane-row"
		aria-current={open ? 'true' : undefined}
		onclick={onopen}
		data-testid={testId}
	>
		{@render lead()}
		<span class="min-w-0 flex-1">
			<span dir="auto" class="line-clamp-2">{title}</span>
			{#if detail}<span class="block truncate text-muted-foreground">{detail}</span>{/if}
		</span>
		{#if count > 0}
			<Badge variant="info" title={countLabel} aria-label={countLabel}>{count}</Badge>
		{/if}
	</button>
</li>
