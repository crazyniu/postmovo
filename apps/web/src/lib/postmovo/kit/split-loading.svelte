<script lang="ts">
	// The list of a split view while it is read.
	import { Skeleton } from '@openpost/ui/components/skeleton';
	import { m } from '#lib/paraglide/messages.js';

	let { rows = 4 }: { rows?: number } = $props();
</script>

<ul role="status" aria-label={m.common_loading()}>
	{#each Array.from({ length: rows }, (_, index) => index) as row (row)}
		<li data-slot="pane-row" aria-hidden="true">
			<Skeleton class="size-12 shrink-0" />
			<span class="flex min-w-0 flex-1 flex-col gap-2">
				<Skeleton class="h-4 w-full" />
				<Skeleton class="h-3 w-20" />
			</span>
		</li>
	{/each}
</ul>
