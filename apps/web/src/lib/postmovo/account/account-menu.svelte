<script lang="ts">
	// PostMovo fork: the account menu, opened from the button at the bottom of
	// the sidebar: who you are, the workspaces, then notifications, billing,
	// settings and the appearance, and signing out last.
	import { Moon, SlidersHorizontal, Sun } from '@lucide/svelte';
	import { goto } from '$app/navigation';
	import { mode, setMode } from 'mode-watcher';
	import { get } from 'svelte/store';
	import * as Avatar from '@openpost/ui/components/avatar';
	import { monogramFor } from '@openpost/ui/components/avatar/monogram.js';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';
	import { isConfinedApprover } from '#lib/app-navigation.ts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import WorkspaceMenuItems from '#lib/components/workspace-menu-items.svelte';
	import { getAuthenticatedMediaURL } from '#lib/media-url.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { canInstallApp, installApp } from '#lib/pwa/install.ts';
	import { auth } from '#lib/stores/auth.ts';
	import { notificationInbox } from '#lib/stores/notifications.svelte.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { showToast } from '#lib/toast.ts';
	import { createPlanStanding, planName } from '../billing/plan-standing.svelte.ts';

	interface Props {
		onNavigate: () => void;
		onCreateWorkspace: () => void;
	}

	let { onNavigate, onCreateWorkspace }: Props = $props();

	const CHANGES_URL = 'https://postmovo.com/news';

	const user = $derived($auth.user);
	const avatar = $derived(getAuthenticatedMediaURL(user?.avatar_url?.trim() ?? ''));
	const workspace = $derived(workspaceCtx.currentWorkspace);
	const plan = createPlanStanding(() => workspace?.id ?? '');
	const managesBilling = $derived(
		(workspace?.organization_role === 'owner' || workspace?.organization_role === 'admin') &&
			plan.enabled
	);
	const unread = $derived(notificationInbox.snapshot(workspace?.id ?? '').unreadCount);
	const dark = $derived(mode.current === 'dark');

	function open(path: string) {
		onNavigate();
		void goto(resolveAppPath(path));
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

	const itemClass = 'min-h-8 gap-2 text-sm [@media(pointer:coarse)]:min-h-11';
</script>

{#snippet row(icon: ThemeIconRole, label: string, path: string)}
	<DropdownMenu.Item class={itemClass} onSelect={() => open(path)}>
		<ThemeIcon role={icon} class="size-4 text-muted-foreground" />{label}
	</DropdownMenu.Item>
{/snippet}

<div class="flex min-w-0 items-center gap-2 px-2 py-1.5" data-testid="account-menu-identity">
	<Avatar.Root class="size-6 rounded-[6px] after:rounded-[6px]">
		{#if avatar}<Avatar.Image src={avatar} alt="" class="rounded-[6px]" />{/if}
		<Avatar.Fallback class="rounded-[6px] bg-foreground text-[10px] font-semibold text-background"
			>{monogramFor(user?.display_name || user?.email || '')}</Avatar.Fallback
		>
	</Avatar.Root>
	<span class="min-w-0 truncate text-sm">{user?.email}</span>
</div>
<DropdownMenu.Separator />
<WorkspaceMenuItems
	label={m.common_workspaces()}
	onSelect={onNavigate}
	onInvite={isConfinedApprover(workspace) ? undefined : () => open('/members')}
	onCreate={onCreateWorkspace}
	showSettings={false}
/>
<DropdownMenu.Separator />
{#if managesBilling && !plan.paid}
	<DropdownMenu.Item
		class={itemClass}
		onSelect={() => open('/settings?tab=plans')}
		data-testid="account-menu-upgrade"
	>
		<ThemeIcon role="launch" class="size-4 text-muted-foreground" />
		<!-- Two short texts on one line, or the second below the first. -->
		<span class="flex min-w-0 flex-1 flex-wrap items-center justify-between gap-x-3">
			<span>{plan.plan === 'none' ? m.postmovo_plan_choose() : m.postmovo_plan_upgrade()}</span>
			{#if plan.trialActive}
				<span class="text-xs text-muted-foreground"
					>{plan.trialDaysLeft > 1
						? m.postmovo_usage_trial({ plan: planName(plan.plan), days: plan.trialDaysLeft })
						: m.postmovo_usage_trial_one({ plan: planName(plan.plan) })}</span
				>
			{/if}
		</span>
	</DropdownMenu.Item>
{/if}
<DropdownMenu.Item
	class={itemClass}
	onSelect={() => open('/inbox/notifications')}
	data-testid="account-menu-notifications"
>
	<ThemeIcon role="notification" class="size-4 text-muted-foreground" />{m.common_notifications()}
	{#if unread > 0}
		<span
			class="ms-auto rounded-full bg-primary px-1.5 text-xs font-semibold text-primary-foreground tabular-nums"
			aria-label={unread === 1
				? m.notifications_unread_count_one()
				: m.notifications_unread_count({ count: unread })}>{unread > 99 ? '99+' : unread}</span
		>
	{/if}
</DropdownMenu.Item>
{#if managesBilling}
	{@render row('billing', m.postmovo_settings_billing(), '/settings?tab=plans')}
{/if}
<DropdownMenu.Item class={itemClass} onSelect={() => open('/settings')}>
	<SlidersHorizontal class="size-4 text-muted-foreground" />{m.common_settings()}
</DropdownMenu.Item>
<DropdownMenu.Item class={itemClass} onSelect={() => setMode(dark ? 'light' : 'dark')}>
	{#if dark}
		<Sun class="size-4 text-muted-foreground" />{m.postmovo_nav_light_mode()}
	{:else}
		<Moon class="size-4 text-muted-foreground" />{m.postmovo_nav_dark_mode()}
	{/if}
</DropdownMenu.Item>
<DropdownMenu.Item
	class={itemClass}
	onSelect={() => window.open(CHANGES_URL, '_blank', 'noopener')}
>
	<ThemeIcon role="sparkles" class="size-4 text-muted-foreground" />{m.postmovo_whats_new()}
</DropdownMenu.Item>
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
<DropdownMenu.Separator />
<DropdownMenu.Item
	variant="destructive"
	class={itemClass}
	onSelect={signOut}
	data-testid="account-menu-sign-out"
>
	<ThemeIcon role="logout" class="size-4" />{m.common_sign_out()}
</DropdownMenu.Item>
