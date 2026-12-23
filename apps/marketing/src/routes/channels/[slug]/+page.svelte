<script lang="ts">
	import ChannelPage from '../../_postmovo/ChannelPage.svelte';

	let { data } = $props();
</script>

{#key data.channel.slug}
	<ChannelPage channel={data.channel} texts={data.texts} guides={data.guides} />
{/key}
