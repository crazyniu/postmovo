<script lang="ts">
	import ChevronRight from '@lucide/svelte/icons/chevron-right';
	import ChevronsRight from '@lucide/svelte/icons/chevrons-right';
	import ArticleBody from './ArticleBody.svelte';
	import BlogNav from './BlogNav.svelte';
	import RelatedPosts from './RelatedPosts.svelte';
	import ShareRail from './ShareRail.svelte';
	import TopicCloud from './TopicCloud.svelte';
	import TopicPill from './TopicPill.svelte';
	import { articleCoverSizes, coverSources } from './cover-sources';
	import { headingId, richText, type Block } from './content/blocks';
	import type { PostCardData } from './content/cards';
	import { pricingValues } from './pricing';
	import { channelList, formatShortDate, signupUrl, topicPath } from './site';

	// One blog post or news update: a header with the cover beside it, the article with a share
	// rail, who publishes it, a sign-up note, related articles and, on the blog, every topic.
	let {
		section,
		topic,
		url,
		title,
		date,
		summary,
		cover,
		minutes,
		blocks,
		related,
		action = 'Try PostMovo for free',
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
		blocks: readonly Block[];
		related: readonly PostCardData[];
		/** What the box under the article asks for, in the words of its reader. */
		action?: string;
		blog?: boolean;
	} = $props();

	const coverImage = $derived(coverSources(cover));
	const sections = $derived(
		blocks.flatMap((block) =>
			'h2' in block ? [{ id: headingId(block.h2), text: richText(block.h2) }] : []
		)
	);

	// The part being read is marked in the list beside the article: the last heading that has
	// passed the upper third of the screen.
	let reading = $state<string>();
	let contents = $state<HTMLElement>();
	$effect(() => {
		// A long list scrolls by itself, so the marked part stays in sight.
		const link = reading && contents?.querySelector<HTMLElement>(`[href="#${reading}"]`);
		if (contents && link) contents.scrollTop = link.offsetTop - contents.clientHeight / 2;
	});
	$effect(() => {
		const headings = sections.flatMap(({ id }) => document.getElementById(id) ?? []);
		let frame = 0;
		const look = () => {
			frame = 0;
			reading = headings.findLast(
				(heading) => heading.getBoundingClientRect().top < innerHeight / 3
			)?.id;
		};
		const onScroll = () => (frame ||= requestAnimationFrame(look));
		look();
		addEventListener('scroll', onScroll, { passive: true });
		return () => {
			removeEventListener('scroll', onScroll);
			cancelAnimationFrame(frame);
		};
	});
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
						<img src="/assets/brand/logo-dark.svg" alt="" width="36" height="36" />
						<span>PostMovo</span>
					</div>
				</div>
				<!-- The page's largest picture: fetched first, never lazily. A phone's dense screen would
				     ask for the wide file, four times the weight for a drawing that looks the same there. -->
				<picture>
					{#if coverImage.narrow}
						<source media="(max-width: 640px)" srcset={coverImage.narrow} />
					{/if}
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
				</picture>
			</div>
		</header>

		<div class="pm-wrap pm-art">
			<div class="pm-art-side">
				{#if sections.length > 2}
					<nav class="pm-art-toc" aria-labelledby="pm-art-toc-title" bind:this={contents}>
						<h2 id="pm-art-toc-title">In this article</h2>
						<ol>
							{#each sections as item (item.id)}
								<li>
									<a href="#{item.id}" aria-current={reading === item.id ? 'true' : undefined}
										>{item.text}</a
									>
								</li>
							{/each}
						</ol>
					</nav>
				{/if}
				<div class="pm-art-start" data-agent-exclude>
					<p>Free for the first {pricingValues.trial} days</p>
					<a class="pm-btn pm-btn--primary" href={signupUrl}
						>Get started for free<ChevronsRight aria-hidden="true" /></a
					>
				</div>
				<ShareRail {url} {title} />
			</div>
			<div class="pm-art-main">
				<div class="pm-art-body">
					<ArticleBody {blocks} />
				</div>
				<div class="pm-art-author">
					<img src="/assets/brand/logo-dark.svg" alt="" width="56" height="56" />
					<div>
						<b>PostMovo</b>
						<p>
							We make PostMovo, the social media scheduler your AI agent can drive, and publish
							these guides ourselves. Something wrong or out of date? <a href="/contact">Tell us</a
							>.
						</p>
					</div>
				</div>
				<aside class="pm-art-try" aria-labelledby="pm-art-try-title">
					<h2 id="pm-art-try-title">{action}</h2>
					<p>
						Schedule to {channelList.length} networks from one calendar, by hand or through your AI agent.
						The first {pricingValues.trial} days are free.
					</p>
					<a class="pm-btn pm-btn--primary" href={signupUrl}
						>Get started for free<ChevronsRight aria-hidden="true" /></a
					>
				</aside>
			</div>
		</div>
	</article>

	<RelatedPosts id="pm-art-related-title" title="Related articles" cards={related} />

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

	/* The text begins under the title and the column beside it ends under the picture, so the page
	   keeps one width from the menu to the last line. */
	.pm-art {
		display: grid;
		grid-template-columns: minmax(0, 1fr) 320px;
		gap: 80px;
		padding-block: 56px 40px;
	}
	/* First in the page, so a phone shows the list of parts before the text. */
	.pm-art-side {
		grid-column: 2;
		grid-row: 1;
		position: sticky;
		top: 96px;
		align-self: start;
		display: flex;
		flex-direction: column;
		gap: 20px;
		max-height: calc(100vh - 120px);
	}
	.pm-art-main {
		grid-column: 1;
		grid-row: 1;
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		min-width: 0;
	}
	.pm-art-toc {
		position: relative;
		min-height: 160px;
		overflow-y: auto;
		scrollbar-width: thin;
		scrollbar-color: #3a3a3a transparent;
	}
	.pm-art-toc h2 {
		font-size: 17px;
		letter-spacing: 0;
		margin-bottom: 12px;
	}
	.pm-art-toc ol {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.pm-art-toc a {
		display: block;
		padding: 7px 0 7px 16px;
		border-inline-start: 2px solid var(--pm-line);
		color: var(--pm-muted);
		font-size: 15px;
		line-height: 1.4;
		text-decoration: none;
		transition:
			color 0.15s,
			border-color 0.15s;
	}
	.pm-art-toc a:hover {
		color: var(--pm-fg);
	}
	.pm-art-toc a[aria-current] {
		border-color: var(--pm-brand);
		color: var(--pm-fg);
	}
	.pm-art-start {
		display: grid;
		gap: 14px;
		padding: 20px;
		border: 1px solid #2a2a2a;
		border-radius: 16px;
		background: #1a1a1a;
		text-align: center;
	}
	.pm-art-start p {
		font-weight: 600;
	}
	@media (min-width: 1001px) {
		.pm-art-body :global(.pm-prose) {
			font-size: 19px;
		}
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
	.pm-art-author img {
		flex: none;
	}
	.pm-art-author p {
		margin-top: 4px;
		color: var(--pm-muted);
	}
	.pm-art-author a {
		color: #c4a1ff;
		text-underline-offset: 3px;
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

	@media (max-width: 1200px) {
		.pm-art {
			grid-template-columns: minmax(0, 1fr) 280px;
			gap: 48px;
		}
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
			display: flex;
			flex-direction: column;
			gap: 36px;
			padding-top: 28px;
		}
		.pm-art-side {
			position: static;
			align-self: stretch;
			max-height: none;
		}
		.pm-art-toc {
			padding: 20px 22px;
			border: 1px solid var(--pm-line);
			border-radius: 16px;
			background: #151515;
		}
		.pm-art-toc a {
			padding-block: 9px;
		}
		.pm-art-toc a[aria-current] {
			border-color: var(--pm-line);
			color: var(--pm-muted);
		}
		/* The same invitation stands under the article. */
		.pm-art-start {
			display: none;
		}
	}
	@media (max-width: 640px) {
		.pm-art-author {
			flex-direction: column;
			align-items: flex-start;
		}
		.pm-art-lead {
			font-size: 17px;
		}
	}
</style>
