<script lang="ts" generics="T extends string">
	import { goto } from '$app/navigation';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { Zap } from '@lucide/svelte';
	import { formatUnreadBadge } from '#lib/query/inbox.ts';
	import { m } from '#lib/paraglide/messages.js';

	interface PageTab {
		id: T;
		href: string;
		label: string;
		/** Unread or pending items, shown as a badge when above zero. */
		count?: number;
		/** How many items the tab holds, shown quietly even at zero; null keeps the place until it is known. */
		total?: number | null;
		/** Why the tab's content needs a bigger plan; marks the tab. */
		locked?: string;
		testId?: string;
	}

	interface Props {
		tabs: PageTab[];
		active: T;
		label: string;
		testId?: string;
	}

	let { tabs, active, label, testId }: Props = $props();

	function navigate(event: MouseEvent, href: string) {
		if (event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey)
			return;
		event.preventDefault();
		void goto(resolveAppPath(href));
	}
</script>

<!-- Route-backed peers of the shared Tabs primitive. Both follow the same theme recipe. -->
<nav aria-label={label} data-testid={testId} data-slot="tabs-list" class="flex min-w-0 gap-1">
	{#each tabs as tab (tab.id)}
		<a
			href={resolveAppPath(tab.href)}
			data-slot="tabs-trigger"
			data-state={active === tab.id ? 'active' : 'inactive'}
			data-testid={tab.testId}
			data-cuelume-toggle="toggle"
			onclick={(event) => navigate(event, tab.href)}
			class="relative inline-flex min-h-11 min-w-11 shrink-0 items-center justify-center text-muted-foreground transition-colors hover:text-foreground max-sm:px-1.5!"
			aria-current={active === tab.id ? 'page' : undefined}
			aria-label={tab.count
				? m.nav_unread_label({ label: tab.label, count: tab.count })
				: undefined}
		>
			{tab.label}
			{#if tab.count}
				<span
					class="ms-1.5 min-w-5 rounded-full bg-primary px-1.5 py-0.5 text-center text-[10px] leading-none font-semibold text-primary-foreground tabular-nums"
					aria-hidden="true">{formatUnreadBadge(tab.count)}</span
				>
			{/if}
			{#if tab.locked}
				<span
					class="ms-1.5 grid size-5 place-items-center rounded-md bg-primary/10 text-primary"
					title={tab.locked}
				>
					<Zap class="size-3" aria-hidden="true" />
				</span>
			{:else if tab.total !== undefined}
				<span
					class={[
						'ms-1.5 rounded-full bg-muted px-1.5 text-xs font-medium tabular-nums max-sm:ms-1',
						tab.total === null ? 'text-transparent' : 'text-muted-foreground'
					]}
					aria-hidden={tab.total === null || undefined}>{tab.total ?? 0}</span
				>
			{/if}
		</a>
	{/each}
</nav>
