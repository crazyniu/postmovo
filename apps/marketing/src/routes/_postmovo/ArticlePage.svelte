<script lang="ts">
	import ChevronRight from '@lucide/svelte/icons/chevron-right';
	import ChevronsRight from '@lucide/svelte/icons/chevrons-right';
	import ArticleBody from './ArticleBody.svelte';
	import AuthorAvatar from './AuthorAvatar.svelte';
	import BlogNav from './BlogNav.svelte';
	import PostCard from './PostCard.svelte';
	import ShareRail from './ShareRail.svelte';
	import TopicCloud from './TopicCloud.svelte';
	import TopicPill from './TopicPill.svelte';
	import { articleCoverSizes, coverSources } from './cover-sources';
	import { headingId, richText, type Block } from './content/blocks';
	import type { PostCardData } from './content/cards';
	import { reveal } from './motion';
	import { freeChannels } from './pricing';
	import { channelList, formatShortDate, signupUrl, topicPath } from './site';

	// One blog post or news update: a header with the cover beside it, the article with a share
	// rail, the author, a sign-up note, related articles and, on the blog, every topic.
	let {
		section,
		topic,
		url,
		title,
		date,
		summary,
		cover,
		minutes,
		author,
		blocks,
		related,
		blog = false
	}: {
		section: { href: string; label: string };
		topic?: { slug: string; name: string; color: string };
		url: string;
		title: string;
		date: string;
		summary: string;
		cover: string;
		minutes: number;
		author: { slug: string; name: string };
		blocks: readonly Block[];
		related: readonly PostCardData[];
		blog?: boolean;
	} = $props();

	const coverImage = $derived(coverSources(cover));
	const sections = $derived(
		blocks.flatMap((block) =>
			'h2' in block ? [{ id: headingId(block.h2), text: richText(block.h2) }] : []
		)
	);
</script>

<div class="pm-site pm-page">
	{#if blog}<BlogNav />{/if}
	<article>
		<header class="pm-art-hero">
			<div class="pm-wrap pm-art-hero-grid">
				<div class="pm-art-head">
					<nav class="pm-art-crumbs" aria-label="Breadcrumb">
						<ol>
							<li><a href={section.href}>{section.label}</a></li>
							{#if topic}
								<li>
									<ChevronRight aria-hidden="true" /><a href={topicPath(topic.slug)}>{topic.name}</a
									>
								</li>
							{/if}
						</ol>
					</nav>
					<div class="pm-art-meta">
						{#if topic}
							<TopicPill {topic} link />
						{:else}
							<span class="pm-art-label">{section.label}</span>
						{/if}
						<time datetime={date}>{formatShortDate(date)}</time>
					</div>
					<h1 class="pm-enter">{title}</h1>
					<p class="pm-art-lead pm-enter" style:--i={1}>{summary}</p>
					<span class="pm-art-read pm-enter" style:--i={2}>{minutes} minute read</span>
					<div class="pm-art-by pm-enter" style:--i={2}>
						<AuthorAvatar author={author.slug} size={52} />
						<span>{author.name}</span>
					</div>
				</div>
				<!-- The page's largest picture: fetched first, never lazily. -->
				<img
					class="pm-art-cover"
					src={coverImage.src}
					srcset={coverImage.srcset}
					sizes={articleCoverSizes}
					alt={title}
					width="1280"
					height="720"
					loading="eager"
					fetchpriority="high"
				/>
			</div>
		</header>

		<div class="pm-wrap pm-art">
			<div class="pm-art-rail"><ShareRail {url} {title} /></div>
			<div class="pm-art-main">
				{#if sections.length > 2}
					<nav class="pm-art-toc" aria-labelledby="pm-art-toc-title">
						<h2 id="pm-art-toc-title">In this article</h2>
						<ol>
							{#each sections as item (item.id)}
								<li><a href="#{item.id}">{item.text}</a></li>
							{/each}
						</ol>
					</nav>
				{/if}
				<div class="pm-art-body">
					<ArticleBody {blocks} />
				</div>
				<div class="pm-art-author">
					<AuthorAvatar author={author.slug} size={76} />
					<div>
						<b>{author.name}</b>
						<p>
							{author.name} is a pen name of the PostMovo team. We build PostMovo, the social media scheduler
							your AI agent can drive.
						</p>
					</div>
				</div>
				<aside class="pm-art-try" aria-labelledby="pm-art-try-title">
					<h2 id="pm-art-try-title">Try PostMovo for free</h2>
					<p>
						Schedule to {channelList.length} networks from one calendar, by hand or through your AI agent.
						It is free for up to {freeChannels} channels.
					</p>
					<a class="pm-btn pm-btn--primary" href={signupUrl}
						>Get started for free<ChevronsRight aria-hidden="true" /></a
					>
				</aside>
			</div>
		</div>
	</article>

	{#if related.length}
		<section class="pm-art-related" aria-labelledby="pm-art-related-title">
			<div class="pm-wrap">
				<h2 id="pm-art-related-title" use:reveal>Related articles</h2>
				<ul>
					{#each related as card, index (card.href)}
						<li use:reveal={{ delay: (index % 3) * 90 }}><PostCard {card} /></li>
					{/each}
				</ul>
			</div>
		</section>
	{/if}

	{#if blog}<TopicCloud />{/if}
</div>

<style>
	.pm-art-hero {
		background: #131313;
		border-bottom: 1px solid var(--pm-line);
		padding-block: 56px 64px;
	}
	.pm-art-hero-grid {
		display: grid;
		grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
		align-items: center;
		gap: 64px;
	}
	.pm-art-head {
		display: grid;
		justify-items: start;
		gap: 18px;
		min-width: 0;
	}
	.pm-art-crumbs ol {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		margin: 0;
		padding: 0;
		list-style: none;
		font-size: 15px;
	}
	.pm-art-crumbs li {
		display: inline-flex;
		align-items: center;
	}
	.pm-art-crumbs a {
		display: inline-flex;
		align-items: center;
		min-height: 32px;
		color: var(--pm-muted);
		text-decoration: none;
	}
	.pm-art-crumbs a:hover {
		color: var(--pm-fg);
	}
	.pm-art-crumbs :global(svg) {
		width: 16px;
		height: 16px;
		margin-inline: 6px;
		color: var(--pm-faint);
	}
	.pm-art-meta {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 16px;
		width: 100%;
		font-size: 15px;
		color: var(--pm-muted);
	}
	.pm-art-label {
		padding: 3px 9px;
		border-radius: 6px;
		background: rgb(255 255 255 / 0.1);
		color: var(--pm-fg);
		font-size: 13px;
		font-weight: 600;
	}
	.pm-art-head h1 {
		font-size: clamp(32px, 3.6vw, 48px);
		line-height: 1.12;
		letter-spacing: -0.03em;
		text-wrap: balance;
	}
	.pm-art-lead {
		font-size: 19px;
		line-height: 1.55;
		color: #d4d4d4;
	}
	.pm-art-read {
		font-size: 15px;
		color: var(--pm-muted);
	}
	.pm-art-by {
		display: flex;
		align-items: center;
		gap: 12px;
		margin-top: 10px;
		font-weight: 600;
	}
	.pm-art-cover {
		display: block;
		width: 100%;
		height: auto;
		aspect-ratio: 16 / 9;
		object-fit: cover;
		border-radius: 20px;
	}

	.pm-art {
		display: grid;
		grid-template-columns: 44px minmax(0, 760px) 44px;
		justify-content: center;
		gap: 72px;
		padding-block: 56px 40px;
	}
	.pm-art-rail {
		position: sticky;
		top: 108px;
		align-self: start;
	}
	.pm-art-main {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		min-width: 0;
	}
	.pm-art-toc {
		margin-bottom: 36px;
		padding: 22px 26px;
		border: 1px solid var(--pm-line);
		border-radius: 16px;
		background: #151515;
	}
	.pm-art-toc h2 {
		font-size: 17px;
		letter-spacing: 0;
		margin-bottom: 10px;
	}
	.pm-art-toc ol {
		display: grid;
		gap: 2px;
		margin: 0;
		padding-inline-start: 22px;
		color: var(--pm-faint);
	}
	.pm-art-toc a {
		display: inline-block;
		padding-block: 5px;
		color: #c4a1ff;
		text-underline-offset: 3px;
	}
	.pm-art-body :global(.pm-prose > :first-child) {
		margin-top: 0;
	}
	.pm-art-body :global(.pm-prose h2) {
		scroll-margin-top: 100px;
	}
	.pm-art-author {
		display: flex;
		gap: 20px;
		align-items: center;
		margin-top: 56px;
		padding: 26px;
		border-radius: 18px;
		background: #1a1a1a;
		border: 1px solid #2a2a2a;
	}
	.pm-art-author b {
		font-family: var(--pm-font-display);
		font-size: 20px;
	}
	.pm-art-author p {
		margin-top: 4px;
		color: var(--pm-muted);
	}
	.pm-art-try {
		display: grid;
		justify-items: center;
		gap: 14px;
		margin-top: 56px;
		padding-block: 44px;
		border-block: 1px solid var(--pm-line-strong);
		text-align: center;
	}
	.pm-art-try h2 {
		font-size: 30px;
	}
	.pm-art-try p {
		max-width: 520px;
		color: #d4d4d4;
		font-size: 17px;
		line-height: 1.5;
	}
	.pm-art-try .pm-btn {
		margin-top: 8px;
	}

	.pm-art-related {
		padding-block: 60px 70px;
	}
	.pm-art-related h2 {
		margin-bottom: 28px;
		font-size: clamp(28px, 3vw, 38px);
		letter-spacing: -0.02em;
	}
	.pm-art-related ul {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 20px;
		margin: 0;
		padding: 0;
		list-style: none;
	}

	@media (max-width: 1000px) {
		.pm-art-hero {
			padding-block: 36px 44px;
		}
		.pm-art-hero-grid {
			grid-template-columns: minmax(0, 1fr);
			gap: 32px;
		}
		.pm-art {
			grid-template-columns: minmax(0, 760px);
			gap: 20px;
			padding-top: 28px;
		}
		.pm-art-rail {
			position: static;
		}
		.pm-art-related ul {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
	@media (max-width: 640px) {
		.pm-art-related ul {
			grid-template-columns: minmax(0, 1fr);
		}
		.pm-art-author {
			flex-direction: column;
			align-items: flex-start;
		}
		.pm-art-lead {
			font-size: 17px;
		}
	}
</style>
