<script lang="ts">
	import ArticlePage from '../../_postmovo/ArticlePage.svelte';

	let { data } = $props();
</script>

{#key data.item.slug}
	<ArticlePage
		section={{ href: '/news', label: 'All news' }}
		title={data.item.title}
		date={data.item.date}
		summary={data.item.summary}
		cover={data.item.cover}
		blocks={data.blocks}
		related={data.related}
	/>
{/key}
