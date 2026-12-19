<script lang="ts">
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
	<PlatformGlyph {platform} class="pm-tile-glyph" />
</span>
