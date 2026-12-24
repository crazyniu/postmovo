<script lang="ts">
	// PostMovo fork: the mark that tells a video's still from a picture, as
	// readable on a bright still as on a dark one.
	import { ProtectedIcon } from '@openpost/ui/themes/icons/index';

	/** Of the disc, in pixels. The sign is half as large. */
	let { size = 24 }: { size?: number } = $props();
</script>

<span class="pointer-events-none absolute inset-0 grid place-items-center" aria-hidden="true">
	<span
		class="grid place-items-center rounded-full bg-black/55 text-white"
		style:width="{size}px"
		style:height="{size}px"><ProtectedIcon icon="play" class="size-1/2 fill-current" /></span
	>
</span>
