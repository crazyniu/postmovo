<script lang="ts">
	// One network in the composer: the accounts it posts to, its form, how much of
	// the text's room is used, and what stands in the way. Open, it holds what is
	// set for these accounts.
	import type { Snippet } from 'svelte';
	import { Tip } from '@openpost/ui/components/tooltip';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { SocialAccount } from '#lib/api/client.ts';
	import { destinationPlatformName } from '#lib/components/account-presentation.ts';
	import ProgressMeter from '#lib/components/progress-meter.svelte';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { andMore, commaList, getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { socialAccountName } from '#lib/utils.ts';
	import PlatformTile from '../platform-tile.svelte';
	import type { RowIssue } from './network-rows.ts';

	interface Props {
		/** Accounts of one network; at least one. */
		accounts: readonly SocialAccount[];
		/** The form the network gives the post, such as "Reel". */
		format?: string;
		/** Characters used and allowed; absent where the network sets no limit. */
		usage?: { count: number; limit: number };
		issues?: readonly RowIssue[];
		open: boolean;
		onToggle: () => void;
		/** The author works on this row. */
		onEnter?: () => void;
		/** Beside an issue: ways to solve it for its accounts. */
		solve?: Snippet<[RowIssue]>;
		children: Snippet;
	}

	let {
		accounts,
		format = '',
		usage,
		issues = [],
		open,
		onToggle,
		onEnter,
		solve,
		children
	}: Props = $props();

	const id = $props.id();
	const shownPictures = 3;
	const network = $derived(destinationPlatformName(accounts[0]));
	const names = $derived(accounts.map(socialAccountName));
	const over = $derived(Boolean(usage && usage.count > usage.limit));
	const number = $derived(new Intl.NumberFormat(getLocaleTag()));
	const about = (issue: RowIssue) =>
		issue.accounts.length < accounts.length ? commaList(issue.accounts.map(socialAccountName)) : '';
</script>

{#snippet pictures(props: Record<string, unknown> = {})}
	<span {...props} class="ms-auto flex min-w-0 items-center gap-2 ps-2">
		<span class="min-w-0 truncate text-muted-foreground"
			>{accounts.length === 1
				? names[0]
				: m.theme_preview_channels({ count: number.format(accounts.length) })}</span
		>
		<span data-slot="destination-pictures">
			{#each accounts.slice(0, shownPictures) as account (account.id)}
				<SocialAccountAvatar
					name={socialAccountName(account)}
					platform={account.platform}
					avatarUrl={account.account_avatar_url}
					size="sm"
				/>
			{/each}
		</span>
		{#if accounts.length > shownPictures}
			<span class="shrink-0 text-xs text-muted-foreground tabular-nums"
				>{andMore(accounts.length - shownPictures)}</span
			>
		{/if}
	</span>
{/snippet}

<section
	data-slot="destination"
	data-open={open || undefined}
	aria-labelledby="{id}-name"
	data-network={accounts[0].platform}
	data-testid="composer-destination"
>
	<button
		type="button"
		data-slot="destination-head"
		aria-expanded={open}
		aria-controls="{id}-body"
		onclick={onToggle}
	>
		<ThemeIcon role={open ? 'chevron-down' : 'chevron-right'} class="size-4 shrink-0" />
		<PlatformTile platform={accounts[0].platform} glyph={12} class="size-5 shrink-0 rounded" />
		<span id="{id}-name" data-slot="destination-name">
			<span class="font-medium">{network}</span>
			{#if format}<span class="text-muted-foreground">{format}</span>{/if}
		</span>
		{#if usage}
			<span class="flex shrink-0 items-center gap-2 ps-2 max-lg:hidden">
				<ProgressMeter
					class="h-1 w-10"
					fraction={Math.min(1, usage.count / usage.limit)}
					label={m.compose_character_limits()}
				/>
				<span class={['text-xs tabular-nums', over ? 'text-destructive' : 'text-muted-foreground']}
					>{number.format(usage.count)}/{number.format(usage.limit)}</span
				>
			</span>
		{/if}
		{#if accounts.length === 1}
			{@render pictures()}
		{:else}
			<Tip label={commaList(names)}>
				{#snippet trigger(props)}{@render pictures({ ...props, tabindex: undefined })}{/snippet}
			</Tip>
		{/if}
	</button>
	{#each issues as issue (issue.accounts[0].id)}
		{@const who = about(issue)}
		<div
			class="flex flex-wrap items-center gap-x-3 gap-y-1 border-t px-2.5 py-1.5"
			role="status"
			data-testid="composer-account-issues"
		>
			<ul class="min-w-0 flex-1 text-destructive">
				{#each issue.texts as text (text)}<li>{who ? `${who}: ${text}` : text}</li>{/each}
			</ul>
			{@render solve?.(issue)}
		</div>
	{/each}
	{#if open}
		<div id="{id}-body" data-slot="destination-body" onfocusin={onEnter}>{@render children()}</div>
	{/if}
</section>
