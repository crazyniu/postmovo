<script lang="ts">
	import ArticlePage from '../../_postmovo/ArticlePage.svelte';

	let { data } = $props();
</script>

{#key data.post.slug}
	<ArticlePage
		section={{ href: '/blog', label: 'All posts' }}
		title={data.post.title}
		date={data.post.date}
		summary={data.post.summary}
		tag={data.post.tag}
		cover={data.post.cover}
		blocks={data.blocks}
		related={data.related}
	/>
{/key}
