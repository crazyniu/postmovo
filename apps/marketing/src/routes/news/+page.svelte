<script lang="ts">
	import NewsPage from '../_postmovo/NewsPage.svelte';

	let { data } = $props();
</script>

<NewsPage cards={data.cards} />
