<script lang="ts">
	// Where a post goes: every account as its picture, bright when chosen. A
	// search, a group and a network narrow the row. An account that cannot take
	// the attached files is faded and says why.
	import { createQuery } from '@tanstack/svelte-query';
	import { Button } from '@openpost/ui/components/button';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import { Input } from '@openpost/ui/components/input';
	import * as Toolbar from '@openpost/ui/components/toolbar';
	import { Tip } from '@openpost/ui/components/tooltip';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { SocialAccount } from '#lib/api/client.ts';
	import { destinationAccountLabel } from '#lib/components/account-presentation.ts';
	import ListSearch from '#lib/components/list-search.svelte';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { showToast } from '#lib/toast.ts';
	import { getPlatformKey, getPlatformName, socialAccountName } from '#lib/utils.ts';
	import { createPlanStanding } from '../billing/plan-standing.svelte.ts';
	import { channelGroupsQueryOptions, saveChannelGroup } from '../channel-groups/api.ts';
	import { groupAccountIds, type ChannelGroup } from '../channel-groups/groups.ts';
	import FormSection from '../kit/form-section.svelte';
	import type { PickOption } from '../kit/options.ts';
	import PickMenu from '../kit/pick-menu.svelte';
	import { matchingChannels } from './channel-search.ts';

	interface Props {
		workspaceId: string;
		accounts: readonly SocialAccount[];
		selectedAccountIds: readonly string[];
		/** What stops a chosen account from publishing, by account. */
		issues?: Readonly<Record<string, readonly string[]>>;
		/** Why an account cannot take the attached files, by account. */
		misfits?: Readonly<Record<string, string>>;
		selectedSetId?: string;
		disabled?: boolean;
		loading?: boolean;
		/** A new post starts with the workspace's default group. */
		autoApplyDefault?: boolean;
		onApply: (group: ChannelGroup | null, options?: { automatic?: boolean }) => void;
		onToggle: (account: SocialAccount) => void;
		onSelectAll: () => void;
		onClear: () => void;
		/** Opens the connect dialog; absent when the person can't connect accounts. */
		onConnect?: () => void;
	}

	let {
		workspaceId,
		accounts,
		selectedAccountIds,
		issues = {},
		misfits = {},
		selectedSetId = '',
		disabled = false,
		loading = false,
		autoApplyDefault = false,
		onApply,
		onToggle,
		onSelectAll,
		onClear,
		onConnect
	}: Props = $props();

	const everyone = '';
	const selected = $derived(new Set(selectedAccountIds));
	const plan = createPlanStanding(() => workspaceCtx.currentWorkspace?.id ?? '');
	const canEdit = $derived(workspaceCtx.currentWorkspace?.can_edit === true);

	let search = $state('');
	let network = $state(everyone);
	let groupId = $state(everyone);

	const groupsQuery = createQuery(() => channelGroupsQueryOptions(workspaceId));
	const groups = $derived(groupsQuery.data ?? []);
	const group = $derived(groups.find((candidate) => candidate.id === groupId));

	const groupOptions = $derived<PickOption[]>([
		{ value: everyone, label: m.postmovo_connections_all_groups() },
		...groups.map(({ id, name, accounts: members }) => ({
			value: id,
			label: name,
			count: members?.length ?? 0
		}))
	]);
	const networkOptions = $derived<PickOption[]>([
		{ value: everyone, label: m.postmovo_posts_all_platforms() },
		...[...new Set(accounts.map((account) => getPlatformKey(account.platform)))]
			.map((platform) => ({ value: platform, label: getPlatformName(platform), platform }))
			.sort((a, b) => a.label.localeCompare(b.label))
	]);
	const shown = $derived.by(() => {
		const members = group ? new Set(groupAccountIds(group)) : null;
		return matchingChannels(
			accounts.filter(
				(account) =>
					(!members || members.has(account.id)) &&
					(network === everyone || getPlatformKey(account.platform) === network)
			),
			search,
			(account) => [destinationAccountLabel(account), account.platform]
		);
	});
	const unfit = $derived(
		shown.filter((account) => misfits[account.id] && !selected.has(account.id))
	);

	// A new post starts from the default group, once, unless an account was
	// already picked while the groups loaded.
	let started = false;
	$effect(() => {
		if (!autoApplyDefault || started || selectedSetId || !groupsQuery.isSuccess) return;
		started = true;
		const usual = groups.find((candidate) => candidate.is_default);
		if (usual && !selectedAccountIds.length) onApply(usual, { automatic: true });
	});

	function pickGroup(id: string) {
		started = true;
		groupId = id;
		const next = groups.find((candidate) => candidate.id === id);
		if (next) onApply(next);
	}
	function pickAll() {
		started = true;
		groupId = everyone;
		onSelectAll();
	}
	function clear() {
		started = true;
		search = '';
		network = everyone;
		groupId = everyone;
		onClear();
	}

	let naming = $state(false);
	let name = $state('');
	let saving = $state(false);
	async function saveGroup(event: SubmitEvent) {
		event.preventDefault();
		if (saving || !name.trim() || !selectedAccountIds.length) return;
		saving = true;
		try {
			await saveChannelGroup(workspaceId, undefined, name.trim(), selectedAccountIds);
			naming = false;
			name = '';
			showToast(m.postmovo_composer_group_saved(), 'success');
		} catch (cause) {
			showToast(toUserMessage(cause, m.postmovo_composer_group_save_failed()), 'error');
		} finally {
			saving = false;
		}
	}

	const filtered = $derived(
		Boolean(search.trim() || network !== everyone || groupId !== everyone || selected.size)
	);
	function about(account: SocialAccount): string[] {
		const locked = plan.locked.has(account.id) ? m.postmovo_plan_locked_channel() : '';
		const problems = selected.has(account.id) ? (issues[account.id] ?? []) : [];
		return [
			destinationAccountLabel(account),
			locked,
			misfits[account.id] ?? '',
			...problems
		].filter(Boolean);
	}
</script>

<Toolbar.Root data-testid="composer-accounts-toolbar">
	<Toolbar.Fill>
		<ListSearch
			label={m.postmovo_composer_accounts_search()}
			clearLabel={m.posts_clear_search()}
			bind:value={search}
			onclear={() => (search = '')}
		/>
	</Toolbar.Fill>
	<PickMenu
		label={m.postmovo_groups_title()}
		value={groupId}
		options={groupOptions}
		onpick={pickGroup}
		testId="composer-groups"
	>
		{#snippet footer()}
			<DropdownMenu.Item onSelect={pickAll}>{m.common_select_all()}</DropdownMenu.Item>
		{/snippet}
	</PickMenu>
	<PickMenu
		label={m.calendar_platform_filter()}
		value={network}
		options={networkOptions}
		onpick={(value) => (network = value)}
		testId="composer-networks"
	/>
	<Tip label={m.postmovo_composer_accounts_clear()}>
		{#snippet trigger(props)}
			<Button
				{...props}
				variant="outline"
				size="icon"
				disabled={disabled || !filtered}
				aria-label={m.postmovo_composer_accounts_clear()}
				onclick={clear}
				data-testid="composer-accounts-clear"><ThemeIcon role="undo" class="size-4" /></Button
			>
		{/snippet}
	</Tip>
	{#if canEdit}
		<Tip label={naming ? m.common_cancel() : m.postmovo_composer_group_save()}>
			{#snippet trigger(props)}
				<Button
					{...props}
					variant="outline"
					size="icon"
					disabled={!naming && !selected.size}
					aria-expanded={naming}
					aria-label={naming ? m.common_cancel() : m.postmovo_composer_group_save()}
					onclick={() => (naming = !naming)}
					data-testid="composer-group-save"
					><ThemeIcon role={naming ? 'close' : 'save'} class="size-4" /></Button
				>
			{/snippet}
		</Tip>
	{/if}
</Toolbar.Root>

{#if naming}
	<form class="flex items-center gap-2" onsubmit={saveGroup}>
		<!-- svelte-ignore a11y_autofocus -->
		<Input
			bind:value={name}
			maxlength={100}
			autofocus
			class="flex-1"
			aria-label={m.postmovo_ideas_group_name()}
			placeholder={m.postmovo_ideas_group_name()}
		/>
		<Button type="submit" variant="outline" disabled={saving || !name.trim() || !selected.size}
			>{m.postmovo_composer_group_save_action()}</Button
		>
	</form>
{/if}

<FormSection label={m.postmovo_composer_accounts()} testId="composer-accounts">
	<div data-slot="account-strip" role="group" aria-label={m.postmovo_composer_accounts()}>
		{#each shown as account (account.id)}
			{@const on = selected.has(account.id)}
			{@const words = about(account)}
			<Tip label={words.join(' · ')}>
				{#snippet trigger(props)}
					<button
						{...props}
						type="button"
						data-slot="account-pick"
						data-unfit={misfits[account.id] ? true : undefined}
						aria-pressed={on}
						aria-label={words.join(', ')}
						disabled={disabled || (!on && plan.locked.has(account.id))}
						onclick={() => {
							started = true;
							onToggle(account);
						}}
						data-testid="composer-account"
					>
						<SocialAccountAvatar
							name={socialAccountName(account)}
							platform={account.platform}
							avatarUrl={account.account_avatar_url}
							size="lg"
						/>
						{#if on && (issues[account.id]?.length || misfits[account.id])}
							<span data-slot="account-pick-mark" aria-hidden="true"></span>
						{/if}
					</button>
				{/snippet}
			</Tip>
		{:else}
			<p class="py-2.5 text-muted-foreground" role="status">
				{loading
					? m.common_loading()
					: accounts.length
						? m.postmovo_composer_accounts_none()
						: m.postmovo_publish_no_channels()}
			</p>
		{/each}
		{#if onConnect}
			<Tip label={m.postmovo_sidebar_connect_channel()}>
				{#snippet trigger(props)}
					<Button
						{...props}
						variant="outline"
						size="icon"
						class="size-10 rounded-full"
						{disabled}
						aria-label={m.postmovo_sidebar_connect_channel()}
						onclick={onConnect}
						data-testid="composer-connect"><ThemeIcon role="add" class="size-4" /></Button
					>
				{/snippet}
			</Tip>
		{/if}
	</div>
	{#if unfit.length}
		<p class="text-muted-foreground" data-testid="composer-accounts-unfit">
			{m.postmovo_composer_accounts_unfit({
				accounts: unfit.map((account) => socialAccountName(account)).join(', ')
			})}
		</p>
	{/if}
</FormSection>
