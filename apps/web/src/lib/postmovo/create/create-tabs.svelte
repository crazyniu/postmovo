<script lang="ts">
	// The three parts of Create at the start of their toolbar; each has an
	// address of its own.
	import { resolveAppPath } from '#lib/app-path.ts';
	import { m } from '#lib/paraglide/messages.js';
	import Segmented from '../segmented.svelte';
	import { createPath } from '../shell.ts';

	let { active }: { active: 'ideas' | 'templates' | 'feeds' } = $props();
</script>

<Segmented
	value={active}
	options={[
		{ value: 'ideas', label: m.common_ideas(), href: resolveAppPath(createPath) },
		{
			value: 'templates',
			label: m.common_templates(),
			href: resolveAppPath(`${createPath}?tab=templates`)
		},
		{ value: 'feeds', label: m.preview_feeds(), href: resolveAppPath(`${createPath}?tab=feeds`) }
	]}
	label={m.common_create()}
/>
