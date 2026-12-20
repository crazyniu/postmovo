<script lang="ts">
	// PostMovo fork: Buffer's account menu, opened from the workspace button at
	// the bottom of the sidebar. Who you are and your plan first, then Settings,
	// Channels, billing and help, the developer tools, workspaces and sign out.
	import { goto } from '$app/navigation';
	import { get } from 'svelte/store';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';
	import WorkspaceMenuItems from '#lib/components/workspace-menu-items.svelte';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { canInstallApp, installApp } from '#lib/pwa/install.ts';
	import { FEEDBACK_SHORTCUT, formatShortcut } from '#lib/shortcuts.ts';
	import { auth } from '#lib/stores/auth.ts';
	import { ui } from '#lib/stores/ui.svelte.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { showToast } from '#lib/toast.ts';
	import { createPlanStanding } from '../billing/plan-standing.svelte.ts';

	interface Props {
		/** Channels connected in the current workspace. */
		channelCount: number;
		onNavigate: () => void;
		onCreateWorkspace: () => void;
	}

	let { channelCount, onNavigate, onCreateWorkspace }: Props = $props();

	const HELP_URL = 'https://postmovo.com/docs/';
	const SUPPORT_URL = 'mailto:support@postmovo.com';
	const CHANGES_URL = 'https://github.com/crazyniu/postmovo/releases';

	const workspace = $derived(workspaceCtx.currentWorkspace);
	const plan = createPlanStanding(() => workspace?.id ?? '');
	const managesBilling = $derived(
		(workspace?.organization_role === 'owner' || workspace?.organization_role === 'admin') &&
			plan.canManageBilling
	);
	const planLabel = $derived(plan.standing.name ?? m.postmovo_plan_free());
	const channels = $derived(plan.billedChannels ?? channelCount);

	const rows = $derived<{ icon: ThemeIconRole; label: string; tab: string; shown: boolean }[]>([
		{ icon: 'settings', label: m.common_settings(), tab: '', shown: true },
		{ icon: 'plugin', label: m.postmovo_sidebar_channels(), tab: 'channels', shown: true },
		{
			icon: 'billing',
			label: m.postmovo_settings_billing(),
			tab: 'plans',
			shown: managesBilling
		}
	]);

	function open(tab: string) {
		onNavigate();
		void goto(resolveAppPath(tab ? `/settings?tab=${tab}` : '/settings'));
	}

	async function signOut() {
		const route = `${window.location.pathname}${window.location.search}`;
		onNavigate();
		if (
			!(await auth.logout()) ||
			get(auth).user ||
			`${window.location.pathname}${window.location.search}` !== route
		)
			return;
		await goto(resolveAppPath('/login'));
	}

	const itemClass = 'min-h-9 gap-3 [@media(pointer:coarse)]:min-h-11';
</script>

<div class="grid gap-0.5 px-2 pt-2 pb-1" data-testid="account-menu-identity">
	<span class="truncate text-xs text-muted-foreground">{$auth.user?.email}</span>
	<span class="mt-2 truncate text-sm font-semibold">{workspace?.organization_name}</span>
	<span class="truncate text-xs text-muted-foreground"
		>{m.postmovo_plan_summary({ plan: planLabel, count: channels })}</span
	>
</div>
{#if managesBilling && !plan.standing.paid}
	<DropdownMenu.Item
		class="mx-1 my-1.5 min-h-9 justify-center gap-2 rounded-lg border font-medium [@media(pointer:coarse)]:min-h-11"
		onSelect={() => open('plans')}
		data-testid="account-menu-upgrade"
	>
		<ThemeIcon role="launch" class="size-4" />{m.postmovo_plan_upgrade()}
	</DropdownMenu.Item>
{/if}
<DropdownMenu.Separator />
{#each rows.filter((row) => row.shown) as row (row.tab)}
	<DropdownMenu.Item class={itemClass} onSelect={() => open(row.tab)}>
		<ThemeIcon role={row.icon} class="size-4 text-muted-foreground" />{row.label}
	</DropdownMenu.Item>
{/each}
<DropdownMenu.Sub>
	<DropdownMenu.SubTrigger class={itemClass}>
		<ThemeIcon role="help" class="size-4 text-muted-foreground" />{m.postmovo_help_support()}
	</DropdownMenu.SubTrigger>
	<DropdownMenu.SubContent class="w-56">
		<DropdownMenu.Item
			class={itemClass}
			onSelect={() => window.open(HELP_URL, '_blank', 'noopener')}
			>{m.postmovo_help_center()}</DropdownMenu.Item
		>
		<DropdownMenu.Item class={itemClass} onSelect={() => (window.location.href = SUPPORT_URL)}
			>{m.app_error_support()}</DropdownMenu.Item
		>
		<DropdownMenu.Item
			class={itemClass}
			onSelect={() => window.open(CHANGES_URL, '_blank', 'noopener')}
			>{m.postmovo_whats_new()}</DropdownMenu.Item
		>
		<DropdownMenu.Item
			class={itemClass}
			onSelect={() => {
				onNavigate();
				ui.openFeedback();
			}}
		>
			{m.feedback_open()}
			<DropdownMenu.Shortcut>{formatShortcut(FEEDBACK_SHORTCUT)}</DropdownMenu.Shortcut>
		</DropdownMenu.Item>
	</DropdownMenu.SubContent>
</DropdownMenu.Sub>
<DropdownMenu.Separator />
<DropdownMenu.Item class={itemClass} onSelect={() => open('developer')}>
	<ThemeIcon role="code" class="size-4 text-muted-foreground" />{m.postmovo_settings_api()}
</DropdownMenu.Item>
<DropdownMenu.Item class={itemClass} onSelect={() => open('integrations')}>
	<ThemeIcon role="sparkles" class="size-4 text-muted-foreground" />{m.postmovo_apps_integrations()}
</DropdownMenu.Item>
<DropdownMenu.Separator />
<WorkspaceMenuItems onCreate={onCreateWorkspace} onSelect={onNavigate} showSettings={false} />
<DropdownMenu.Separator />
{#if $canInstallApp}
	<DropdownMenu.Item
		class={itemClass}
		onSelect={() => {
			onNavigate();
			void installApp().catch(() => showToast(m.pwa_install_failed(), 'error'));
		}}
	>
		<ThemeIcon role="download" class="size-4 text-muted-foreground" />{m.pwa_install_action()}
	</DropdownMenu.Item>
{/if}
<DropdownMenu.Item class={itemClass} onSelect={signOut} data-testid="account-menu-sign-out">
	<ThemeIcon role="logout" class="size-4 text-muted-foreground" />{m.common_sign_out()}
</DropdownMenu.Item>
