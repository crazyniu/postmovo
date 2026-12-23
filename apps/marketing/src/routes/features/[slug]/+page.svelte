<script lang="ts">
	import FeaturePage from '../../_postmovo/FeaturePage.svelte';

	let { data } = $props();
</script>

{#key data.feature.slug}
	<FeaturePage
		feature={data.feature}
		content={data.content}
		texts={data.texts}
		guides={data.guides}
	/>
{/key}
