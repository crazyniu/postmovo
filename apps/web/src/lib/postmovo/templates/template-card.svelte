<script lang="ts">
	// One template in the library: what it is for and how it starts.
	import * as CardGrid from '@openpost/ui/components/card-grid';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';

	let {
		icon,
		title,
		text,
		onopen
	}: {
		icon: ThemeIconRole;
		title: string;
		text: string;
		onopen: () => void;
	} = $props();
</script>

<CardGrid.Item>
	<button
		type="button"
		data-cover
		dir="auto"
		class="flex items-start gap-2 text-start font-medium"
		onclick={onopen}
	>
		<ThemeIcon role={icon} class="mt-0.5 size-4 shrink-0 text-primary" />
		<span class="min-w-0 break-words">{title}</span>
	</button>
	<p dir="auto" class="line-clamp-5 break-words whitespace-pre-line text-muted-foreground">
		{text}
	</p>
</CardGrid.Item>
