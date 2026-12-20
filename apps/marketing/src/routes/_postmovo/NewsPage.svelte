<script lang="ts">
	import PostIndex from './PostIndex.svelte';
	import type { PostCardData } from './content/cards';

	let { cards }: { cards: readonly PostCardData[] } = $props();
</script>

<PostIndex
	titleStart="Check out the latest"
	titleMark="news"
	titleEnd=" and updates from PostMovo"
	subtitle="New channels, new features and what changed, in plain words."
	{cards}
	allLabel="All updates"
/>
