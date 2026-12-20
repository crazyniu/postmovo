<script lang="ts">
	import Byline from './Byline.svelte';
	import Doodle from './Doodle.svelte';
	import PostCard from './PostCard.svelte';
	import { coverSrc } from './art';

	interface Item {
		slug: string;
		title: string;
		summary: string;
		date: string;
		cover: string;
	}

	// The blog and news indexes: hero, the newest post as a wide card, then every other post.
	let {
		base,
		titleStart,
		titleMark,
		titleEnd,
		subtitle,
		items,
		allLabel
	}: {
		base: '/blog' | '/news';
		titleStart: string;
		titleMark: string;
		titleEnd: string;
		subtitle: string;
		items: readonly Item[];
		allLabel: string;
	} = $props();

	const latest = $derived(items[0]);
	const rest = $derived(items.slice(1));
</script>

<div class="pm-site pm-page">
	<section class="pm-pi-hero">
		<Doodle kind="sparkle" class="pm-pi-sparkle" color="#e879f9" />
		<Doodle kind="loop" class="pm-pi-star" color="#fff" />
		<Doodle kind="arrow" class="pm-pi-zig" color="#fff" />
		<div class="pm-wrap">
			<h1>
				{titleStart}
				<span class="pm-pi-mark"
					>{titleMark}<Doodle kind="double" class="pm-pi-underline" color="#6d7cff" /></span
				>{titleEnd}
			</h1>
			<p>{subtitle}</p>
		</div>
	</section>

	<section class="pm-pi-body">
		<div class="pm-wrap">
			{#if latest}
				<a class="pm-pi-latest" href="{base}/{latest.slug}">
					<img src={coverSrc(latest.cover)} alt="" width="1280" height="720" />
					<div>
						<span class="pm-pi-label">Latest post</span>
						<h2>{latest.title}</h2>
						<p>{latest.summary}</p>
						<Byline date={latest.date} />
					</div>
				</a>
			{/if}
			{#if rest.length}
				<h2 class="pm-pi-all">{allLabel}</h2>
				<ul class="pm-pi-grid">
					{#each rest as item (item.slug)}
						<li>
							<PostCard
								href="{base}/{item.slug}"
								title={item.title}
								summary={item.summary}
								date={item.date}
								cover={item.cover}
							/>
						</li>
					{/each}
				</ul>
			{/if}
		</div>
	</section>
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
		padding-bottom: 100px;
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
	.pm-pi-label {
		color: #e879f9;
		font-weight: 600;
		font-size: 15px;
		text-transform: uppercase;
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
	.pm-pi-grid {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		gap: 10px;
	}
	@media (max-width: 1000px) {
		.pm-pi-grid {
			grid-template-columns: repeat(2, 1fr);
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
			grid-template-columns: 1fr;
		}
		:global(.pm-pi-star),
		:global(.pm-pi-zig) {
			display: none;
		}
	}
</style>
