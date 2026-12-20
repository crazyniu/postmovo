<script lang="ts">
	import { afterNavigate } from '$app/navigation';
	import BlogNav from './BlogNav.svelte';
	import { blogSearch } from './blog-search.svelte';
	import Doodle from './Doodle.svelte';
	import PostCard from './PostCard.svelte';
	import TopicCloud from './TopicCloud.svelte';
	import TopicPill from './TopicPill.svelte';
	import { coverSrc } from './art';
	import type { PostCardData } from './content/cards';
	import { formatShortDate } from './site';

	// The blog, news and blog-topic indexes: a hero, optionally the newest post as a wide card,
	// then the other posts. Blog pages add the category bar and the topic list.
	let {
		blog = false,
		eyebrow,
		titleStart,
		titleMark,
		titleEnd = '',
		subtitle,
		cards,
		featured = true,
		search = false,
		allLabel
	}: {
		blog?: boolean;
		eyebrow?: { href: string; label: string };
		titleStart: string;
		titleMark?: string;
		titleEnd?: string;
		subtitle: string;
		cards: readonly PostCardData[];
		featured?: boolean;
		// Filter the list by what the reader types in the blog bar's search box.
		search?: boolean;
		allLabel: string;
	} = $props();

	// Punctuation right after the marked words stays on their line.
	const markTail = $derived(/^[,.:;!?]/.exec(titleEnd)?.[0] ?? '');

	// How many cards one step of "Show more" adds: three rows of three.
	const step = 9;
	let shown = $state(step);
	afterNavigate(() => {
		shown = step;
	});
	const query = $derived(search ? blogSearch.query.trim() : '');

	const words = $derived(query.toLowerCase().split(/\s+/).filter(Boolean));
	const matches = (card: PostCardData) => {
		const text =
			`${card.title} ${card.summary} ${card.topic?.name ?? ''} ${card.author.name}`.toLowerCase();
		return words.every((word) => text.includes(word));
	};
	const searching = $derived(words.length > 0);
	const latest = $derived(featured && !searching ? cards[0] : undefined);
	const rest = $derived(searching ? cards.filter(matches) : featured ? cards.slice(1) : cards);
</script>

<div class="pm-site pm-page">
	{#if blog}<BlogNav />{/if}
	<section class="pm-pi-hero" data-compact={featured ? undefined : ''}>
		{#if featured}
			<Doodle kind="sparkle" class="pm-pi-sparkle" color="#e879f9" />
			<Doodle kind="loop" class="pm-pi-star" color="#fff" />
			<Doodle kind="arrow" class="pm-pi-zig" color="#fff" />
		{/if}
		<div class="pm-wrap">
			{#if eyebrow}<a class="pm-pi-eyebrow" href={eyebrow.href}>{eyebrow.label}</a>{/if}
			<h1>
				{titleStart}
				{#if titleMark}<span class="pm-pi-keep"
						><span class="pm-pi-mark"
							>{titleMark}<Doodle kind="double" class="pm-pi-underline" color="#6d7cff" /></span
						>{markTail}</span
					>{titleEnd.slice(markTail.length)}{/if}
			</h1>
			<p>{subtitle}</p>
		</div>
	</section>

	<section class="pm-pi-body">
		<div class="pm-wrap">
			{#if latest}
				<a class="pm-pi-latest" href={latest.href}>
					<img src={coverSrc(latest.cover)} alt="" width="1280" height="720" />
					<div>
						<span class="pm-pi-meta">
							{#if latest.topic}<TopicPill topic={latest.topic} />{/if}
							<span class="pm-pi-label">Latest</span>
						</span>
						<h2>{latest.title}</h2>
						<p>{latest.summary}</p>
						<span class="pm-pi-foot"
							><time datetime={latest.date}>{formatShortDate(latest.date)}</time><i
								aria-hidden="true"
							></i>{latest.minutes} minute read</span
						>
					</div>
				</a>
			{/if}
			{#if searching}
				<h2 class="pm-pi-all" data-first aria-live="polite">
					{rest.length === 1 ? '1 post' : `${rest.length} posts`} for “{query}”
				</h2>
				{#if rest.length === 0}
					<p class="pm-pi-none">
						Nothing matches yet. Try another word, or <a class="pm-link" href="/blog"
							>see all posts</a
						>.
					</p>
				{/if}
			{:else if rest.length}
				<h2 class="pm-pi-all" data-first={latest ? undefined : ''}>{allLabel}</h2>
			{/if}
			{#if rest.length}
				<!-- Every card is in the page for crawlers; the ones past `shown` are only hidden. -->
				<ul class="pm-pi-grid">
					{#each rest as card, index (card.href)}
						<li hidden={index >= shown}><PostCard {card} /></li>
					{/each}
				</ul>
				{#if rest.length > shown}
					<p class="pm-pi-more">
						<button type="button" class="pm-btn" onclick={() => (shown += step)}
							>Show more posts</button
						>
					</p>
				{/if}
			{/if}
		</div>
	</section>

	{#if blog}<TopicCloud />{/if}
</div>

<style>
	.pm-pi-hero {
		position: relative;
		padding: 120px 0 70px;
		text-align: center;
		overflow: hidden;
	}
	.pm-pi-hero .pm-wrap {
		display: grid;
		justify-items: center;
		gap: 26px;
	}
	.pm-pi-hero h1 {
		font-size: clamp(34px, 4.2vw, 56px);
		line-height: 1.12;
		max-width: 900px;
		letter-spacing: -0.03em;
	}
	.pm-pi-hero p {
		color: rgb(255 255 255 / 0.8);
		font-size: 18px;
		max-width: 620px;
	}
	.pm-pi-mark {
		position: relative;
		display: inline-block;
	}
	:global(.pm-pi-underline) {
		position: absolute;
		inset-inline-start: 0;
		bottom: -0.3em;
		width: 100%;
		height: 0.36em;
	}
	:global(.pm-pi-sparkle) {
		position: absolute;
		width: 56px;
		top: 34px;
		inset-inline-start: calc(50% - 28px);
	}
	:global(.pm-pi-star) {
		position: absolute;
		width: 120px;
		top: 210px;
		inset-inline-start: -30px;
		opacity: 0.85;
	}
	:global(.pm-pi-zig) {
		position: absolute;
		width: 110px;
		top: 60px;
		inset-inline-end: -16px;
		rotate: 140deg;
		opacity: 0.85;
	}
	.pm-pi-body {
		padding-bottom: 80px;
	}
	.pm-pi-latest {
		display: grid;
		grid-template-columns: 0.92fr 1fr;
		background: #1a1a1a;
		border: 1px solid #2a2a2a;
		border-radius: 18px;
		overflow: hidden;
		color: var(--pm-fg);
		text-decoration: none;
		transition: border-color 0.15s;
	}
	.pm-pi-latest:hover {
		border-color: #4a3a7a;
	}
	.pm-pi-latest img {
		display: block;
		width: 100%;
		height: 100%;
		aspect-ratio: 16 / 9;
		object-fit: cover;
	}
	.pm-pi-latest div {
		display: grid;
		align-content: center;
		justify-items: start;
		gap: 18px;
		padding: 36px 44px;
	}
	.pm-pi-hero[data-compact] {
		padding: 72px 0 48px;
	}
	.pm-pi-eyebrow {
		color: #e879f9;
		font-weight: 600;
		font-size: 15px;
		text-transform: uppercase;
		text-decoration: none;
	}
	.pm-pi-meta {
		display: inline-flex;
		align-items: center;
		gap: 12px;
	}
	.pm-pi-label {
		color: #e879f9;
		font-weight: 600;
		font-size: 14px;
		text-transform: uppercase;
	}
	.pm-pi-foot {
		display: inline-flex;
		align-items: center;
		gap: 10px;
		font-size: 15px;
		color: var(--pm-muted);
	}
	.pm-pi-foot i {
		width: 4px;
		height: 4px;
		border-radius: 50%;
		background: var(--pm-faint);
	}
	.pm-pi-all[data-first] {
		margin-top: 0;
	}
	.pm-pi-latest h2 {
		font-size: clamp(24px, 2.4vw, 32px);
		line-height: 1.15;
		letter-spacing: -0.02em;
	}
	.pm-pi-latest p {
		color: rgb(255 255 255 / 0.82);
		font-size: 17px;
		line-height: 1.5;
		display: -webkit-box;
		-webkit-line-clamp: 3;
		line-clamp: 3;
		-webkit-box-orient: vertical;
		overflow: hidden;
	}
	.pm-pi-all {
		margin: 80px 0 28px;
		font-size: clamp(30px, 3vw, 40px);
		letter-spacing: -0.02em;
	}
	.pm-pi-keep {
		white-space: nowrap;
	}
	.pm-pi-none {
		color: var(--pm-muted);
		font-size: 17px;
	}
	.pm-pi-more {
		margin-block-start: 36px;
		text-align: center;
	}
	.pm-pi-grid {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 20px;
	}
	@media (max-width: 1000px) {
		.pm-pi-grid {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
		.pm-pi-latest {
			grid-template-columns: 1fr;
		}
		.pm-pi-latest div {
			padding: 26px 24px 30px;
		}
	}
	@media (max-width: 640px) {
		.pm-pi-hero {
			padding: 80px 0 40px;
		}
		.pm-pi-grid {
			grid-template-columns: minmax(0, 1fr);
		}
		:global(.pm-pi-star),
		:global(.pm-pi-zig) {
			display: none;
		}
	}
</style>
