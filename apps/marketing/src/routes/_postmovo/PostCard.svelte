<script lang="ts">
	import ArrowRight from '@lucide/svelte/icons/arrow-right';
	import AuthorAvatar from './AuthorAvatar.svelte';
	import TopicPill from './TopicPill.svelte';
	import type { PostCardData } from './content/cards';
	import { cardCoverSizes, coverSources } from './cover-sources';
	import { formatShortDate } from './site';

	// One post in a blog, news, topic or related-articles grid.
	let { card, headingLevel = 3 }: { card: PostCardData; headingLevel?: 2 | 3 } = $props();
	const cover = $derived(coverSources(card.cover));
</script>

<a class="pm-postcard" href={card.href}>
	<span class="pm-postcard-cover">
		<img
			src={cover.src}
			srcset={cover.srcset}
			sizes={cardCoverSizes}
			alt=""
			width="1280"
			height="720"
			loading="lazy"
			decoding="async"
		/>
	</span>
	<div class="pm-postcard-body">
		<div class="pm-postcard-meta">
			{#if card.topic}
				<TopicPill topic={card.topic} />
			{:else}
				<span class="pm-postcard-label">News</span>
			{/if}
			<time datetime={card.date}>{formatShortDate(card.date)}</time>
		</div>
		<svelte:element this={`h${headingLevel}`} class="pm-postcard-title">{card.title}</svelte:element
		>
		<p>{card.summary}</p>
		<span class="pm-postcard-read">{card.minutes} minute read</span>
		<div class="pm-postcard-foot">
			<AuthorAvatar author={card.author.slug} />
			<span>{card.author.name}</span>
			<ArrowRight aria-hidden="true" />
		</div>
	</div>
</a>

<style>
	.pm-postcard {
		display: flex;
		flex-direction: column;
		height: 100%;
		padding: 10px;
		background: #1a1a1a;
		border: 1px solid #2a2a2a;
		border-radius: 16px;
		color: var(--pm-fg);
		text-decoration: none;
		transition: border-color 0.25s;
	}
	/* The card stays put; its picture grows inside its own frame. */
	.pm-postcard:hover {
		border-color: #6d4bd1;
	}
	.pm-postcard:focus-visible {
		outline: 2px solid var(--pm-violet);
		outline-offset: 2px;
	}
	.pm-postcard-cover {
		display: block;
		overflow: hidden;
		border-radius: 10px;
	}
	.pm-postcard-cover img {
		display: block;
		width: 100%;
		height: auto;
		aspect-ratio: 16 / 9;
		object-fit: cover;
		transition: scale 0.7s var(--pm-ease);
	}
	@media (hover: hover) {
		.pm-postcard:hover .pm-postcard-cover img {
			scale: 1.045;
		}
	}
	.pm-postcard-body {
		display: flex;
		flex-direction: column;
		flex: 1;
		gap: 12px;
		padding: 16px 10px 10px;
	}
	.pm-postcard-meta {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 12px;
		font-size: 14px;
		color: var(--pm-muted);
	}
	.pm-postcard-label {
		padding: 3px 9px;
		border-radius: 6px;
		background: rgb(255 255 255 / 0.1);
		color: var(--pm-fg);
		font-size: 13px;
		font-weight: 600;
	}
	.pm-postcard-title {
		font-family: var(--pm-font-display);
		font-size: 20px;
		line-height: 1.22;
		letter-spacing: -0.01em;
	}
	.pm-postcard p {
		font-size: 15px;
		line-height: 1.5;
		color: var(--pm-muted);
		display: -webkit-box;
		-webkit-line-clamp: 3;
		line-clamp: 3;
		-webkit-box-orient: vertical;
		overflow: hidden;
	}
	.pm-postcard-read {
		font-size: 14px;
		color: var(--pm-faint);
	}
	.pm-postcard-foot {
		display: flex;
		align-items: center;
		gap: 10px;
		margin-top: auto;
		padding-top: 12px;
		font-size: 15px;
	}
	.pm-postcard-foot :global(svg) {
		width: 20px;
		height: 20px;
		margin-inline-start: auto;
		transition: translate 0.15s;
	}
	.pm-postcard:hover .pm-postcard-foot :global(svg) {
		translate: 3px 0;
	}
</style>
