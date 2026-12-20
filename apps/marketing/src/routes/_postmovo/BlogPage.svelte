<script lang="ts">
	import PostIndex from './PostIndex.svelte';
	import type { PostCardData } from './content/cards';

	let { cards }: { cards: readonly PostCardData[] } = $props();
</script>

<PostIndex
	blog
	search
	titleStart="The PostMovo blog: social media scheduling,"
	titleMark="AI agents"
	titleEnd=", and growth"
	subtitle="Guides on scheduling with AI agents, posting video to every network, and running your social media from one calendar."
	{cards}
	allLabel="All posts"
/>
