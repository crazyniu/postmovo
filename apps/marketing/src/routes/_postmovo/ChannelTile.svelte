<script lang="ts">
	import Store from '@lucide/svelte/icons/store';
	import PlatformGlyph from '../_components/PlatformGlyph.svelte';
	import { channelColor } from './site';

	let {
		platform,
		size = 26,
		class: className = ''
	}: { platform: string; size?: number; class?: string } = $props();
</script>

<span
	class="pm-tile {className}"
	style:width="{size}px"
	style:height="{size}px"
	style:background={channelColor(platform)}
	aria-hidden="true"
>
	{#if platform === 'googlebusiness'}
		<Store class="pm-tile-glyph" style="fill:none" />
	{:else}
		<PlatformGlyph {platform} class="pm-tile-glyph" />
	{/if}
</span>
