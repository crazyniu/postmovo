<script lang="ts">
	// The one row above the numbers: what they are about at the start, what can
	// be done with them at the end.
	import type { Snippet } from 'svelte';
	import * as Toolbar from '@openpost/ui/components/toolbar';
	import type { SocialAccount } from '#lib/api/client.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { getPlatformKey, getPlatformName, socialAccountName } from '#lib/utils.ts';
	import type { ChannelGroup } from '../channel-groups/groups.ts';
	import CheckMenu from '../kit/check-menu.svelte';
	import { platformsOf } from '../publish/post-views.ts';
	import { tagHex, type Tag } from '../tags/tags.ts';
	import SaveViewButton from '../views/save-view-button.svelte';
	import type { InsightsFilter } from './insights-filter.svelte.ts';
	import RangeMenu from './range-menu.svelte';

	let {
		filter,
		rangeName,
		days,
		today,
		accounts,
		groups,
		tags = [],
		children
	}: {
		filter: InsightsFilter;
		rangeName: string;
		days: { start: string; end: string } | null;
		today: () => string;
		accounts: readonly SocialAccount[];
		groups: readonly ChannelGroup[];
		/** Left out where tags do not narrow the numbers. */
		tags?: readonly Tag[];
		/** What stands after the filters. */
		children?: Snippet;
	} = $props();

	const platforms = $derived(
		platformsOf(accounts.map((account) => ({ platform: getPlatformKey(account.platform) })))
	);
</script>

<Toolbar.Root data-testid="insights-toolbar">
	<RangeMenu
		selection={filter.selection}
		label={rangeName}
		{days}
		{today}
		onpick={filter.setRange}
	/>
	{#if platforms.length > 1}
		<CheckMenu
			label={m.calendar_platform_filter()}
			all={m.postmovo_posts_all_platforms()}
			options={platforms.map((id) => ({ value: id, label: getPlatformName(id), platform: id }))}
			chosen={filter.platforms}
			onchange={(platform) => filter.set({ platform })}
			testId="insights-platform"
		/>
	{/if}
	{#if groups.length}
		<CheckMenu
			label={m.postmovo_connections_groups()}
			all={m.postmovo_connections_all_groups()}
			options={groups.map((group) => ({ value: group.id, label: group.name }))}
			chosen={filter.groups}
			onchange={(ids) => filter.set({ groups: ids })}
			testId="insights-group"
		/>
	{/if}
	{#if accounts.length > 1}
		<CheckMenu
			label={m.postmovo_sidebar_channels()}
			all={m.postmovo_analytics_all_accounts()}
			options={accounts.map((account) => ({
				value: account.id,
				label: socialAccountName(account),
				platform: account.platform
			}))}
			chosen={filter.accounts}
			onchange={(channel) => filter.set({ channel })}
			testId="insights-account"
		/>
	{/if}
	{#if tags.length}
		<CheckMenu
			label={m.common_tags()}
			all={m.media_all_tags()}
			options={tags.map((tag) => ({ value: tag.id, label: tag.name, color: tagHex(tag.color) }))}
			chosen={filter.tags}
			onchange={(ids) => filter.set({ tags: ids })}
			testId="insights-tag"
		/>
	{/if}
	{#if filter.active}<SaveViewButton />{/if}
	{@render children?.()}
</Toolbar.Root>
