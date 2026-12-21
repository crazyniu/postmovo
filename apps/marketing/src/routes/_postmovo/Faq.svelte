<script lang="ts" module>
	export interface FaqItem {
		question: string;
		answer: readonly (string | readonly string[])[];
	}
</script>

<script lang="ts">
	import ChevronDown from '@lucide/svelte/icons/chevron-down';
	import Plus from '@lucide/svelte/icons/plus';
	import Doodle from './Doodle.svelte';
	import { messages } from './i18n';
	import { reveal } from './motion';

	// Each answer is a list of paragraphs; a nested list renders as bullet points.
	// `split` puts the title on the start side with separate cards; `card` stacks rows in one card.
	let {
		items,
		open = 0,
		layout = 'split',
		title: ownTitle,
		id = 'pm-faq-title'
	}: {
		items: readonly FaqItem[];
		open?: number;
		layout?: 'split' | 'card';
		title?: string;
		id?: string;
	} = $props();
	// Without a title of its own the block is headed in the page's language.
	const title = $derived(ownTitle ?? messages().home.faq.title);

	// The same questions as structured data, so search engines and assistants can read them.
	const faqData = $derived(
		JSON.stringify({
			'@context': 'https://schema.org',
			'@type': 'FAQPage',
			mainEntity: items.map((item) => ({
				'@type': 'Question',
				name: item.question,
				acceptedAnswer: { '@type': 'Answer', text: item.answer.flat().join(' ') }
			}))
		}).replaceAll('<', '\\u003c')
	);
</script>

<svelte:head>
	<!-- SAFETY: JSON is built from the page's own FAQ copy; '<' is escaped above. -->
	<!-- eslint-disable-next-line svelte/no-at-html-tags -->
	{@html `<script type="application/ld+json">${faqData}<\/script>`}
</svelte:head>

{#snippet answer(item: FaqItem)}
	<div class="pm-faq-body">
		{#each item.answer as part, partIndex (partIndex)}
			{#if typeof part === 'string'}
				<p>{part}</p>
			{:else}
				<ul>
					{#each part as line (line)}<li>{line}</li>{/each}
				</ul>
			{/if}
		{/each}
	</div>
{/snippet}

{#if layout === 'split'}
	<div class="pm-faqs">
		<div class="pm-faqs-title" use:reveal>
			<h2 {id}>{title}</h2>
			<Doodle kind="scribble" class="pm-faqs-scribble" color="#8b5cf6" />
		</div>
		<div class="pm-faqs-list">
			{#each items as item, index (item.question)}
				<details open={index < open} use:reveal={{ delay: Math.min(index, 5) * 60 }}>
					<summary>{item.question}<ChevronDown aria-hidden="true" /></summary>
					{@render answer(item)}
				</details>
			{/each}
		</div>
	</div>
{:else}
	<h2 {id} class="pm-faqc-title" use:reveal>{title}</h2>
	<div class="pm-faqc" use:reveal={{ delay: 80 }}>
		{#each items as item, index (item.question)}
			<details open={index < open}>
				<summary
					>{item.question}<span class="pm-faqc-icon"><Plus aria-hidden="true" /></span></summary
				>
				{@render answer(item)}
			</details>
		{/each}
	</div>
{/if}

<style>
	.pm-faqs {
		display: grid;
		grid-template-columns: 270px 1fr;
		gap: 48px;
		align-items: start;
	}
	.pm-faqs-title {
		position: sticky;
		top: 104px;
	}
	.pm-faqs-title h2 {
		font-size: clamp(34px, 3.4vw, 46px);
		line-height: 1.05;
		text-wrap: balance;
	}
	:global(.pm-faqs-scribble) {
		width: 230px;
		height: 62px;
		margin-top: 14px;
	}
	.pm-faqs-list {
		display: grid;
		gap: 12px;
	}
	.pm-faqs details {
		background: var(--pm-card);
		border: 1px solid var(--pm-line);
		border-radius: 14px;
		padding: 0 28px;
		transition: border-color 0.2s;
	}
	.pm-faqs details:hover,
	.pm-faqs details[open] {
		border-color: var(--pm-line-strong);
	}
	summary {
		display: flex;
		justify-content: space-between;
		gap: 16px;
		align-items: center;
		font-weight: 700;
		cursor: pointer;
		list-style: none;
	}
	summary::-webkit-details-marker {
		display: none;
	}
	.pm-faqs summary {
		font-size: 19px;
		padding: 26px 0;
	}
	.pm-faqs summary :global(svg) {
		width: 20px;
		height: 20px;
		flex: none;
		transition: transform 0.3s var(--pm-ease);
	}
	.pm-faqs details[open] summary :global(svg) {
		transform: rotate(180deg);
	}
	/* Answers open and close smoothly where the browser can animate to the content's own height;
	   elsewhere they open at once, as before. */
	@supports (interpolate-size: allow-keywords) {
		.pm-faqs-list,
		.pm-faqc {
			interpolate-size: allow-keywords;
		}
		details::details-content {
			block-size: 0;
			opacity: 0;
			overflow-y: clip;
			transition:
				block-size 0.32s var(--pm-ease),
				opacity 0.32s var(--pm-ease),
				content-visibility 0.32s allow-discrete;
		}
		details[open]::details-content {
			block-size: auto;
			opacity: 1;
		}
	}
	.pm-faq-body {
		color: var(--pm-muted);
		padding-bottom: 24px;
		display: grid;
		gap: 12px;
		max-width: 760px;
	}
	.pm-faq-body ul {
		margin: 0;
		padding-inline-start: 20px;
		list-style: disc;
		display: grid;
		gap: 6px;
	}
	.pm-faqc-title {
		font-size: clamp(28px, 2.8vw, 34px);
		margin-bottom: 28px;
	}
	.pm-faqc {
		background: var(--pm-card);
		border: 1px solid var(--pm-line);
		border-radius: 20px;
		padding: 6px 28px;
	}
	.pm-faqc details + details {
		border-top: 1px solid var(--pm-line);
	}
	.pm-faqc summary {
		font-size: 16px;
		padding: 20px 0;
	}
	.pm-faqc .pm-faq-body {
		font-size: 15px;
	}
	.pm-faqc-icon {
		display: grid;
		place-items: center;
		width: 22px;
		height: 22px;
		flex: none;
		border-radius: 50%;
		border: 1px solid var(--pm-line-strong);
		transition:
			transform 0.3s var(--pm-ease),
			border-color 0.2s,
			color 0.2s;
	}
	.pm-faqc-icon :global(svg) {
		width: 13px;
		height: 13px;
	}
	.pm-faqc details[open] .pm-faqc-icon {
		transform: rotate(45deg);
		border-color: var(--pm-pink);
		color: var(--pm-pink);
	}
	@media (max-width: 860px) {
		.pm-faqs {
			grid-template-columns: 1fr;
			gap: 24px;
		}
		.pm-faqs-title {
			position: static;
		}
		.pm-faqs details {
			padding: 0 18px;
		}
		.pm-faqs summary {
			font-size: 16.5px;
			padding: 20px 0;
		}
		.pm-faqc {
			padding: 4px 18px;
		}
	}
</style>
