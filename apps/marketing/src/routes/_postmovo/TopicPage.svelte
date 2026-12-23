<script lang="ts">
	import PostIndex from './PostIndex.svelte';
	import type { PostCardData } from './content/cards';
	import type { ListPages } from './pages';
	import type { PostmovoTopic } from './site';

	// One page of the blog posts in one topic. The heading over the list names the topic, not a count.
	let {
		topic,
		cards,
		pages
	}: { topic: PostmovoTopic; cards: readonly PostCardData[]; pages: ListPages } = $props();
</script>

<PostIndex
	blog
	featured={false}
	eyebrow={{ href: '/blog', label: 'PostMovo blog' }}
	titleStart={topic.title}
	subtitle={topic.description}
	{cards}
	{pages}
	allLabel="{topic.name} articles"
/>
