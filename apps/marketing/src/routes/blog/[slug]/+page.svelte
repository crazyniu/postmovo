<script lang="ts">
	import { canonicalMarketingUrl } from '@openpost/social-images';
	import ArticlePage from '../../_postmovo/ArticlePage.svelte';

	let { data } = $props();
</script>

{#key data.post.slug}
	<ArticlePage
		blog
		section={{ href: '/blog', label: 'Blog' }}
		topic={data.topic}
		url={canonicalMarketingUrl(`/blog/${data.post.slug}`)}
		title={data.post.title}
		date={data.post.date}
		summary={data.post.summary}
		action={data.post.action}
		cover={data.post.cover}
		minutes={data.minutes}
		blocks={data.blocks}
		related={data.related}
	/>
{/key}
