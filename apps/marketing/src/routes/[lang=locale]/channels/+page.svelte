<script lang="ts">
	import ChannelsPage from '../../_postmovo/ChannelsPage.svelte';

	let { data } = $props();
</script>

<ChannelsPage texts={data.texts} />
