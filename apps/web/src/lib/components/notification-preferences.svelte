<script lang="ts">
	import { Tip } from '@openpost/ui/components/tooltip';
	import * as Select from '@openpost/ui/components/select';
	import {
		notificationPreferencesQueryOptions,
		notificationQueryKeys
	} from '@openpost/query-catalog';
	import { createQuery } from '@tanstack/svelte-query';
	import { onDestroy, untrack } from 'svelte';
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
	import { notificationQueryAPI } from '#lib/query/notifications.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { showToast } from '#lib/toast.ts';
	import {
		notificationTopicEmailFrequencies,
		notificationTopicGroups,
		notificationTopicLabel,
		type NotificationTopicDefinition
	} from '#lib/notification-topics.ts';
	import { featureVisibilityQueryOptions } from '#lib/postmovo/shell.ts';
	import { visibleNotificationTopics } from '#lib/postmovo/settings-areas.ts';
	import { notificationTopicDescription } from '#lib/postmovo/notifications/topic-descriptions.ts';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import PageLoading from '#lib/components/page-loading.svelte';
	import SectionHeader from '#lib/components/section-header.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { getSettingsAutosave } from '#lib/settings-autosave.svelte.ts';
	import NotificationMutes from '#lib/components/notification-mutes.svelte';
	import QueueReminderSettings from '#lib/components/queue-reminder-settings.svelte';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { Button } from '@openpost/ui/components/button';
	import { Checkbox } from '@openpost/ui/components/checkbox';
	import { Input } from '@openpost/ui/components/input';
	import TimezoneSelect from '#lib/components/timezone-select.svelte';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import {
		registerSettingsInitialLoad,
		SETTINGS_INITIAL_LOAD_PARTICIPANT
	} from '#lib/settings-initial-load.svelte.ts';

	type ChannelPreference = components['schemas']['ChannelPreference'];
	type Preferences = Record<string, ChannelPreference>;
	type EmailFrequency = 'off' | 'immediate' | 'daily';

	let {
		workspaceID = '',
		workspaceName = '',
		notify = showToast
	}: {
		workspaceID?: string;
		workspaceName?: string;
		notify?: typeof showToast;
	} = $props();

	const autosave = getSettingsAutosave();
	let saving = $state(false);
	let saveTimer: ReturnType<typeof setTimeout> | undefined;
	let saveRequestSequence = 0;
	let saveViewRevision = 0;
	let mutationWorkspaceID = '';
	let preferences = $state.raw<Preferences>({});
	let topicDefinitions = $state.raw<NotificationTopicDefinition[]>([]);
	// PostMovo fork: leave out topics of admin-only areas, such as workflow approvals.
	const featureVisibility = createQuery(
		() => featureVisibilityQueryOptions(),
		() => queryClient
	);
	const eventGroups = $derived(
		notificationTopicGroups(
			visibleNotificationTopics(topicDefinitions, featureVisibility.data?.hidden ?? undefined)
		)
	);
	let savedSnapshot = $state('');
	let emailAvailable = $state(false);
	let emailAddress = $state('');
	let digestTime = $state('09:00');
	let digestTimezone = $state('UTC');
	const dirty = $derived(
		JSON.stringify({ preferences, digest_time: digestTime, digest_timezone: digestTimezone }) !==
			savedSnapshot
	);
	const preferencesQuery = createQuery(
		() => notificationPreferencesQueryOptions(notificationQueryAPI),
		() => queryClient
	);
	const loading = $derived(preferencesQuery.isPending && !preferencesQuery.data);
	const initialError = $derived(
		preferencesQuery.isError && !preferencesQuery.data
			? queryErrorMessage(preferencesQuery.error)
			: ''
	);
	const staleError = $derived(
		preferencesQuery.isError && preferencesQuery.data
			? queryErrorMessage(preferencesQuery.error)
			: ''
	);
	const reportInitialLoad = registerSettingsInitialLoad(
		SETTINGS_INITIAL_LOAD_PARTICIPANT.notifications
	);
	$effect(() => reportInitialLoad(loading));
	let appliedPreferences: components['schemas']['PreferenceSettings'] | undefined;

	$effect(() => {
		const nextWorkspaceID = workspaceID;
		if (nextWorkspaceID === mutationWorkspaceID) return;
		untrack(() => {
			mutationWorkspaceID = nextWorkspaceID;
			saveViewRevision += 1;
			saving = false;
		});
	});

	onDestroy(() => clearTimeout(saveTimer));

	// Preferences save on their own shortly after each change, so a run of
	// clicks becomes one request.
	function scheduleSave() {
		clearTimeout(saveTimer);
		saveTimer = setTimeout(() => {
			if (saving) scheduleSave();
			else if (dirty && digestTime) void (autosave ? autosave.track(save()) : save());
		}, 400);
	}

	$effect(() => {
		const data = preferencesQuery.data;
		if (!data || data === appliedPreferences || (savedSnapshot && dirty)) return;
		untrack(() => {
			appliedPreferences = data;
			applyPreferences(data);
		});
	});

	function applyPreferences(data: components['schemas']['PreferenceSettings']) {
		preferences = data.preferences;
		topicDefinitions = data.topic_definitions ?? [];
		digestTime = data.digest_configured ? data.digest_time : '09:00';
		digestTimezone = data.digest_configured
			? data.digest_timezone
			: Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC';
		savedSnapshot = JSON.stringify({
			preferences: data.preferences,
			digest_time: digestTime,
			digest_timezone: digestTimezone
		});
		emailAvailable = data.email_available;
		emailAddress = data.email_address;
	}

	function preferenceFor(definition: NotificationTopicDefinition): ChannelPreference {
		return preferences[definition.id] ?? definition.default_preference;
	}

	function preferenceForID(eventType: string): ChannelPreference {
		const definition = topicDefinitions.find((candidate) => candidate.id === eventType);
		return preferences[eventType] ?? definition?.default_preference ?? fallbackPreference();
	}

	function fallbackPreference(): ChannelPreference {
		return { in_app: false, email_frequency: 'off' };
	}

	function updateInApp(eventType: string, enabled: boolean) {
		preferences = {
			...preferences,
			[eventType]: { ...preferenceForID(eventType), in_app: enabled }
		};
		scheduleSave();
	}

	function updateEmailFrequency(eventType: string, frequency: string | undefined) {
		const parsedFrequency = parseEmailFrequency(frequency);
		if (!parsedFrequency) return;
		preferences = {
			...preferences,
			[eventType]: {
				...preferenceForID(eventType),
				email_frequency: parsedFrequency
			}
		};
		scheduleSave();
	}

	function parseEmailFrequency(frequency: string | undefined): EmailFrequency | null {
		switch (frequency) {
			case 'off':
			case 'immediate':
			case 'daily':
				return frequency;
			default:
				return null;
		}
	}

	async function save() {
		const view = {
			session: captureQueryMutationSession(),
			requestSequence: ++saveRequestSequence,
			viewRevision: saveViewRevision,
			workspaceID
		} satisfies {
			session: QueryMutationSession;
			requestSequence: number;
			viewRevision: number;
			workspaceID: string;
		};
		const body = {
			preferences,
			digest_time: digestTime,
			digest_timezone: digestTimezone
		};
		saving = true;
		try {
			const {
				data,
				error: apiError,
				response
			} = await client.PUT('/notifications/preferences', { body });
			if (!settleQueryMutationSession(view.session, response)) return;
			if (apiError || !data) {
				if (saveViewIsCurrent(view)) {
					notify(
						apiError?.status === 400
							? m.notifications_preferences_invalid()
							: m.notifications_preferences_save_failed(),
						'error'
					);
				}
				return;
			}
			const reconciled = await reconcileQueryMutation(queryClient, view.session, {
				cancel: [{ queryKey: notificationQueryKeys.preferences(), exact: true }],
				reconcile: () => {
					if (view.requestSequence !== saveRequestSequence) return;
					queryClient.setQueryData(notificationQueryKeys.preferences(), data);
				}
			});
			if (!reconciled || !saveViewIsCurrent(view)) return;
			// Keep edits made while this request was in flight; they save next.
			if (
				JSON.stringify(body) ===
				JSON.stringify({ preferences, digest_time: digestTime, digest_timezone: digestTimezone })
			)
				applyPreferences(data);
			else {
				savedSnapshot = JSON.stringify(body);
				scheduleSave();
			}
		} finally {
			if (view.requestSequence === saveRequestSequence && view.viewRevision === saveViewRevision) {
				saving = false;
			}
		}
	}

	function saveViewIsCurrent(view: {
		session: QueryMutationSession;
		requestSequence: number;
		viewRevision: number;
		workspaceID: string;
	}) {
		return (
			view.requestSequence === saveRequestSequence &&
			view.viewRevision === saveViewRevision &&
			view.workspaceID === workspaceID &&
			queryMutationSessionIsCurrent(view.session)
		);
	}

	function queryErrorMessage(cause: unknown) {
		return toUserMessage(cause, m.notifications_preferences_load_failed());
	}

	function frequencyLabel(frequency: string) {
		if (frequency === 'daily') return m.notifications_email_frequency_daily();
		if (frequency === 'immediate') return m.notifications_email_frequency_immediate();
		return m.notifications_email_frequency_off();
	}
</script>

{#snippet emailFrequencyControl(
	definition: NotificationTopicDefinition,
	preference: ChannelPreference,
	triggerClass: string
)}
	<Select.Root
		type="single"
		value={preference.email_frequency}
		disabled={!emailAvailable || !definition.email_mutable}
		onValueChange={(value) => updateEmailFrequency(definition.id, value)}
	>
		<Select.Trigger
			class={triggerClass}
			aria-label={`${notificationTopicLabel(definition.id)} · ${m.notifications_email_frequency()}`}
		>
			{frequencyLabel(preference.email_frequency)}
		</Select.Trigger>
		<Select.Content>
			{#each notificationTopicEmailFrequencies(definition) as frequency (frequency)}
				<Select.Item value={frequency}>{frequencyLabel(frequency)}</Select.Item>
			{/each}
		</Select.Content>
	</Select.Root>
{/snippet}

{#if loading}
	<PageLoading layout="list" label={m.common_loading()} items={5} />
{:else if initialError}
	<InlineNotice tone="error" message={initialError}>
		{#snippet actions()}
			<Button variant="outline" size="sm" onclick={() => void preferencesQuery.refetch()}
				>{m.common_retry()}</Button
			>
		{/snippet}
	</InlineNotice>
{:else}
	<div class="mx-auto max-w-3xl space-y-6">
		{#if staleError}
			<InlineNotice tone="error" message={staleError}>
				{#snippet actions()}
					<Button variant="outline" size="sm" onclick={() => void preferencesQuery.refetch()}
						>{m.common_retry()}</Button
					>
				{/snippet}
			</InlineNotice>
		{/if}
		<!-- PostMovo fork: Buffer's layout. Chips jump to a group; each group is a card
			whose rows name the event, say what it is about, and hold its two controls. -->
		<div class="flex flex-wrap gap-2" role="group" aria-label={m.postmovo_notify_groups()}>
			{#each eventGroups as group (group.id)}
				<Button
					variant="outline"
					size="sm"
					class="[@media(pointer:coarse)]:min-h-11"
					onclick={() =>
						document
							.getElementById(`notification-group-${group.id}`)
							?.scrollIntoView({ block: 'start' })}>{group.label}</Button
				>
			{/each}
		</div>

		<SectionHeader title={m.notifications_delivery_heading()} />

		<p class="text-sm text-muted-foreground" data-testid="notification-email-line">
			{emailAvailable
				? m.notifications_email_recipient({ email: emailAddress })
				: m.postmovo_notify_email_off()}
		</p>

		{#each eventGroups as group (group.id)}
			<section
				id={`notification-group-${group.id}`}
				class="scroll-mt-24 overflow-hidden rounded-xl border"
				aria-labelledby={`notification-group-${group.id}-title`}
				data-testid="notification-group"
			>
				<header
					class="grid grid-cols-[1fr_3.5rem] items-center gap-3 border-b bg-muted/40 px-4 py-3 text-sm font-medium sm:grid-cols-[1fr_3.5rem_9.5rem]"
				>
					<h2 id={`notification-group-${group.id}-title`}>
						<span class="sr-only">{m.notifications_event()}:</span>
						{group.label}
					</h2>
					<span class="text-center">{m.notifications_in_app()}</span>
					<span class="hidden text-center sm:block">{m.common_email()}</span>
				</header>
				<div class="divide-y">
					{#each group.topics as definition (definition.id)}
						{@const eventType = definition.id}
						{@const preference = preferenceFor(definition)}
						{@const description = notificationTopicDescription(eventType)}
						<div
							class="grid grid-cols-[1fr_3.5rem] items-center gap-x-3 gap-y-2 px-4 py-3 sm:grid-cols-[1fr_3.5rem_9.5rem]"
						>
							<div class="min-w-0">
								<p class="text-sm font-medium">{notificationTopicLabel(eventType)}</p>
								{#if description}
									<p class="mt-0.5 text-xs text-muted-foreground">{description}</p>
								{/if}
							</div>
							<span class="flex min-h-11 items-center justify-center">
								{#if definition.in_app_mutable}
									<Checkbox
										checked={preference.in_app}
										aria-label={`${notificationTopicLabel(eventType)} · ${m.notifications_in_app()}`}
										onCheckedChange={(checked) => updateInApp(eventType, checked)}
									/>
								{:else}
									<Tip label={m.notifications_in_app_required()}>
										{#snippet trigger(tipProps)}
											<span
												{...tipProps}
												tabindex="-1"
												class="inline-flex items-center text-muted-foreground"
											>
												<ThemeIcon role="lock" class="size-4" aria-hidden="true" />
												<span class="sr-only">{m.notifications_in_app_required()}</span>
											</span>
										{/snippet}
									</Tip>
								{/if}
							</span>
							<div class="col-span-2 sm:col-span-1">
								{@render emailFrequencyControl(
									definition,
									preference,
									'w-full [@media(pointer:coarse)]:min-h-11'
								)}
							</div>
						</div>
					{/each}
				</div>
			</section>
		{/each}

		{#if emailAvailable}
			<section class="rounded-xl border p-4" aria-labelledby="notification-digest">
				<h2 id="notification-digest" class="text-sm font-medium">{m.postmovo_notify_digest()}</h2>
				<p class="mt-0.5 text-xs text-muted-foreground">{m.postmovo_notify_digest_body()}</p>
				<div class="mt-3 grid gap-4 sm:grid-cols-2">
					<div class="space-y-2">
						<label class="text-sm font-medium" for="notification-digest-time">
							{m.notifications_digest_time()}
						</label>
						<Input
							id="notification-digest-time"
							bind:value={digestTime}
							type="time"
							onchange={scheduleSave}
						/>
					</div>
					<div class="space-y-2">
						<label class="text-sm font-medium" for="notification-digest-timezone">
							{m.common_timezone()}
						</label>
						<TimezoneSelect
							id="notification-digest-timezone"
							bind:value={digestTimezone}
							onchange={scheduleSave}
						/>
					</div>
				</div>
			</section>
		{/if}

		<NotificationMutes {workspaceID} {workspaceName} {notify} queryStatus="parent" />
	</div>
{/if}

<!-- Queue reminders load on their own, so a preferences failure never hides them or holds the
	settings page skeleton open. -->
{#if workspaceID && workspaceCtx.currentWorkspace?.can_edit}
	<div class="mt-6" hidden={loading}>
		<QueueReminderSettings
			{workspaceID}
			{workspaceName}
			emailAvailable={preferencesQuery.data?.email_available}
			{notify}
		/>
	</div>
{/if}
