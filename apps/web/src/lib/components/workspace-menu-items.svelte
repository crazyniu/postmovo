<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { getAuthenticatedMediaURL } from '#lib/media-url.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { Badge } from '@openpost/ui/components/badge';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { Workspace } from '#lib/api/client.ts';
	import { getOptionalUnsavedChanges } from '#lib/unsaved-changes.svelte.ts';

	interface Props {
		touchSize?: boolean;
		onSelect?: () => void;
		onCreate?: () => void;
		/** PostMovo fork: opens the team, where a teammate is invited. */
		onInvite?: () => void;
		label?: string;
		showSettings?: boolean;
	}

	let {
		touchSize = false,
		onSelect,
		onCreate,
		onInvite,
		label = m.sidebar_switch_workspace(),
		showSettings = true
	}: Props = $props();
	// PostMovo fork: the same row as the rest of the account menu, so the names
	// line up with the labels above and below.
	const itemClass = $derived(
		touchSize ? 'min-h-11 gap-3' : 'min-h-8 gap-2 text-sm [@media(pointer:coarse)]:min-h-11'
	);
	const unsavedChanges = getOptionalUnsavedChanges();

	function initial(value: string) {
		return (Array.from(value.trim())[0] ?? 'P').toUpperCase();
	}

	function avatarURL(workspace: Pick<Workspace, 'avatar_url'>) {
		return getAuthenticatedMediaURL(workspace.avatar_url.trim());
	}

	async function switchWorkspace(workspace: Workspace) {
		if (workspace.id !== workspaceCtx.currentWorkspace?.id) {
			if (unsavedChanges && !(await unsavedChanges.confirmDiscard('workspace-switch'))) return;
			const switched = await workspaceCtx.setWorkspace(workspace);
			if (!switched) return;
		}
		onSelect?.();
	}

	function createWorkspace() {
		onSelect?.();
		onCreate?.();
	}

	function openWorkspaceSettings() {
		onSelect?.();
		goto(resolveAppPath('/settings?tab=general'));
	}
</script>

{#snippet mark(workspace: Pick<Workspace, 'name' | 'avatar_url'>)}
	{@const imageURL = avatarURL(workspace)}
	<!-- Two pixels wider than an icon on each side, so it stays readable without moving the text. -->
	<span
		data-menu-leading
		class="-mx-0.5 flex size-5 shrink-0 items-center justify-center overflow-hidden rounded bg-foreground text-[11px] leading-none font-semibold text-background"
		aria-hidden="true"
	>
		{#if imageURL}
			<img src={imageURL} alt="" class="size-full object-cover" />
		{:else}
			{initial(workspace.name)}
		{/if}
	</span>
{/snippet}

<DropdownMenu.Label>{label}</DropdownMenu.Label>
{#each workspaceCtx.workspaces as workspace (workspace.id)}
	{@const current = workspace.id === workspaceCtx.currentWorkspace?.id}
	<DropdownMenu.Item
		class={itemClass}
		aria-current={current ? 'true' : undefined}
		onSelect={() => switchWorkspace(workspace)}
	>
		{@render mark(workspace)}
		<span class="min-w-0 flex-1 truncate">{workspace.name}</span>
		{#if current}
			<ThemeIcon role="check" class="size-4 shrink-0 text-foreground" />
		{/if}
	</DropdownMenu.Item>
{/each}
<!-- PostMovo fork: closed by a smaller plan, so that nobody takes their posts for lost. -->
{#each workspaceCtx.pausedWorkspaces as workspace (workspace.id)}
	<DropdownMenu.Item class={itemClass} disabled reason={m.postmovo_mail_paused_body()}>
		{@render mark(workspace)}
		<span class="min-w-0 flex-1 truncate">{workspace.name}</span>
		<Badge variant="secondary">{m.workflows_paused()}</Badge>
	</DropdownMenu.Item>
{/each}
{#if workspaceCtx.workspaces.length === 0}
	<DropdownMenu.Item disabled class={touchSize ? 'min-h-11' : ''}>
		{m.sidebar_no_workspaces()}
	</DropdownMenu.Item>
{/if}
{#if showSettings}
	<DropdownMenu.Separator />
{/if}
{#if onInvite}
	<DropdownMenu.Item class={itemClass} onSelect={onInvite}>
		<ThemeIcon role="users" class="size-4 text-muted-foreground" />
		{m.postmovo_team_invite()}
	</DropdownMenu.Item>
{/if}
{#if onCreate}
	<DropdownMenu.Item class={itemClass} onSelect={createWorkspace}>
		<ThemeIcon role="add" class="size-4 text-muted-foreground" />
		{m.common_create_workspace()}
	</DropdownMenu.Item>
{/if}
{#if showSettings}
	<DropdownMenu.Item class={itemClass} onSelect={openWorkspaceSettings}>
		<ThemeIcon role="settings" class="size-4 text-muted-foreground" />
		{m.common_workspace_settings()}
	</DropdownMenu.Item>
{/if}
