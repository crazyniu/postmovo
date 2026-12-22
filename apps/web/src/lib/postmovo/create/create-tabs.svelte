<script lang="ts">
	// PostMovo fork: Buffer's Create tabs. Each tab is its own page view.
	import PageTabs from '#lib/components/page-tabs.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { createPath } from '../shell.ts';

	let { active }: { active: 'ideas' | 'templates' | 'feeds' } = $props();
</script>

<PageTabs
	{active}
	label={m.common_create()}
	tabs={[
		{ id: 'ideas', href: createPath, label: m.common_ideas() },
		{ id: 'templates', href: `${createPath}?tab=templates`, label: m.common_templates() },
		{ id: 'feeds', href: `${createPath}?tab=feeds`, label: m.preview_feeds() }
	]}
/>
