<script lang="ts">
	// PostMovo fork: one template in the library, its title over the start of
	// its text.
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';

	let {
		icon,
		title,
		text,
		onopen
	}: { icon: ThemeIconRole; title: string; text: string; onopen: () => void } = $props();
</script>

<button
	type="button"
	class="grid content-start gap-2 rounded-xl border bg-card p-4 text-start transition-colors hover:border-primary/50 focus-visible:outline-2 focus-visible:outline-ring"
	onclick={onopen}
>
	<span class="grid size-8 place-items-center rounded-lg bg-primary/10 text-primary">
		<ThemeIcon role={icon} class="size-4" />
	</span>
	<span class="font-medium">{title}</span>
	<span class="line-clamp-3 text-sm break-words text-muted-foreground"
		>{text.replace(/\s*\n\s*/g, ' ')}</span
	>
</button>
