<script lang="ts">
	import {
		notificationQueryKeys,
		queueReminderSettingsQueryOptions
	} from '@openpost/query-catalog';
	import { createQuery } from '@tanstack/svelte-query';
	import { onDestroy, untrack } from 'svelte';
	import { client } from '#lib/api/client.ts';
	import type { components } from '#lib/api/types.js';
	import { toUserMessage } from '#lib/errors.ts';
	import { getSettingsAutosave } from '#lib/settings-autosave.svelte.ts';
	import { Button } from '@openpost/ui/components/button';
	import { Input } from '@openpost/ui/components/input';
	import { Switch } from '@openpost/ui/components/switch';
	import SettingRow from '#lib/postmovo/kit/setting-row.svelte';
	import SettingSection from '#lib/postmovo/kit/setting-section.svelte';
	import {
		captureQueryMutationSession,
		queryMutationSessionIsCurrent,
		settleQueryMutationSession
	} from '#lib/query/authorization-boundary.ts';
	import { queryClient } from '#lib/query/client.ts';
	import { reconcileQueryMutation } from '#lib/query/mutation-reconciliation.ts';
	import { notificationQueryAPI } from '#lib/query/notifications.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { showToast } from '#lib/toast.ts';
	import {
		registerSettingsInitialLoad,
		SETTINGS_INITIAL_LOAD_PARTICIPANT
	} from '#lib/settings-initial-load.svelte.ts';

	let {
		workspaceID,
		workspaceName,
		emailAvailable,
		notify = showToast
	}: {
		workspaceID: string;
		workspaceName: string;
		// Undefined while notification preferences are unknown; reminders stay read-only then.
		emailAvailable: boolean | undefined;
		notify?: typeof showToast;
	} = $props();

	type Settings = components['schemas']['QueueReminderSettings'];

	let lowRunwayEnabled = $state(false);
	let queueEmptiedEnabled = $state(false);
	let runwayDays = $state(7);
	let savedSnapshot = $state('');
	let appliedSettings: Settings | undefined;
	const autosave = getSettingsAutosave();
	let saving = $state(false);
	let saveTimer: ReturnType<typeof setTimeout> | undefined;
	let saveSequence = 0;
	let viewRevision = 0;
	let mutationWorkspaceID = '';
	const settingsQuery = createQuery(
		() => queueReminderSettingsQueryOptions(notificationQueryAPI, workspaceID),
		() => queryClient
	);
	const loading = $derived(settingsQuery.isPending && !settingsQuery.data);
	const error = $derived(
		settingsQuery.isError && !settingsQuery.data
			? toUserMessage(settingsQuery.error, m.notifications_queue_load_failed())
			: ''
	);
	const dirty = $derived(
		JSON.stringify({ lowRunwayEnabled, queueEmptiedEnabled, runwayDays }) !== savedSnapshot
	);
	const runwayValid = $derived(Number.isInteger(runwayDays) && runwayDays >= 1 && runwayDays <= 30);

	onDestroy(() => clearTimeout(saveTimer));

	// Reminders save on their own shortly after each change.
	function scheduleSave() {
		clearTimeout(saveTimer);
		if (emailAvailable !== true) return;
		saveTimer = setTimeout(() => {
			if (saving) scheduleSave();
			else if (dirty && runwayValid) void (autosave ? autosave.track(save()) : save());
		}, 400);
	}
	const reportInitialLoad = registerSettingsInitialLoad(
		SETTINGS_INITIAL_LOAD_PARTICIPANT.queueReminders
	);
	$effect(() => reportInitialLoad(loading));

	$effect(() => {
		const nextWorkspaceID = workspaceID;
		if (nextWorkspaceID === mutationWorkspaceID) return;
		untrack(() => {
			mutationWorkspaceID = nextWorkspaceID;
			viewRevision += 1;
			saving = false;
			savedSnapshot = '';
			appliedSettings = undefined;
		});
	});

	$effect(() => {
		const data = settingsQuery.data;
		if (!data || data === appliedSettings || (savedSnapshot && dirty)) return;
		untrack(() => applySettings(data));
	});

	function applySettings(settings: Settings) {
		appliedSettings = settings;
		lowRunwayEnabled = settings.low_runway_enabled;
		queueEmptiedEnabled = settings.queue_emptied_enabled;
		runwayDays = settings.runway_days;
		savedSnapshot = JSON.stringify({ lowRunwayEnabled, queueEmptiedEnabled, runwayDays });
	}

	async function save() {
		const sequence = ++saveSequence;
		const revision = viewRevision;
		const targetWorkspaceID = workspaceID;
		const session = captureQueryMutationSession();
		saving = true;
		try {
			const {
				data,
				error: apiError,
				response
			} = await client.PUT('/notifications/queue-reminders/{workspace_id}', {
				params: { path: { workspace_id: targetWorkspaceID } },
				body: {
					low_runway_enabled: lowRunwayEnabled,
					queue_emptied_enabled: queueEmptiedEnabled,
					runway_days: runwayDays
				}
			});
			if (!settleQueryMutationSession(session, response)) return;
			if (apiError || !data) {
				if (viewIsCurrent(sequence, revision, targetWorkspaceID, session)) {
					notify(m.notifications_queue_save_failed(), 'error');
				}
				return;
			}
			const reconciled = await reconcileQueryMutation(queryClient, session, {
				cancel: [
					{ queryKey: notificationQueryKeys.queueReminders(targetWorkspaceID), exact: true }
				],
				reconcile: () => {
					if (sequence !== saveSequence) return;
					queryClient.setQueryData(notificationQueryKeys.queueReminders(targetWorkspaceID), data);
				}
			});
			if (!reconciled || !viewIsCurrent(sequence, revision, targetWorkspaceID, session)) return;
			const sent = JSON.stringify({
				lowRunwayEnabled: data.low_runway_enabled,
				queueEmptiedEnabled: data.queue_emptied_enabled,
				runwayDays: data.runway_days
			});
			// Keep edits made while this request was in flight; they save next.
			if (sent === JSON.stringify({ lowRunwayEnabled, queueEmptiedEnabled, runwayDays }))
				applySettings(data);
			else {
				appliedSettings = data;
				savedSnapshot = sent;
				scheduleSave();
			}
		} finally {
			if (sequence === saveSequence && revision === viewRevision) saving = false;
		}
	}

	function viewIsCurrent(
		sequence: number,
		revision: number,
		targetWorkspaceID: string,
		session: ReturnType<typeof captureQueryMutationSession>
	) {
		return (
			sequence === saveSequence &&
			revision === viewRevision &&
			targetWorkspaceID === workspaceID &&
			queryMutationSessionIsCurrent(session)
		);
	}
</script>

<SettingSection
	title={m.notifications_queue_heading()}
	description={emailAvailable === false
		? m.notifications_email_unavailable()
		: settingsQuery.data && !settingsQuery.data.activated
			? m.notifications_queue_inactive()
			: m.notifications_queue_scope({ workspace: workspaceName })}
	testId="queue-reminders"
>
	{#if error}
		<SettingRow label={error}>
			<Button variant="outline" onclick={() => void settingsQuery.refetch()}
				>{m.common_retry()}</Button
			>
		</SettingRow>
	{:else if settingsQuery.data}
		<SettingRow label={m.notifications_queue_low_runway()} for="queue-low-runway">
			<Switch
				id="queue-low-runway"
				bind:checked={lowRunwayEnabled}
				disabled={emailAvailable !== true}
				onCheckedChange={scheduleSave}
			/>
		</SettingRow>
		{#if lowRunwayEnabled && emailAvailable === true}
			<SettingRow label={m.notifications_queue_runway_days()} for="queue-runway-days">
				<Input
					id="queue-runway-days"
					class="w-20"
					type="number"
					min="1"
					max="30"
					aria-invalid={runwayValid ? undefined : true}
					aria-describedby={runwayValid ? undefined : 'queue-runway-days-help'}
					bind:value={runwayDays}
					oninput={scheduleSave}
				/>
				{#snippet below()}
					{#if !runwayValid}
						<p id="queue-runway-days-help" class="text-end text-destructive">
							{m.notifications_queue_runway_range()}
						</p>
					{/if}
				{/snippet}
			</SettingRow>
		{/if}
		<SettingRow label={m.notifications_queue_emptied()} for="queue-emptied">
			<Switch
				id="queue-emptied"
				bind:checked={queueEmptiedEnabled}
				disabled={emailAvailable !== true}
				onCheckedChange={scheduleSave}
			/>
		</SettingRow>
	{/if}
</SettingSection>
