<script lang="ts">
	// PostMovo fork: Buffer's channel row at the top of the composer. The row
	// shows the chosen channels; "+" opens the list of every channel to search,
	// tick and untick, and to connect another. A dot marks a chosen channel with
	// something to fix. Upstream's Social Sets appear as Buffer's channel
	// groups, a menu at the end of the row, for people who can see them.
	import { createQuery } from '@tanstack/svelte-query';
	import { Checkbox } from '@openpost/ui/components/checkbox';
	import { Input } from '@openpost/ui/components/input';
	import * as Popover from '@openpost/ui/components/popover';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import type { SocialAccount } from '#lib/api/client.ts';
	import { destinationAccountLabel } from '#lib/components/account-presentation.ts';
	import { m } from '#lib/paraglide/messages.js';
	import ChannelGroupsMenu from '../channel-groups/channel-groups-menu.svelte';
	import type { ChannelGroup } from '../channel-groups/groups.ts';
	import { featureVisibilityQueryOptions } from '../shell.ts';
	import { matchingChannels } from './channel-search.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { createPlanStanding } from '../billing/plan-standing.svelte.ts';

	interface Props {
		workspaceId: string;
		accounts: SocialAccount[];
		selectedAccountIds: string[];
		/** What stops a chosen channel from publishing, by channel. */
		accountIssues?: Record<string, string[]>;
		/** Muted format notes per channel, such as "Needs a video". */
		accountConstraints?: Record<string, string>;
		selectedSetId?: string;
		disabled?: boolean;
		autoApplyDefault?: boolean;
		onApply: (group: ChannelGroup | null, options?: { automatic?: boolean }) => void;
		onToggle: (account: SocialAccount) => void;
		onSelectAll: () => void;
		onClearAll: () => void;
		/** Opens the connect dialog; absent when the person can't connect channels. */
		onConnect?: () => void;
	}

	let { selectedSetId = $bindable(''), onConnect, ...props }: Props = $props();

	const visibility = createQuery(() => featureVisibilityQueryOptions());
	const setsShown = $derived(
		visibility.isSuccess && !(visibility.data.hidden ?? []).includes('social_sets')
	);
	const accounts = $derived(props.accounts.filter((account) => account.platform !== 'whatsapp'));
	const selected = $derived(new Set(props.selectedAccountIds));
	// Channels the plan locks can be taken off a post but not added to one.
	const plan = createPlanStanding(() => workspaceCtx.currentWorkspace?.id ?? '');
	const chosen = $derived(accounts.filter((account) => selected.has(account.id)));

	let open = $state(false);
	let search = $state('');
	const listed = $derived(
		matchingChannels(accounts, search, (account) => [
			destinationAccountLabel(account),
			account.platform
		])
	);
	// Channels the plan locks cannot be chosen, so "all" is every other channel.
	const allChosen = $derived(
		accounts.some((account) => !plan.locked.has(account.id)) &&
			accounts.every((account) => plan.locked.has(account.id) || selected.has(account.id))
	);

	function toggleAll() {
		if (allChosen) props.onClearAll();
		else props.onSelectAll();
	}
	function connect() {
		open = false;
		onConnect?.();
	}
</script>

<div
	role="group"
	aria-label={m.postmovo_sidebar_channels()}
	class="flex items-center gap-2 max-md:-my-1 max-md:no-scrollbar max-md:overflow-x-auto max-md:py-1 md:flex-wrap"
	data-testid="composer-channel-picker"
>
	{#each chosen as account (account.id)}
		{@const name = destinationAccountLabel(account)}
		{@const issues = props.accountIssues?.[account.id] ?? []}
		{@const note = props.accountConstraints?.[account.id] ?? ''}
		<button
			type="button"
			aria-pressed="true"
			disabled={props.disabled}
			title={[name, ...issues, note, m.postmovo_composer_channel_remove()]
				.filter(Boolean)
				.join(' · ')}
			class="group/chosen relative shrink-0 rounded-full transition focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:outline-none disabled:cursor-not-allowed [@media(pointer:coarse)]:p-1"
			onclick={() => props.onToggle(account)}
			data-testid="composer-channel"
		>
			<SocialAccountAvatar
				name={account.account_username || account.slug}
				platform={account.platform}
				avatarUrl={account.account_avatar_url}
			/>
			<span
				class="absolute -end-1 -top-1 hidden size-4 items-center justify-center rounded-full bg-foreground text-background ring-2 ring-background group-hover/chosen:flex group-focus-visible/chosen:flex"
				aria-hidden="true"><ThemeIcon role="close" class="size-2.5" /></span
			>
			{#if issues.length > 0}
				<span
					class="absolute -end-0.5 -bottom-0.5 size-2.5 rounded-full bg-destructive ring-2 ring-background"
					aria-hidden="true"
				></span>
			{/if}
			<span class="sr-only">{name}{issues.length ? `: ${issues.join(', ')}` : ''}</span>
		</button>
	{/each}

	<Popover.Root bind:open onOpenChange={(next) => next || (search = '')}>
		<Popover.Trigger>
			{#snippet child({ props: trigger })}
				<button
					{...trigger}
					type="button"
					disabled={props.disabled}
					class={[
						'flex h-9 shrink-0 items-center justify-center gap-1.5 rounded-lg border bg-background text-sm text-muted-foreground transition-colors hover:border-primary/40 hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none disabled:cursor-not-allowed data-[state=open]:border-primary/60 data-[state=open]:text-foreground max-md:order-first [@media(pointer:coarse)]:h-11',
						chosen.length > 0 ? 'w-9 [@media(pointer:coarse)]:w-11' : 'px-3'
					]}
					aria-label={m.postmovo_composer_channels_choose()}
					title={chosen.length > 0 ? m.postmovo_composer_channels_choose() : undefined}
					data-testid="composer-channels-open"
				>
					<ThemeIcon role="add" class="size-4" />
					{#if chosen.length === 0}<span>{m.postmovo_composer_channels_choose()}</span>{/if}
				</button>
			{/snippet}
		</Popover.Trigger>
		<Popover.Content align="start" class="w-80 p-2" data-testid="composer-channels-list">
			<div class="relative">
				<ThemeIcon
					role="search"
					class="pointer-events-none absolute start-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
				/>
				<Input
					bind:value={search}
					class="ps-9"
					aria-label={m.postmovo_composer_channels_search()}
					placeholder={m.postmovo_composer_channels_search()}
					data-testid="composer-channels-search"
				/>
			</div>
			<div class="flex items-center justify-between px-2 pt-3 pb-1">
				<span class="text-sm text-muted-foreground">{m.postmovo_sidebar_channels()}</span>
				{#if accounts.length > 1 && !search.trim()}
					<button
						type="button"
						class="rounded-sm text-sm font-medium hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
						disabled={props.disabled}
						onclick={toggleAll}
						data-testid="composer-channels-all"
					>
						{allChosen ? m.media_deselect_all() : m.common_select_all()}
					</button>
				{/if}
			</div>
			<ul class="max-h-72 overflow-y-auto" aria-label={m.postmovo_sidebar_channels()}>
				{#each listed as account (account.id)}
					{@const on = selected.has(account.id)}
					{@const name = destinationAccountLabel(account)}
					{@const note = props.accountConstraints?.[account.id] ?? ''}
					{@const issues = on ? (props.accountIssues?.[account.id] ?? []) : []}
					<li>
						<label
							class="flex min-h-12 cursor-pointer items-center gap-3 rounded-lg px-2 py-1.5 hover:bg-navigation-hover has-focus-visible:ring-2 has-focus-visible:ring-ring"
						>
							<SocialAccountAvatar
								name={account.account_username || account.slug}
								platform={account.platform}
								avatarUrl={account.account_avatar_url}
								size="sm"
							/>
							<span class="grid min-w-0 flex-1">
								<span class="truncate text-sm font-medium">{name}</span>
								{#if plan.locked.has(account.id)}
									<span
										class="flex items-center gap-1 truncate text-xs text-muted-foreground"
										data-testid="composer-channel-locked"
									>
										<ThemeIcon role="lock" class="size-3" />{m.postmovo_plan_locked_channel()}
									</span>
								{:else if issues.length > 0}
									<span class="truncate text-xs text-destructive">{issues.join(' · ')}</span>
								{:else if note}
									<span class="truncate text-xs text-muted-foreground">{note}</span>
								{/if}
							</span>
							<Checkbox
								checked={on}
								disabled={props.disabled || (!on && plan.locked.has(account.id))}
								onCheckedChange={() => props.onToggle(account)}
								data-testid="composer-channel-option"
							/>
						</label>
					</li>
				{:else}
					<li class="px-2 py-4 text-center text-sm text-muted-foreground">
						{m.postmovo_publish_no_channels()}
					</li>
				{/each}
			</ul>
			{#if onConnect}
				<button
					type="button"
					class="mt-1 flex w-full items-center gap-3 rounded-lg border-t px-2 py-2.5 text-start text-sm font-medium hover:bg-navigation-hover focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
					onclick={connect}
					data-testid="composer-channels-connect"
				>
					<span class="flex size-8 items-center justify-center rounded-lg border">
						<ThemeIcon role="add" class="size-4" />
					</span>
					{m.postmovo_sidebar_connect_channel()}
				</button>
			{/if}
		</Popover.Content>
	</Popover.Root>

	{#if setsShown}
		<ChannelGroupsMenu
			workspaceId={props.workspaceId}
			selectedAccountIds={props.selectedAccountIds}
			bind:selectedSetId
			disabled={props.disabled}
			autoApplyDefault={props.autoApplyDefault}
			onApply={props.onApply}
			onSelectAll={props.onSelectAll}
		/>
	{/if}
</div>
