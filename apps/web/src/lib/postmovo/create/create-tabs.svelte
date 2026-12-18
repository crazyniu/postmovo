<script lang="ts">
	// PostMovo fork: Buffer's Create tabs. Each tab is its own page view.
	import { resolveAppPath } from '#lib/app-path.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { createPath } from '../shell.ts';

	let { active }: { active: 'ideas' | 'templates' | 'feeds' } = $props();

	const tabs = [
		{ id: 'ideas', label: m.common_ideas, href: createPath },
		{ id: 'templates', label: m.common_templates, href: `${createPath}?tab=templates` },
		{ id: 'feeds', label: m.preview_feeds, href: `${createPath}?tab=feeds` }
	] as const;
</script>

<nav aria-label={m.common_create()} class="flex items-center gap-1 border-b">
	{#each tabs as tab (tab.id)}
		<a
			href={resolveAppPath(tab.href)}
			aria-current={active === tab.id ? 'page' : undefined}
			class={[
				'-mb-px inline-flex min-h-11 items-center border-b-2 px-3 text-sm font-medium transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none',
				active === tab.id
					? 'border-primary text-foreground'
					: 'border-transparent text-muted-foreground hover:text-foreground'
			]}>{tab.label()}</a
		>
	{/each}
</nav>
