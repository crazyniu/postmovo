<script lang="ts">
	// PostMovo fork: what is paid for, what it costs and when it is charged.
	import { Skeleton } from '@openpost/ui/components/skeleton';

	interface Props {
		item: string;
		note: string;
		/** Empty while it is not known. */
		amount: string;
		loading: boolean;
		testId: string;
	}
	let { item, note, amount, loading, testId }: Props = $props();
</script>

<div class="grid gap-1 rounded-2xl border p-4">
	<div class="flex items-baseline justify-between gap-4">
		<span class="font-medium">{item}</span>
		{#if amount}
			<span class="text-2xl font-bold tabular-nums" data-testid="{testId}-cost">{amount}</span>
		{:else if loading}
			<Skeleton class="h-8 w-20" />
		{/if}
	</div>
	<p class="text-muted-foreground">{note}</p>
</div>
