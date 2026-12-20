<script lang="ts">
	import PostIndex from './PostIndex.svelte';
	import { news } from './site';
</script>

<PostIndex
	base="/news"
	titleStart="Check out the latest"
	titleMark="news"
	titleEnd=" and updates from PostMovo"
	subtitle="New channels, new features and what changed, in plain words."
	items={news}
	allLabel="All updates"
/>
