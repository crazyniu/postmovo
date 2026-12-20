<script lang="ts">
	import PostIndex from './PostIndex.svelte';
	import { posts } from './site';
</script>

<PostIndex
	base="/blog"
	titleStart="The PostMovo blog: social media scheduling,"
	titleMark="AI agents"
	titleEnd=", and growth"
	subtitle="Guides on scheduling with AI agents, posting video to every network, and running your social media from one calendar."
	items={posts}
	allLabel="All posts"
/>
