<script lang="ts">
	// PostMovo fork: a tag as a small chip with its colour dot.
	import { tagHex } from './tags.ts';

	let { name, color }: { name: string; color: string } = $props();
</script>

<span
	class="inline-flex max-w-full items-center gap-1.5 rounded-full border px-2 py-0.5 text-xs text-foreground"
>
	<i class="size-2 shrink-0 rounded-full" style:background={tagHex(color)}></i>
	<span class="truncate">{name}</span>
</span>
