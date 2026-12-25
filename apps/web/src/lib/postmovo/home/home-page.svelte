<script lang="ts">
	// Home: connect the channels, hand PostMovo to an AI assistant or agent, and
	// write the first post. What is going on has its own pages.
	import { createQuery } from '@tanstack/svelte-query';
	import { apiTokensQueryOptions, workspaceAccountsQueryOptions } from '@openpost/query-catalog';
	import { m } from '#lib/paraglide/messages.js';
	import { queryAPI } from '#lib/query/api.ts';
	import { developerQueryAPI } from '#lib/query/developer.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { createPlanStanding } from '../billing/plan-standing.svelte.ts';
	import { createChannelStanding } from '../channels/channel-standing.svelte.ts';
	import { aiConnections } from '../integrations/connections.ts';
	import ScoreRow from '../scorecard/score-row.svelte';
	import { createMcpAddress } from '../service-addresses.svelte.ts';
	import AssistantsCard from './assistants-card.svelte';
	import ChannelsCard from './channels-card.svelte';
	import StartCard from './start-card.svelte';
	import { followLinkWorkspace } from '../link-workspace.svelte.ts';

	followLinkWorkspace();

	const workspace = $derived(workspaceCtx.currentWorkspace);
	const workspaceId = $derived(workspace?.id ?? '');
	const canEdit = $derived(Boolean(workspace?.can_edit));

	const accountsQuery = createQuery(() => workspaceAccountsQueryOptions(queryAPI, workspaceId));
	const channels = $derived(accountsQuery.data ?? []);
	const standing = createChannelStanding(() => workspaceId);
	const tokensQuery = createQuery(() => apiTokensQueryOptions(developerQueryAPI));
	const connected = $derived(aiConnections(tokensQuery.data ?? []).length);
	const address = createMcpAddress();

	const plan = createPlanStanding(() => workspaceId);
	// A channel the plan locks sends nothing, so it needs no goal.
	const goalChannel = $derived(
		canEdit ? channels.find((channel) => !plan.locked.has(channel.id)) : undefined
	);
</script>

<div data-slot="page-container" data-theme-content data-testid="postmovo-home">
	<div data-slot="home">
		<h1 data-slot="home-headline">
			{m.postmovo_home_headline()}
			<span>{m.postmovo_home_headline_more()}</span>
		</h1>
		<div data-slot="home-columns">
			<div data-slot="home-column">
				<ChannelsCard
					{channels}
					none={standing.none}
					canConnect={Boolean(workspace?.can_connect)}
				/>
				<AssistantsCard server={address.current} {connected} />
			</div>
			<StartCard server={address.current} canPost={canEdit && standing.some} {canEdit} />
		</div>
		{#if standing.some}<ScoreRow goalChannelId={goalChannel?.id} />{/if}
	</div>
</div>
