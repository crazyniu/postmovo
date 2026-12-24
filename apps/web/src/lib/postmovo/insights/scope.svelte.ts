// What every page of Analytics starts from: the workspace's accounts and
// groups, and the choices that narrow them.
import { createQuery } from '@tanstack/svelte-query';
import { workspaceAccountsQueryOptions } from '@openpost/query-catalog';
import { queryAPI } from '#lib/query/api.ts';
import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
import { channelGroupsQueryOptions } from '../channel-groups/api.ts';
import { createInsightsFilter } from './insights-filter.svelte.ts';
import { dateRange, rangeWord } from './metrics.ts';

export function createInsightsScope() {
	const workspace = $derived(workspaceCtx.currentWorkspace);
	const workspaceId = $derived(workspace?.id ?? '');
	const canEdit = $derived(Boolean(workspace?.can_edit));
	const timeZone = $derived(workspaceCtx.settings.timezone || 'UTC');

	const accountsQuery = createQuery(() => workspaceAccountsQueryOptions(queryAPI, workspaceId));
	const accounts = $derived(accountsQuery.data ?? []);
	const groupsQuery = createQuery(() => ({
		...channelGroupsQueryOptions(workspaceId),
		enabled: workspaceId !== '' && canEdit
	}));
	const groups = $derived(groupsQuery.data ?? []);

	const filter = createInsightsFilter(() => ({ accounts, groups, timeZone }));
	// Networks and groups are read as their accounts, so those come first.
	const choicesKnown = $derived(
		(!filter.platforms.length || accountsQuery.isSuccess) &&
			(!filter.groups.length || groupsQuery.isSuccess)
	);
	const rangeName = $derived(
		filter.selection.range === 'custom'
			? dateRange({ start: filter.selection.from, end: filter.selection.to })
			: rangeWord(filter.selection.range)
	);
	return {
		filter,
		get workspace() {
			return workspace;
		},
		get workspaceId() {
			return workspaceId;
		},
		get canEdit() {
			return canEdit;
		},
		get timeZone() {
			return timeZone;
		},
		get accounts() {
			return accounts;
		},
		get groups() {
			return groups;
		},
		/** Whether the choices can already be read as accounts. */
		get ready() {
			return choicesKnown;
		},
		get rangeName() {
			return rangeName;
		}
	};
}
