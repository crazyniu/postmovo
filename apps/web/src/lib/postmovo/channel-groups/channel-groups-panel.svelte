<script lang="ts">
	// PostMovo fork: Settings › Channel groups, Buffer's named sets of channels
	// that the composer picks in one step. They are upstream Social Sets; a
	// group's saved formats and settings stay with the channels that remain.
	import { createQuery } from '@tanstack/svelte-query';
	import { workspaceAccountsQueryOptions } from '@openpost/query-catalog';
	import { Button } from '@openpost/ui/components/button';
	import { Checkbox } from '@openpost/ui/components/checkbox';
	import * as Dialog from '@openpost/ui/components/dialog';
	import { Input } from '@openpost/ui/components/input';
	import { Label } from '@openpost/ui/components/label';
	import { Skeleton } from '@openpost/ui/components/skeleton';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { destinationAccountLabel } from '#lib/components/account-presentation.ts';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { queryAPI } from '#lib/query/api.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import PaidFeatureNotice from '../billing/paid-feature-notice.svelte';
	import { planDialog } from '../billing/plan-dialog-state.svelte.ts';
	import { createPlanStanding } from '../billing/plan-standing.svelte.ts';
	import { channelGroupsQueryOptions, deleteChannelGroup, saveChannelGroup } from './api.ts';
	import { groupAccountIds, type ChannelGroup } from './groups.ts';

	const workspaceId = $derived(workspaceCtx.currentWorkspace?.id ?? '');
	const canEdit = $derived(workspaceCtx.currentWorkspace?.can_edit === true);
	// As Buffer: the Free plan keeps the groups it has, and new ones come with
	// a paid plan or the trial.
	const plan = createPlanStanding(() => workspaceId);
	const paidOnly = $derived(plan.enabled && plan.plan === 'free');
	function newGroup() {
		if (paidOnly) planDialog.show();
		else openEditor();
	}
	const groups = createQuery(() => channelGroupsQueryOptions(workspaceId));
	const accountsQuery = createQuery(() => workspaceAccountsQueryOptions(queryAPI, workspaceId));
	const list = $derived(groups.data ?? []);
	const accounts = $derived(
		(accountsQuery.data ?? []).filter((account) => account.platform !== 'whatsapp')
	);
	const accountById = $derived(new Map(accounts.map((account) => [account.id, account])));

	let editorOpen = $state(false);
	let editing = $state.raw<ChannelGroup>();
	let name = $state('');
	let chosen = $state<string[]>([]);
	let busy = $state(false);
	let failure = $state('');
	let deleting = $state.raw<ChannelGroup>();
	let deleteOpen = $state(false);

	function members(group: ChannelGroup) {
		return groupAccountIds(group).flatMap((id) => accountById.get(id) ?? []);
	}

	function openEditor(group?: ChannelGroup) {
		editing = group;
		name = group?.name ?? '';
		// Channels removed from the workspace drop out when the group is saved.
		chosen = group ? groupAccountIds(group).filter((id) => accountById.has(id)) : [];
		failure = '';
		editorOpen = true;
	}

	function choose(id: string, on: boolean) {
		chosen = on
			? accounts
					.filter((account) => account.id === id || chosen.includes(account.id))
					.map((a) => a.id)
			: chosen.filter((existing) => existing !== id);
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		if (busy || !name.trim() || !chosen.length) return;
		busy = true;
		failure = '';
		try {
			await saveChannelGroup(workspaceId, editing, name.trim(), chosen);
			editorOpen = false;
		} catch (cause) {
			failure = toUserMessage(cause, m.postmovo_groups_save_failed());
		} finally {
			busy = false;
		}
	}

	async function confirmDelete(): Promise<DestructiveActionOutcome> {
		const group = deleting;
		if (!group) return { ok: false };
		try {
			await deleteChannelGroup(workspaceId, group.id);
			return { ok: true };
		} catch (cause) {
			return { ok: false, message: toUserMessage(cause, m.postmovo_groups_save_failed()) };
		}
	}
</script>

{#if paidOnly}
	<PaidFeatureNotice
		title={m.postmovo_paid_groups_title()}
		body={m.postmovo_paid_groups_body()}
		trialAvailable={plan.trialAvailable}
		canManage={plan.canManage}
	/>
{/if}
<div class="mb-6 flex flex-wrap items-start gap-3">
	<p class="min-w-0 flex-1 text-sm text-muted-foreground">{m.postmovo_groups_intro()}</p>
	{#if canEdit && list.length && accounts.length}
		<Button variant="focal" onclick={newGroup}>
			<ThemeIcon role="add" class="size-4" />{m.postmovo_ideas_new_group()}
		</Button>
	{/if}
</div>

{#if groups.isPending || accountsQuery.isPending}
	<div class="grid gap-2">
		{#each [0, 1, 2] as row (row)}<Skeleton class="h-16 w-full" />{/each}
	</div>
{:else if groups.error}
	<InlineNotice
		tone="error"
		message={toUserMessage(groups.error, m.postmovo_groups_load_failed())}
	/>
{:else if !list.length}
	<div
		class="grid justify-items-center gap-3 rounded-xl border border-dashed px-6 py-12 text-center"
	>
		<ThemeIcon role="layout" class="size-8 text-muted-foreground" />
		<p class="font-medium">{m.postmovo_groups_empty()}</p>
		<p class="max-w-sm text-sm text-muted-foreground">{m.postmovo_groups_empty_hint()}</p>
		{#if canEdit && accounts.length}
			<Button variant="focal" onclick={newGroup}>
				<ThemeIcon role="add" class="size-4" />{m.postmovo_ideas_new_group()}
			</Button>
		{/if}
	</div>
{:else}
	<ul class="divide-y rounded-xl border" data-testid="channel-groups">
		{#each list as group (group.id)}
			{@const channels = members(group)}
			<li class="flex items-center gap-3 px-4 py-3">
				<div class="min-w-0 flex-1">
					<p class="font-medium break-words">{group.name}</p>
					<div class="mt-1.5 flex flex-wrap items-center gap-1.5">
						{#each channels as account (account.id)}
							<span title={destinationAccountLabel(account)}>
								<SocialAccountAvatar
									name={account.account_username || account.slug}
									platform={account.platform}
									avatarUrl={account.account_avatar_url}
									size="sm"
								/>
							</span>
						{/each}
					</div>
				</div>
				{#if canEdit}
					<Button
						size="icon-sm"
						variant="ghost"
						class="[@media(pointer:coarse)]:size-11"
						aria-label={m.activity_edit_post({ title: group.name })}
						title={m.common_edit()}
						onclick={() => openEditor(group)}><ThemeIcon role="edit" class="size-4" /></Button
					>
					<Button
						size="icon-sm"
						variant="ghost"
						class="text-destructive [@media(pointer:coarse)]:size-11"
						aria-label={m.image_editor_public_delete_design({ title: group.name })}
						title={m.common_delete()}
						onclick={() => {
							deleting = group;
							deleteOpen = true;
						}}><ThemeIcon role="delete" class="size-4" /></Button
					>
				{/if}
			</li>
		{/each}
	</ul>
{/if}

<Dialog.Root bind:open={editorOpen}>
	<Dialog.Content class="sm:max-w-lg">
		<Dialog.Header>
			<Dialog.Title
				>{editing ? m.postmovo_groups_edit() : m.postmovo_ideas_new_group()}</Dialog.Title
			>
		</Dialog.Header>
		<form class="grid gap-4" onsubmit={save}>
			<div class="grid gap-1.5">
				<Label for="channel-group-name">{m.postmovo_ideas_group_name()}</Label>
				<Input
					id="channel-group-name"
					bind:value={name}
					maxlength={100}
					placeholder={m.postmovo_groups_name_placeholder()}
					required
				/>
			</div>
			<fieldset class="grid gap-1.5">
				<legend class="mb-1.5 text-sm font-medium">{m.postmovo_sidebar_channels()}</legend>
				<div class="grid max-h-72 gap-0.5 overflow-y-auto rounded-lg border p-1">
					{#each accounts as account (account.id)}
						<label
							class="flex min-h-10 cursor-pointer items-center gap-3 rounded-md px-2 text-sm hover:bg-muted [@media(pointer:coarse)]:min-h-11"
						>
							<Checkbox
								checked={chosen.includes(account.id)}
								onCheckedChange={(on) => choose(account.id, on === true)}
							/>
							<SocialAccountAvatar
								name={account.account_username || account.slug}
								platform={account.platform}
								avatarUrl={account.account_avatar_url}
								size="sm"
							/>
							<span class="min-w-0 truncate">{destinationAccountLabel(account)}</span>
						</label>
					{/each}
				</div>
			</fieldset>
			{#if failure}<InlineNotice tone="error" message={failure} />{/if}
			<Dialog.Footer class="gap-2">
				<Button type="button" variant="ghost" onclick={() => (editorOpen = false)}
					>{m.common_cancel()}</Button
				>
				<Button type="submit" variant="focal" disabled={busy || !name.trim() || !chosen.length}
					>{m.common_save()}</Button
				>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>

<DestructiveConfirmDialog
	bind:open={deleteOpen}
	title={m.postmovo_tags_delete_title({ name: deleting?.name ?? '' })}
	description={m.postmovo_groups_delete_description()}
	confirmLabel={m.common_delete()}
	onConfirm={confirmDelete}
/>
