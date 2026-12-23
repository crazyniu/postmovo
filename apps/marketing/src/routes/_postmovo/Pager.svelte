<script lang="ts">
	import ChevronLeft from '@lucide/svelte/icons/chevron-left';
	import ChevronRight from '@lucide/svelte/icons/chevron-right';
	import { listPagePath, pageLinks, type ListPages } from './pages';

	// Links to the other pages of a long list. Every page is a link, so search engines and readers
	// without JavaScript reach all of them.
	let { pages, label }: { pages: ListPages; label: string } = $props();

	const links = $derived(pageLinks(pages.current, pages.total));
</script>

<nav class="pm-pager" aria-label={label}>
	{#if pages.current > 1}
		<a class="pm-pager-step" rel="prev" href={listPagePath(pages.path, pages.current - 1)}
			><ChevronLeft aria-hidden="true" /><span>Previous</span></a
		>
	{/if}
	<ol>
		{#each links as page, index (page ?? `gap-${index}`)}
			<li>
				{#if page === null}<span class="pm-pager-gap" aria-hidden="true">…</span>
				{:else}<a
						href={listPagePath(pages.path, page)}
						aria-label="Page {page}"
						aria-current={page === pages.current ? 'page' : undefined}>{page}</a
					>{/if}
			</li>
		{/each}
	</ol>
	{#if pages.current < pages.total}
		<a class="pm-pager-step" rel="next" href={listPagePath(pages.path, pages.current + 1)}
			><span>Next</span><ChevronRight aria-hidden="true" /></a
		>
	{/if}
</nav>

<style>
	.pm-pager {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: center;
		gap: 8px;
		margin-block-start: 48px;
	}
	.pm-pager ol {
		display: flex;
		gap: 4px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.pm-pager :is(a, .pm-pager-gap) {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		min-width: 44px;
		min-height: 44px;
		border-radius: 999px;
		color: var(--pm-muted);
		font-size: 15.5px;
		font-variant-numeric: tabular-nums;
		text-decoration: none;
	}
	.pm-pager a {
		transition:
			color 0.15s,
			background-color 0.15s;
	}
	.pm-pager a:hover {
		background: rgb(255 255 255 / 0.06);
		color: var(--pm-fg);
	}
	.pm-pager a:focus-visible {
		outline: 2px solid var(--pm-violet);
		outline-offset: 2px;
	}
	.pm-pager a[aria-current='page'] {
		background: #fff;
		color: #0a0f24;
		font-weight: 650;
	}
	.pm-pager .pm-pager-step {
		gap: 6px;
		padding-inline: 16px;
		border: 1px solid var(--pm-line-strong);
		color: var(--pm-fg);
		font-weight: 600;
	}
	.pm-pager-step :global(svg) {
		width: 18px;
		height: 18px;
	}
	/* On a phone the arrows say enough; seven numbers and two arrows have to fit in one row. */
	@media (max-width: 640px) {
		.pm-pager {
			flex-wrap: nowrap;
			gap: 2px;
		}
		.pm-pager ol {
			gap: 0;
		}
		.pm-pager :is(a, .pm-pager-gap) {
			min-width: 36px;
		}
		.pm-pager .pm-pager-step {
			padding-inline: 0;
			min-width: 44px;
		}
		/* The link stays 44px high for the finger; its white circle is as wide as the link. */
		.pm-pager a[aria-current='page'] {
			background: radial-gradient(circle closest-side, #fff 97%, transparent);
		}
		.pm-pager-step span {
			position: absolute;
			width: 1px;
			height: 1px;
			overflow: hidden;
			clip-path: inset(50%);
			white-space: nowrap;
		}
	}
</style>
