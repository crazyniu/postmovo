<script lang="ts">
	import { canonicalMarketingUrl } from '@openpost/social-images';
	import ArticlePage from '../../_postmovo/ArticlePage.svelte';

	let { data } = $props();
</script>

{#key data.item.slug}
	<ArticlePage
		section={{ href: '/news', label: 'News' }}
		url={canonicalMarketingUrl(`/news/${data.item.slug}`)}
		title={data.item.title}
		date={data.item.date}
		summary={data.item.summary}
		cover={data.item.cover}
		minutes={data.minutes}
		author={data.author}
		blocks={data.blocks}
		related={data.related}
	/>
{/key}
