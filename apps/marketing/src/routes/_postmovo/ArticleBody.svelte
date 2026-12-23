<script lang="ts">
	import Lightbulb from '@lucide/svelte/icons/lightbulb';
	import { headingId, type Block, type Rich } from './content/blocks';

	let { blocks }: { blocks: readonly Block[] } = $props();

	const external = (href: string) =>
		/^https?:\/\//u.test(href) && !href.startsWith('https://postmovo.com');
</script>

{#snippet rich(parts: Rich)}{#each parts as part, index (index)}{#if part.href}<a
				href={part.href}
				rel={external(part.href) ? 'noopener' : undefined}
				class:pm-strong={part.strong}
				class:pm-em={part.em}
				>{#if part.code}<code>{part.text}</code>{:else}{part.text}{/if}</a
			>{:else if part.code}<code>{part.text}</code>{:else if part.strong && part.em}<strong
				><em>{part.text}</em></strong
			>{:else if part.strong}<strong>{part.text}</strong>{:else if part.em}<em>{part.text}</em
			>{:else}{part.text}{/if}{/each}{/snippet}

<div class="pm-prose">
	{#each blocks as block, index (index)}
		{#if 'h2' in block}
			<h2 id={headingId(block.h2)}>{@render rich(block.h2)}</h2>
		{:else if 'h3' in block}
			<h3>{@render rich(block.h3)}</h3>
		{:else if 'p' in block}
			<p>{@render rich(block.p)}</p>
		{:else if 'ul' in block}
			<ul>
				{#each block.ul as item, itemIndex (itemIndex)}<li>{@render rich(item)}</li>{/each}
			</ul>
		{:else if 'ol' in block}
			<ol>
				{#each block.ol as item, itemIndex (itemIndex)}<li>{@render rich(item)}</li>{/each}
			</ol>
		{:else if 'code' in block}
			<!-- Long lines scroll sideways, so the keyboard has to reach the box. -->
			<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
			<pre tabindex="0"><code>{block.code}</code></pre>
		{:else if 'quote' in block}
			<blockquote>{@render rich(block.quote)}</blockquote>
		{:else if 'tip' in block}
			<aside class="pm-tip">
				<Lightbulb aria-hidden="true" />
				<p>{@render rich(block.tip)}</p>
			</aside>
		{:else if 'table' in block}
			<!-- A wide table scrolls sideways on a phone, so the keyboard has to reach the box. -->
			<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
			<div class="pm-table" tabindex="0">
				<table>
					<thead>
						<tr>
							{#each block.table.head as cell, cellIndex (cellIndex)}
								<th scope="col">{@render rich(cell)}</th>
							{/each}
						</tr>
					</thead>
					<tbody>
						{#each block.table.rows as row, rowIndex (rowIndex)}
							<tr>
								{#each row as cell, cellIndex (cellIndex)}
									{#if cellIndex === 0}<th scope="row">{@render rich(cell)}</th>
									{:else}<td>{@render rich(cell)}</td>{/if}
								{/each}
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		{:else if 'image' in block}
			<img class="pm-art-img" src={block.image} alt={block.alt} loading="lazy" />
		{/if}
	{/each}
</div>

<style>
	.pm-prose a {
		color: #c4a1ff;
		text-decoration: underline;
		text-underline-offset: 3px;
	}
	.pm-prose strong,
	.pm-strong {
		color: var(--pm-fg);
		font-weight: 700;
	}
	.pm-em {
		font-style: italic;
	}
	.pm-art-img {
		display: block;
		width: 100%;
		height: auto;
		border-radius: 14px;
	}
	.pm-table {
		overflow-x: auto;
		border: 1px solid var(--pm-line);
		border-radius: 14px;
		/* Fades the right edge while columns are hidden there. A table that fits has no scroll
		   timeline, and browsers without one jump to the end state, so both show no fade. */
		animation: pm-table-more linear both;
		animation-timeline: scroll(self inline);
	}
	@keyframes pm-table-more {
		0%,
		90% {
			mask-image: linear-gradient(to right, #000 calc(100% - 56px), transparent);
		}
		100% {
			mask-image: none;
		}
	}
	.pm-table table {
		width: 100%;
		border-collapse: collapse;
		font-size: 15px;
		line-height: 1.5;
	}
	.pm-table :is(th, td) {
		padding: 11px 14px;
		text-align: start;
		vertical-align: top;
		min-width: 114px;
		overflow-wrap: break-word;
	}
	.pm-table thead th {
		background: rgb(255 255 255 / 0.05);
		color: var(--pm-fg);
		font-weight: 700;
	}
	.pm-table tbody tr {
		border-top: 1px solid var(--pm-line);
	}
	.pm-table tbody th {
		color: var(--pm-fg);
		font-weight: 600;
	}
	.pm-tip {
		display: flex;
		gap: 14px;
		align-items: flex-start;
		background: rgb(97 43 211 / 0.12);
		border: 1px solid rgb(97 43 211 / 0.35);
		border-radius: 16px;
		padding: 16px 18px;
		font-size: 16px;
	}
	.pm-tip :global(svg) {
		width: 22px;
		height: 22px;
		flex: none;
		color: #ffd166;
		margin-top: 3px;
	}
</style>
