<script lang="ts">
	import McpPage from '../../_postmovo/McpPage.svelte';

	let { data } = $props();
</script>

<McpPage texts={data.texts} />
