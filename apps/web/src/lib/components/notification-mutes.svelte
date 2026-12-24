<script lang="ts">
	import { notificationQueryKeys } from '@openpost/query-catalog';
	import { untrack } from 'svelte';
	import { client } from '#lib/api/client.ts';
	import type { components } from '#lib/api/types.js';
	import { queryClient } from '#lib/query/client.ts';
	import {
		captureQueryMutationSession,
		queryMutationSessionIsCurrent,
		settleQueryMutationSession,
		type QueryMutationSession
	} from '#lib/query/authorization-boundary.ts';
	import { reconcileQueryMutation } from '#lib/query/mutation-reconciliation.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { showToast } from '#lib/toast.ts';
	import { Button } from '@openpost/ui/components/button';
	import * as Select from '@openpost/ui/components/select';
	import SettingRow from '#lib/postmovo/kit/setting-row.svelte';
	import SettingSection from '#lib/postmovo/kit/setting-section.svelte';

	type NotificationMute = components['schemas']['Mute'];
	interface MuteMutationView {
		readonly session: QueryMutationSession;
		readonly workspaceID: string;
		readonly revision: number;
		readonly requestSequence: number;
	}

	let {
		workspaceID = '',
		workspaceName = '',
		notify = showToast,
		mutes
	}: {
		workspaceID?: string;
		workspaceName?: string;
		notify?: typeof showToast;
		/** The mutes the server knows, from the notification preferences. */
		mutes: readonly NotificationMute[] | null | undefined;
	} = $props();
	let now = $state(Date.now());
	const active = $derived((mutes ?? []).filter((mute) => new Date(mute.ends_at).getTime() > now));
	let muteScope = $state<'account' | 'workspace'>('account');
	const muteDurations = [
		{ hours: 1, label: () => m.common_1_hour() },
		{ hours: 8, label: () => m.notifications_mute_for_hours({ count: 8 }) },
		{ hours: 24, label: () => m.notifications_mute_for_day() },
		{ hours: 168, label: () => m.notifications_mute_for_week() }
	] as const;
	let muteHours = $state('8');
	let createRequests = $state(0);
	let endingMuteIDs = $state.raw<Set<string>>(new Set());
	let mutationRevision = 0;
	let mutationRequestSequence = 0;
	let mutationWorkspaceID = '';
	const muting = $derived(createRequests > 0);

	// A mute that runs out leaves the list by itself.
	$effect(() => {
		const next = Math.min(...active.map((mute) => new Date(mute.ends_at).getTime()));
		if (!Number.isFinite(next)) return;
		const delay = Math.min(Math.max(next - Date.now() + 25, 0), 2_147_000_000);
		const timer = setTimeout(() => {
			now = Date.now();
			void queryClient.invalidateQueries({
				queryKey: notificationQueryKeys.preferences(),
				exact: true
			});
		}, delay);
		return () => clearTimeout(timer);
	});

	$effect(() => {
		const nextWorkspaceID = workspaceID;
		if (nextWorkspaceID === mutationWorkspaceID) return;
		untrack(() => {
			mutationWorkspaceID = nextWorkspaceID;
			mutationRevision += 1;
			createRequests = 0;
			endingMuteIDs = new Set();
		});
	});

	function muteEndLabel(endsAt: string) {
		return new Intl.DateTimeFormat(undefined, {
			year: 'numeric',
			month: 'short',
			day: 'numeric',
			hour: 'numeric',
			minute: '2-digit',
			timeZoneName: 'short'
		}).format(new Date(endsAt));
	}

	async function createMute() {
		const view = captureMuteMutationView();
		const end = new Date(Date.now() + Number(muteHours) * 60 * 60 * 1000);
		if (muteScope === 'workspace' && !workspaceID) {
			notify(m.notifications_mute_workspace_unavailable(), 'error');
			return;
		}
		createRequests += 1;
		const {
			data,
			error: apiError,
			response
		} = await client.POST('/notifications/mutes', {
			body: {
				scope: muteScope,
				workspace_id: muteScope === 'workspace' ? workspaceID : undefined,
				ends_at: end.toISOString()
			}
		});
		const sessionIsCurrent = settleQueryMutationSession(view.session, response);
		if (view.revision === mutationRevision) {
			createRequests = Math.max(0, createRequests - 1);
		}
		if (!sessionIsCurrent) return;
		if (apiError || !data) {
			if (muteMutationViewIsCurrent(view)) {
				notify(
					apiError?.status === 400 ? m.notifications_mute_invalid() : m.notifications_mute_failed(),
					'error'
				);
			}
			return;
		}
		const reconciled = await reconcileQueryMutation(queryClient, view.session, {
			cancel: [{ queryKey: notificationQueryKeys.preferences(), exact: true }],
			reconcile: () => {
				if (view.requestSequence !== mutationRequestSequence) return;
				queryClient.setQueryData(notificationQueryKeys.preferences(), data);
			},
			invalidate: [{ queryKey: notificationQueryKeys.preferences(), exact: true }]
		});
		if (!reconciled || !muteMutationViewIsCurrent(view)) return;
		notify(m.notifications_mute_created(), 'success');
	}

	async function endMute(id: string) {
		const view = captureMuteMutationView();
		endingMuteIDs = new Set(endingMuteIDs).add(id);
		const {
			data,
			error: apiError,
			response
		} = await client.DELETE('/notifications/mutes/{id}', {
			params: { path: { id } }
		});
		const sessionIsCurrent = settleQueryMutationSession(view.session, response);
		if (view.revision === mutationRevision) {
			const remaining = new Set(endingMuteIDs);
			remaining.delete(id);
			endingMuteIDs = remaining;
		}
		if (!sessionIsCurrent) return;
		if (apiError || !data) {
			if (muteMutationViewIsCurrent(view)) {
				notify(m.notifications_mute_end_failed(), 'error');
			}
			return;
		}
		const reconciled = await reconcileQueryMutation(queryClient, view.session, {
			cancel: [{ queryKey: notificationQueryKeys.preferences(), exact: true }],
			reconcile: () => {
				if (view.requestSequence !== mutationRequestSequence) return;
				queryClient.setQueryData(notificationQueryKeys.preferences(), data);
			},
			invalidate: [{ queryKey: notificationQueryKeys.preferences(), exact: true }]
		});
		if (!reconciled || !muteMutationViewIsCurrent(view)) return;
		notify(m.notifications_mute_ended(), 'success');
	}

	function captureMuteMutationView(): MuteMutationView {
		return {
			session: captureQueryMutationSession(),
			workspaceID,
			revision: mutationRevision,
			requestSequence: ++mutationRequestSequence
		};
	}

	function muteMutationViewIsCurrent(view: MuteMutationView) {
		return (
			view.revision === mutationRevision &&
			view.workspaceID === workspaceID &&
			queryMutationSessionIsCurrent(view.session)
		);
	}
</script>

<SettingSection title={m.notifications_mutes_heading()} testId="notification-mutes">
	<SettingRow label={m.notifications_mute_duration()} for="notification-mute-duration">
		<Select.Root type="single" bind:value={muteHours}>
			<Select.Trigger id="notification-mute-duration" class="w-32"
				>{muteDurations
					.find((duration) => String(duration.hours) === muteHours)
					?.label()}</Select.Trigger
			>
			<Select.Content>
				{#each muteDurations as duration (duration.hours)}
					<Select.Item value={String(duration.hours)}>{duration.label()}</Select.Item>
				{/each}
			</Select.Content>
		</Select.Root>
		<Select.Root type="single" bind:value={muteScope}>
			<Select.Trigger class="w-44" aria-label={m.notifications_mute_scope()}
				>{muteScope === 'workspace'
					? m.notifications_mute_workspace({ workspace: workspaceName })
					: m.common_all_workspaces()}</Select.Trigger
			>
			<Select.Content>
				<Select.Item value="account">{m.common_all_workspaces()}</Select.Item>
				<Select.Item value="workspace" disabled={!workspaceID}
					>{m.notifications_mute_workspace({ workspace: workspaceName })}</Select.Item
				>
			</Select.Content>
		</Select.Root>
		<Button variant="outline" disabled={muting} onclick={() => void createMute()}
			>{muting ? m.notifications_mute_creating() : m.notifications_mute_create()}</Button
		>
	</SettingRow>
	{#each active as mute (mute.id)}
		<SettingRow
			label={mute.scope === 'workspace'
				? m.notifications_mute_workspace({
						workspace: mute.workspace_name || mute.workspace_id || workspaceName
					})
				: m.common_all_workspaces()}
			description={m.notifications_muted_until({ end: muteEndLabel(mute.ends_at) })}
			testId="notification-mute"
		>
			<Button
				variant="outline"
				disabled={endingMuteIDs.has(mute.id)}
				onclick={() => void endMute(mute.id)}
				>{endingMuteIDs.has(mute.id)
					? m.notifications_mute_ending()
					: m.notifications_mute_end_now()}</Button
			>
		</SettingRow>
	{/each}
</SettingSection>
