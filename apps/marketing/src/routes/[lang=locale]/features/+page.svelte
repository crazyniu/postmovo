<script lang="ts">
	import FeaturesHubPage from '../../_postmovo/FeaturesHubPage.svelte';

	let { data } = $props();
</script>

<FeaturesHubPage content={data.content} texts={data.texts} />
