<script lang="ts">
	import AgentPage from '../../_postmovo/AgentPage.svelte';

	let { data } = $props();
</script>

{#key data.agent.slug}
	<AgentPage agent={data.agent} setup={data.setup} guides={data.guides} />
{/key}
