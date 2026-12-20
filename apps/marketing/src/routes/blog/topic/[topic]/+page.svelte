<script lang="ts">
	import TopicPage from '../../../_postmovo/TopicPage.svelte';

	let { data } = $props();
</script>

{#key data.topic.slug}
	<TopicPage topic={data.topic} cards={data.cards} />
{/key}
