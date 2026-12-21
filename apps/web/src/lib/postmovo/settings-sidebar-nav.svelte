<script lang="ts">
	// PostMovo fork: Buffer's Settings menu. On /settings it takes the place of
	// the app navigation in the sidebar; the arrow returns to the page Settings
	// was opened from.
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import * as Sidebar from '@openpost/ui/components/sidebar';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { m } from '#lib/paraglide/messages.js';
	import {
		getSettingsDestinations,
		normalizeSettingsTab,
		settingsDestinationIcons
	} from '#lib/settings-navigation.ts';
	import { Zap } from '@lucide/svelte';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { createPlanStanding } from './billing/plan-standing.svelte.ts';
	import { createSettingsAccess } from './settings-access.svelte.ts';
	import { settingsRailGroups } from './settings-groups.ts';

	let { backHref, onNavigate }: { backHref: string; onNavigate?: () => void } = $props();

	const access = createSettingsAccess();
	const plan = createPlanStanding(() => workspaceCtx.currentWorkspace?.id ?? '');
	// Buffer marks what the Free plan leaves out, and counts the channels.
	const paidOnly = $derived(
		new Set(
			!plan.enabled
				? []
				: [
						...(plan.plan === 'team' ? [] : ['members']),
						...(plan.plan === 'free' ? ['channel-groups'] : [])
					]
		)
	);
	const groups = $derived(settingsRailGroups(getSettingsDestinations(access.current)));
	const active = $derived(
		normalizeSettingsTab(
			page.url.searchParams.get('tab') || page.url.hash.replace(/^#/, '') || null,
			access.current
		)
	);
</script>

<Sidebar.Group class="pt-0" data-testid="settings-sidebar-nav">
	<Sidebar.Menu>
		<Sidebar.MenuItem>
			<Sidebar.MenuButton
				size="lg"
				class="text-base font-semibold"
				tooltipContent={m.common_back()}
				onclick={() => {
					onNavigate?.();
					void goto(resolveAppPath(backHref));
				}}
				aria-label={m.common_back()}
				data-testid="settings-back"
			>
				<ThemeIcon role="arrow-left" class="size-4" />
				<span>{m.common_settings()}</span>
			</Sidebar.MenuButton>
		</Sidebar.MenuItem>
	</Sidebar.Menu>
</Sidebar.Group>
<nav aria-label={m.settings_groups_label()} class="contents">
	{#each groups as group (group.id)}
		<Sidebar.Group class="py-1">
			<Sidebar.GroupLabel>{group.label}</Sidebar.GroupLabel>
			<Sidebar.Menu>
				{#each group.entries as entry (entry.id)}
					<Sidebar.MenuItem>
						<Sidebar.MenuButton
							isActive={active === entry.id}
							tooltipContent={entry.label}
							data-settings-tab={entry.id}
						>
							{#snippet child({ props })}
								<a
									{...props}
									href={resolveAppPath(`/settings?tab=${entry.id}`)}
									aria-current={active === entry.id ? 'page' : undefined}
									onclick={() => onNavigate?.()}
								>
									<ThemeIcon role={settingsDestinationIcons[entry.id]} class="size-4 shrink-0" />
									<span class="truncate">{entry.label}</span>
									{#if entry.id === 'channels' && plan.usedChannels !== undefined}
										<span class="ms-auto text-xs text-muted-foreground tabular-nums"
											>{plan.usedChannels}</span
										>
									{:else if paidOnly.has(entry.id)}
										<span
											class="ms-auto grid size-5 shrink-0 place-items-center rounded-md bg-primary/10 text-primary"
											title={m.postmovo_plan_x_paid()}
											data-testid="settings-paid-mark"
										>
											<Zap class="size-3" aria-hidden="true" />
											<span class="sr-only">{m.postmovo_plan_x_paid()}</span>
										</span>
									{/if}
								</a>
							{/snippet}
						</Sidebar.MenuButton>
					</Sidebar.MenuItem>
				{/each}
			</Sidebar.Menu>
		</Sidebar.Group>
	{/each}
</nav>
