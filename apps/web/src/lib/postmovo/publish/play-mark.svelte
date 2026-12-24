<script lang="ts">
	// PostMovo fork: the mark that tells a video's still from a picture.
	import { ProtectedIcon } from '@openpost/ui/themes/icons/index';

	let { size = 'size-4' }: { size?: string } = $props();
</script>

<span
	class="pointer-events-none absolute inset-0 grid place-items-center text-white drop-shadow"
	aria-hidden="true"><ProtectedIcon icon="play" class="{size} fill-current" /></span
>
