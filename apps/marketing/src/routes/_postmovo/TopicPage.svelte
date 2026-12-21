<script lang="ts">
	import PostIndex from './PostIndex.svelte';
	import type { PostCardData } from './content/cards';
	import type { PostmovoTopic } from './site';

	// Every blog post in one topic. The heading over the list names the topic, not a count.
	let { topic, cards }: { topic: PostmovoTopic; cards: readonly PostCardData[] } = $props();
</script>

<PostIndex
	blog
	featured={false}
	eyebrow={{ href: '/blog', label: 'PostMovo blog' }}
	titleStart={topic.title}
	subtitle={topic.description}
	{cards}
	allLabel="{topic.name} articles"
/>
