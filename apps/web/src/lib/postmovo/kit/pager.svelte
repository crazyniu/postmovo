<script lang="ts">
	// Under a list that comes in pages: which rows these are, and one page back
	// or on.
	import * as Pagination from '@openpost/ui/components/pagination';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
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
	<Pagination.Root
		aria-label={label}
		class="mx-0 items-center justify-between gap-3"
		count={total}
		perPage={size}
		bind:page={() => Math.floor(offset / size) + 1, (page) => onoffset((page - 1) * size)}
	>
		<p class="text-muted-foreground tabular-nums" aria-live="polite">
			{m.links_page_range({
				from: number.format(shown ? offset + 1 : 0),
				to: number.format(offset + shown),
				total: number.format(total)
			})}
		</p>
		<Pagination.Content>
			<Pagination.Item>
				<Pagination.PrevButton aria-label={m.common_previous()}>
					<ThemeIcon role="chevron-left" />{m.common_previous()}
				</Pagination.PrevButton>
			</Pagination.Item>
			<Pagination.Item>
				<Pagination.NextButton aria-label={m.common_next()}>
					{m.common_next()}<ThemeIcon role="chevron-right" />
				</Pagination.NextButton>
			</Pagination.Item>
		</Pagination.Content>
	</Pagination.Root>
{/if}
