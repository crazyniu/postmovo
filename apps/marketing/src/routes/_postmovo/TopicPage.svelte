<script lang="ts">
	import PostIndex from './PostIndex.svelte';
	import type { PostCardData } from './content/cards';
	import type { PostmovoTopic } from './site';

	// Every blog post in one topic.
	let { topic, cards }: { topic: PostmovoTopic; cards: readonly PostCardData[] } = $props();
</script>

<PostIndex
	blog
	featured={false}
	eyebrow={{ href: '/blog', label: 'PostMovo blog' }}
	titleStart={topic.title}
	subtitle={topic.description}
	{cards}
	allLabel="{cards.length} {cards.length === 1 ? 'article' : 'articles'}"
/>
