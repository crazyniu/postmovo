<script lang="ts">
	// Under a list that comes in pages: which rows these are, and one page back
	// or on.
	import { Button } from '@openpost/ui/components/button';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';

	let {
		label,
		offset,
		size,
		shown,
		total,
		onoffset
	}: {
		/** What the pages belong to, for screen readers. */
		label: string;
		/** How many rows stand before this page. */
		offset: number;
		/** How many rows a page holds. */
		size: number;
		/** How many this one holds. */
		shown: number;
		total: number;
		onoffset: (offset: number) => void;
	} = $props();

	const number = new Intl.NumberFormat(getLocaleTag());
</script>

{#if total > size || offset > 0}
	<nav class="flex items-center justify-between gap-3" aria-label={label}>
		<p class="text-muted-foreground tabular-nums" aria-live="polite">
			{m.links_page_range({
				from: number.format(shown ? offset + 1 : 0),
				to: number.format(offset + shown),
				total: number.format(total)
			})}
		</p>
		<div class="flex gap-2">
			<Button
				variant="outline"
				disabled={offset === 0}
				onclick={() => onoffset(Math.max(0, offset - size))}>{m.common_previous()}</Button
			>
			<Button
				variant="outline"
				disabled={offset + shown >= total}
				onclick={() => onoffset(offset + size)}>{m.common_next()}</Button
			>
		</div>
	</nav>
{/if}
