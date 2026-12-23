<script lang="ts">
	import PostIndex from './PostIndex.svelte';
	import type { PostCardData } from './content/cards';
	import type { ListPages } from './pages';

	let { cards, pages }: { cards: readonly PostCardData[]; pages: ListPages } = $props();
</script>

{#if pages.current === 1}
	<PostIndex
		blog
		search
		titleStart="The PostMovo blog: social media scheduling,"
		titleMark="AI agents"
		titleEnd=", and growth"
		subtitle="Guides on scheduling with AI agents, posting video to every network, and running your social media from one calendar."
		{cards}
		{pages}
		allLabel="All posts"
	/>
{:else}
	<PostIndex
		blog
		featured={false}
		eyebrow={{ href: '/blog', label: 'PostMovo blog' }}
		titleStart="All posts"
		subtitle="Guides on scheduling with AI agents, posting video to every network, and running your social media from one calendar."
		{cards}
		{pages}
	/>
{/if}
