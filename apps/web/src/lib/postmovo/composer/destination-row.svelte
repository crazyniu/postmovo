<script lang="ts">
	// One chosen account in the composer: its network and form, how much of the
	// text's room is used, and what stands in the way. Open, it holds what is
	// set for this account alone.
	import type { Snippet } from 'svelte';
	import * as Card from '@openpost/ui/components/card';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { SocialAccount } from '#lib/api/client.ts';
	import { destinationPlatformName } from '#lib/components/account-presentation.ts';
	import ProgressMeter from '#lib/components/progress-meter.svelte';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { socialAccountName } from '#lib/utils.ts';
	import PlatformTile from '../platform-tile.svelte';

	interface Props {
		account: SocialAccount;
		/** The form the network gives the post, such as "Reel". */
		format?: string;
		/** Characters used and allowed; absent where the network sets no limit. */
		usage?: { count: number; limit: number };
		issues?: readonly string[];
		open: boolean;
		onToggle: () => void;
		/** The author works on this account. */
		onEnter?: () => void;
		/** Beside the issues: ways to solve them. */
		solve?: Snippet;
		children: Snippet;
	}

	let {
		account,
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
	const network = $derived(destinationPlatformName(account));
	const over = $derived(Boolean(usage && usage.count > usage.limit));
	const number = $derived(new Intl.NumberFormat(getLocaleTag()));
</script>

<Card.Root
	role="region"
	data-slot="destination"
	data-open={open || undefined}
	aria-labelledby="{id}-name"
	data-account-id={account.id}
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
		<PlatformTile platform={account.platform} glyph={12} class="size-5 shrink-0 rounded" />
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
		<span class="ms-auto flex min-w-0 items-center gap-2 ps-2">
			<span class="min-w-0 truncate text-muted-foreground">{socialAccountName(account)}</span>
			<SocialAccountAvatar
				name={socialAccountName(account)}
				platform={account.platform}
				avatarUrl={account.account_avatar_url}
				size="sm"
			/>
		</span>
	</button>
	{#if issues.length}
		<div
			class="flex flex-wrap items-center gap-x-3 gap-y-1 border-t px-2.5 py-1.5"
			role="status"
			data-testid="composer-account-issues"
		>
			<ul class="min-w-0 flex-1 text-destructive">
				{#each issues as issue (issue)}<li>{issue}</li>{/each}
			</ul>
			{@render solve?.()}
		</div>
	{/if}
	{#if open}
		<div id="{id}-body" data-slot="destination-body" onfocusin={onEnter}>{@render children()}</div>
	{/if}
</Card.Root>
