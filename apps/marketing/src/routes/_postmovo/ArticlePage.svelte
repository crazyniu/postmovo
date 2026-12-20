<script lang="ts">
	import ArrowLeft from '@lucide/svelte/icons/arrow-left';
	import Check from '@lucide/svelte/icons/check';
	import ChevronsRight from '@lucide/svelte/icons/chevrons-right';
	import ArticleBody from './ArticleBody.svelte';
	import Byline from './Byline.svelte';
	import ChannelTile from './ChannelTile.svelte';
	import PostCard from './PostCard.svelte';
	import type { Block } from './content/blocks';
	import { art, coverSrc } from './art';
	import { channelList, channelName, signupUrl, trialDays } from './site';

	interface Related {
		href: string;
		title: string;
		summary: string;
		date: string;
		cover: string;
	}

	// One blog post or news update: the article with a sticky sign-up card beside it, a
	// channel band halfway through, the author card and three related posts.
	let {
		section,
		title,
		date,
		summary,
		cover,
		blocks,
		related
	}: {
		section: { href: string; label: string };
		title: string;
		date: string;
		summary: string;
		tag?: string;
		cover?: string;
		blocks: readonly Block[];
		related: readonly Related[];
	} = $props();

	// Split at the section heading nearest the middle so the channel band never cuts a section.
	const split = $derived.by(() => {
		const middle = blocks.length / 2;
		let best = -1;
		blocks.forEach((block, index) => {
			if (
				index > 0 &&
				'h2' in block &&
				(best < 0 || Math.abs(index - middle) < Math.abs(best - middle))
			) {
				best = index;
			}
		});
		return best;
	});
	const firstHalf = $derived(split > 0 ? blocks.slice(0, split) : blocks);
	const secondHalf = $derived(split > 0 ? blocks.slice(split) : []);
</script>

<div class="pm-site pm-page">
	<div class="pm-wrap pm-art">
		<article class="pm-art-main">
			<a class="pm-art-back" href={section.href}><ArrowLeft aria-hidden="true" />{section.label}</a>
			<h1>{title}</h1>
			<Byline {date} />
			{#if cover}
				<img class="pm-art-cover" src={coverSrc(cover)} alt="" width="1280" height="720" />
			{/if}
			<p class="pm-art-lead">{summary}</p>
			<div class="pm-art-body">
				<ArticleBody blocks={firstHalf} />
				{#if secondHalf.length}
					<aside class="pm-art-band" aria-labelledby="pm-art-band-title">
						<h2 id="pm-art-band-title">Manage all your social media in one place with PostMovo</h2>
						<div class="pm-art-band-card">
							<ul>
								{#each channelList as channel (channel.slug)}
									<li><ChannelTile platform={channel.slug} size={18} />{channelName(channel)}</li>
								{/each}
							</ul>
							<a class="pm-btn pm-btn--primary pm-art-band-btn" href={signupUrl}
								>Start now for $0<ChevronsRight aria-hidden="true" /></a
							>
						</div>
					</aside>
					<ArticleBody blocks={secondHalf} />
				{/if}
			</div>
			<div class="pm-art-author">
				<span class="pm-art-author-mark" aria-hidden="true"
					><img src="/assets/brand/logo-dark.svg" alt="" width="44" height="44" /></span
				>
				<div>
					<b>PostMovo team</b>
					<p>We build PostMovo, the social media scheduler your AI agent can drive.</p>
				</div>
			</div>
		</article>
		<aside class="pm-art-side" aria-label="Try PostMovo">
			<div class="pm-art-promo">
				<span class="pm-art-promo-mark" aria-hidden="true"
					><img src="/assets/brand/logo-dark.svg" alt="" width="34" height="34" /></span
				>
				<h2>Let your AI agent run your social media</h2>
				<p>Plan, write and schedule posts from Claude, ChatGPT or Cursor, and review them first.</p>
				<ul>
					<li><Check aria-hidden="true" />Schedule to {channelList.length} networks at once</li>
					<li><Check aria-hidden="true" />Let AI draft posts for you</li>
					<li><Check aria-hidden="true" />See what works in Insights</li>
					<li><Check aria-hidden="true" />{trialDays}-day free trial</li>
				</ul>
				<a class="pm-art-promo-btn" href={signupUrl}>Start a {trialDays}-day trial for $0</a>
			</div>
			<a class="pm-art-video" href="/blog/schedule-youtube-shorts-with-claude">
				<span>See PostMovo in action</span>
				<img src={art.videoBanner} alt="" width="1280" height="720" loading="lazy" />
			</a>
		</aside>
	</div>

	{#if related.length}
		<section class="pm-art-related" aria-labelledby="pm-art-related-title">
			<div class="pm-wrap">
				<h2 id="pm-art-related-title">Related posts</h2>
				<ul>
					{#each related as item (item.href)}
						<li><PostCard {...item} /></li>
					{/each}
				</ul>
			</div>
		</section>
	{/if}
</div>

<style>
	.pm-art {
		display: grid;
		grid-template-columns: minmax(0, 720px) 300px;
		justify-content: center;
		gap: 64px;
		padding-block: 40px 60px;
	}
	.pm-art-main {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: 22px;
		align-content: start;
		min-width: 0;
	}
	.pm-art-back {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		justify-self: start;
		color: var(--pm-muted);
		text-decoration: none;
		font-weight: 600;
		min-height: 44px;
	}
	.pm-art-back :global(svg) {
		width: 18px;
		height: 18px;
	}
	.pm-art h1 {
		font-size: clamp(30px, 3.2vw, 42px);
		line-height: 1.15;
		letter-spacing: -0.025em;
	}
	.pm-art-cover {
		display: block;
		width: 100%;
		height: auto;
		border-radius: 14px;
		margin-top: 6px;
	}
	.pm-art-lead {
		font-size: 19px;
		line-height: 1.6;
		color: var(--pm-fg);
	}
	.pm-art-body :global(.pm-prose) {
		font-size: 17px;
	}
	.pm-art-body :global(.pm-prose > h2:first-child) {
		margin-top: 1.6em;
	}
	.pm-art-band {
		margin-block: 64px;
		display: grid;
		gap: 22px;
	}
	.pm-art-band h2 {
		text-align: center;
		font-size: clamp(26px, 2.6vw, 34px);
		line-height: 1.15;
	}
	.pm-art-band-card {
		display: grid;
		gap: 22px;
		padding: 24px;
		border-radius: 18px;
		background: linear-gradient(160deg, #5b2be0 0%, #4316b8 55%, #2a0f86 100%);
	}
	.pm-art-band ul {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
	}
	.pm-art-band li {
		display: inline-flex;
		align-items: center;
		gap: 7px;
		padding: 5px 12px 5px 6px;
		border-radius: 999px;
		background: rgb(0 0 0 / 0.25);
		font-size: 13.5px;
	}
	.pm-art-band-btn {
		justify-content: center;
		width: 100%;
	}
	.pm-art-author {
		display: flex;
		gap: 20px;
		align-items: center;
		margin-top: 40px;
		padding: 26px;
		border-radius: 18px;
		background: #1c1c1c;
		border: 1px solid #2a2a2a;
	}
	.pm-art-author-mark {
		display: grid;
		place-items: center;
		width: 76px;
		height: 76px;
		border-radius: 50%;
		background: #2a2a2a;
		flex: none;
	}
	.pm-art-author b {
		font-family: var(--pm-font-display);
		font-size: 24px;
	}
	.pm-art-author p {
		margin-top: 4px;
		color: var(--pm-muted);
		font-size: 16px;
	}

	.pm-art-side {
		display: grid;
		gap: 14px;
		align-content: start;
		position: sticky;
		top: 96px;
		align-self: start;
	}
	.pm-art-promo {
		display: grid;
		justify-items: center;
		gap: 12px;
		padding: 26px 22px 22px;
		border-radius: 18px;
		text-align: center;
		background: linear-gradient(165deg, #7c3aed 0%, #6d28d9 45%, #4c1d95 100%);
	}
	.pm-art-promo-mark {
		display: grid;
		place-items: center;
		width: 58px;
		height: 58px;
		border-radius: 50%;
		background: #fff;
	}
	.pm-art-promo h2 {
		font-size: 22px;
		line-height: 1.2;
	}
	.pm-art-promo p {
		font-size: 14px;
		color: rgb(255 255 255 / 0.86);
	}
	.pm-art-promo ul {
		list-style: none;
		margin: 4px 0;
		padding: 0;
		display: grid;
		gap: 8px;
		justify-self: stretch;
		text-align: start;
		font-size: 14px;
	}
	.pm-art-promo li {
		display: flex;
		gap: 8px;
		align-items: center;
	}
	.pm-art-promo li :global(svg) {
		width: 16px;
		height: 16px;
		flex: none;
	}
	.pm-art-promo-btn {
		display: block;
		width: 100%;
		padding: 12px 16px;
		border-radius: 999px;
		background: #fff;
		color: #111;
		font-weight: 700;
		font-size: 15px;
		text-decoration: none;
	}
	.pm-art-promo-btn:hover {
		background: #ede7ff;
	}
	.pm-art-video {
		display: grid;
		gap: 8px;
		padding: 10px;
		border-radius: 14px;
		background: #1a1a1a;
		border: 1px solid #2a2a2a;
		color: var(--pm-fg);
		text-decoration: none;
		font-size: 13px;
		font-weight: 600;
	}
	.pm-art-video img {
		display: block;
		width: 100%;
		height: auto;
		border-radius: 8px;
	}

	.pm-art-related {
		padding-block: 40px 110px;
	}
	.pm-art-related h2 {
		text-align: center;
		font-size: clamp(28px, 2.8vw, 38px);
		margin-bottom: 32px;
	}
	.pm-art-related ul {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		gap: 10px;
	}

	@media (max-width: 1100px) {
		.pm-art {
			grid-template-columns: minmax(0, 720px);
		}
		.pm-art-side {
			position: static;
			grid-template-columns: 1fr 1fr;
			max-width: 720px;
		}
	}
	@media (max-width: 760px) {
		.pm-art-side,
		.pm-art-related ul {
			grid-template-columns: minmax(0, 1fr);
		}
		.pm-art-author {
			flex-direction: column;
			align-items: flex-start;
		}
		.pm-art-lead {
			font-size: 17.5px;
		}
	}
</style>
