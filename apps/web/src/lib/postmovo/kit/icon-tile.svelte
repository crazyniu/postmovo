<script lang="ts">
	// Stands for a key, a log entry or another thing without a picture.
	import type { ThemeIconRole } from '@openpost/ui/themes/index';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';

	let { icon }: { icon: ThemeIconRole } = $props();
</script>

<span data-slot="icon-tile"><ThemeIcon role={icon} class="size-5" /></span>
