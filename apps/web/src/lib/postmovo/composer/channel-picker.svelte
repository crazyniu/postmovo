<script lang="ts">
	// PostMovo fork: Buffer's channel row at the top of the composer. The row
	// shows the chosen channels; "+" opens the list of every channel to search,
	// tick and untick, and to connect another. A dot marks a chosen channel with
	// something to fix. Upstream's Social Sets appear as Buffer's channel
	// groups, a menu at the end of the row, for people who can see them.
	import { Button } from '@openpost/ui/components/button';
	import { Checkbox } from '@openpost/ui/components/checkbox';
	import * as InputGroup from '@openpost/ui/components/input-group';
	import * as Popover from '@openpost/ui/components/popover';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import type { SocialAccount } from '#lib/api/client.ts';
	import { destinationAccountLabel } from '#lib/components/account-presentation.ts';
	import { m } from '#lib/paraglide/messages.js';
	import ChannelGroupsMenu from '../channel-groups/channel-groups-menu.svelte';
	import type { ChannelGroup } from '../channel-groups/groups.ts';
	import { matchingChannels } from './channel-search.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { createPlanStanding } from '../billing/plan-standing.svelte.ts';
	import { socialAccountName } from '#lib/utils.ts';
	import { commaList, dotted } from '#lib/i18n.ts';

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
			title={dotted([name, ...issues, note, m.postmovo_composer_channel_remove()])}
			class="group/chosen relative shrink-0 rounded-full transition outline-none focus-visible:ring-3 focus-visible:ring-ring/50 disabled:cursor-not-allowed [@media(pointer:coarse)]:p-1"
			onclick={() => props.onToggle(account)}
			data-testid="composer-channel"
		>
			<SocialAccountAvatar
				name={socialAccountName(account)}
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
			<span class="sr-only">{name}{issues.length ? `: ${commaList(issues)}` : ''}</span>
		</button>
	{/each}

	<Popover.Root bind:open onOpenChange={(next) => next || (search = '')}>
		<Popover.Trigger>
			{#snippet child({ props: trigger })}
				<Button
					variant="outline"
					size={chosen.length > 0 ? 'icon-lg' : 'lg'}
					{...trigger}
					disabled={props.disabled}
					class="text-muted-foreground max-md:order-first"
					aria-label={m.postmovo_composer_channels_choose()}
					title={chosen.length > 0 ? m.postmovo_composer_channels_choose() : undefined}
					data-testid="composer-channels-open"
				>
					<ThemeIcon role="add" class="size-4" />
					{#if chosen.length === 0}<span>{m.postmovo_composer_channels_choose()}</span>{/if}
				</Button>
			{/snippet}
		</Popover.Trigger>
		<Popover.Content align="start" class="w-80 p-2" data-testid="composer-channels-list">
			<InputGroup.Root>
				<InputGroup.Addon><ThemeIcon role="search" /></InputGroup.Addon>
				<InputGroup.Input
					bind:value={search}
					aria-label={m.postmovo_composer_channels_search()}
					placeholder={m.postmovo_composer_channels_search()}
					data-testid="composer-channels-search"
				/>
			</InputGroup.Root>
			<div class="flex items-center justify-between px-2 pt-3 pb-1">
				<span class="text-sm text-muted-foreground">{m.postmovo_sidebar_channels()}</span>
				{#if accounts.length > 1 && !search.trim()}
					<Button
						variant="link"
						size="sm"
						class="px-0"
						disabled={props.disabled}
						onclick={toggleAll}
						data-testid="composer-channels-all"
					>
						{allChosen ? m.media_deselect_all() : m.common_select_all()}
					</Button>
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
							class="flex min-h-12 cursor-pointer items-center gap-3 rounded-lg px-2 py-1.5 hover:bg-muted has-focus-visible:ring-3 has-focus-visible:ring-ring/50"
						>
							<SocialAccountAvatar
								name={socialAccountName(account)}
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
									<span class="truncate text-xs text-destructive">{dotted(issues)}</span>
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
				<Button
					variant="ghost"
					size="lg"
					class="mt-1 w-full justify-start"
					onclick={connect}
					data-testid="composer-channels-connect"
				>
					<ThemeIcon role="add" />
					{m.postmovo_sidebar_connect_channel()}
				</Button>
			{/if}
		</Popover.Content>
	</Popover.Root>

	<ChannelGroupsMenu
		workspaceId={props.workspaceId}
		selectedAccountIds={props.selectedAccountIds}
		bind:selectedSetId
		disabled={props.disabled}
		autoApplyDefault={props.autoApplyDefault}
		onApply={props.onApply}
		onSelectAll={props.onSelectAll}
	/>
</div>
