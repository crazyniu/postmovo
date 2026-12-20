<script lang="ts">
	import Byline from './Byline.svelte';
	import { coverSrc } from './art';

	// One post in a blog, news or related-posts grid.
	let {
		href,
		title,
		summary,
		date,
		cover,
		headingLevel = 3
	}: {
		href: string;
		title: string;
		summary: string;
		date: string;
		cover: string;
		headingLevel?: 2 | 3;
	} = $props();
</script>

<a class="pm-postcard" {href}>
	<img src={coverSrc(cover)} alt="" width="1280" height="720" loading="lazy" />
	<div>
		<svelte:element this={`h${headingLevel}`} class="pm-postcard-title">{title}</svelte:element>
		<Byline {date} size="sm" />
		<p>{summary}</p>
	</div>
</a>

<style>
	.pm-postcard {
		display: flex;
		flex-direction: column;
		height: 100%;
		background: #1a1a1a;
		border: 1px solid #2a2a2a;
		border-radius: 14px;
		overflow: hidden;
		color: var(--pm-fg);
		text-decoration: none;
		transition:
			border-color 0.15s,
			transform 0.15s;
	}
	.pm-postcard:hover {
		border-color: #4a3a7a;
		transform: translateY(-2px);
	}
	.pm-postcard img {
		display: block;
		width: 100%;
		aspect-ratio: 16 / 9;
		object-fit: cover;
	}
	.pm-postcard div {
		display: grid;
		gap: 12px;
		padding: 18px 20px 22px;
		align-content: start;
	}
	.pm-postcard-title {
		font-family: var(--pm-font-display);
		font-size: 19px;
		line-height: 1.22;
		letter-spacing: -0.01em;
		display: -webkit-box;
		-webkit-line-clamp: 2;
		line-clamp: 2;
		-webkit-box-orient: vertical;
		overflow: hidden;
	}
	.pm-postcard p {
		font-size: 14px;
		line-height: 1.45;
		color: var(--pm-muted);
		display: -webkit-box;
		-webkit-line-clamp: 3;
		line-clamp: 3;
		-webkit-box-orient: vertical;
		overflow: hidden;
	}
</style>
