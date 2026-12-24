<script lang="ts">
	// PostMovo fork: Buffer's channel posting schedule. Each channel has its own
	// time zone and weekly posting times; Add to Queue fills them in order.
	import { createQuery } from '@tanstack/svelte-query';
	import { workspaceAccountsQueryOptions } from '@openpost/query-catalog';
	import { Button } from '@openpost/ui/components/button';
	import { Checkbox } from '@openpost/ui/components/checkbox';
	import { Input } from '@openpost/ui/components/input';
	import { Label } from '@openpost/ui/components/label';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import AppSelect from '#lib/components/app-select.svelte';
	import AsyncActionButton from '#lib/components/async-action-button.svelte';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import PageContainer from '#lib/components/page-container.svelte';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import TimezoneSelect from '#lib/components/timezone-select.svelte';
	import { destinationAccountLabel } from '#lib/components/account-presentation.ts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { queryAPI } from '#lib/query/api.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { showToast } from '#lib/toast.ts';
	import {
		addSlots,
		channelSettingsQueryOptions,
		channelSlotsQueryOptions,
		removeSlots,
		setChannelTimezone,
		setSlotsActive,
		suggestSlots
	} from './api.ts';
	import { dayIsOn, daysFor, daysMissingTime, slotsByDay } from './schedule.ts';
	import ChannelGoal from '../publish/channel-goal.svelte';
	import QueuePauseSection from './queue-pause-section.svelte';
	import { socialAccountName } from '#lib/utils.ts';

	let { channelId }: { channelId: string } = $props();

	const workspaceId = $derived(workspaceCtx.currentWorkspace?.id ?? '');
	const canManage = $derived(workspaceCtx.currentWorkspace?.role === 'admin');
	const canEdit = $derived(workspaceCtx.currentWorkspace?.can_edit === true);
	const accountsQuery = createQuery(() => workspaceAccountsQueryOptions(queryAPI, workspaceId));
	const account = $derived(accountsQuery.data?.find((item) => item.id === channelId));
	const slotsQuery = createQuery(() => channelSlotsQueryOptions(workspaceId, channelId));
	const settingsQuery = createQuery(() => channelSettingsQueryOptions(workspaceId, channelId));
	const slots = $derived(slotsQuery.data ?? []);
	const days = $derived(slotsByDay(slots));
	const loading = $derived(accountsQuery.isPending || slotsQuery.isPending);
	const loadError = $derived(
		slotsQuery.error
			? toUserMessage(slotsQuery.error, m.postmovo_channel_schedule_load_failed())
			: ''
	);

	const locale = $derived(getLocaleTag());
	const weekdayName = $derived(
		new Intl.DateTimeFormat(locale, { weekday: 'long', timeZone: 'UTC' })
	);
	const timeFormat = $derived(
		new Intl.DateTimeFormat(locale, { hour: 'numeric', minute: '2-digit', timeZone: 'UTC' })
	);
	// 2023-01-01 was a Sunday.
	const dayName = (day: number) => weekdayName.format(Date.UTC(2023, 0, 1 + day));
	const timeLabel = (hour: number, minute: number) =>
		timeFormat.format(Date.UTC(2023, 0, 1, hour, minute));

	const dayChoices = $derived([
		{ value: 'every', label: m.workflows_interval_daily() },
		{ value: 'weekdays', label: m.postmovo_channel_weekdays() },
		{ value: 'weekends', label: m.postmovo_channel_weekends() },
		...[0, 1, 2, 3, 4, 5, 6].map((day) => ({ value: String(day), label: dayName(day) }))
	]);
	let dayChoice = $state<string>('every');
	let newTime = $state('09:00');
	let busy = $state(false);
	let clearOpen = $state(false);

	async function run(action: () => Promise<void>, failure: string, success?: string) {
		busy = true;
		try {
			await action();
			if (success) showToast(success, 'success');
		} catch (cause) {
			showToast(toUserMessage(cause, failure), 'error');
		} finally {
			busy = false;
		}
	}

	async function addTime() {
		const [hour, minute] = newTime.split(':').map(Number);
		if (hour === undefined || minute === undefined || Number.isNaN(hour) || Number.isNaN(minute))
			return;
		const missing = daysMissingTime(slots, daysFor(dayChoice), hour, minute);
		if (missing.length === 0) {
			showToast(m.postmovo_channel_time_exists(), 'warning');
			return;
		}
		await run(
			() => addSlots(workspaceId, channelId, missing, hour, minute),
			m.postmovo_channel_schedule_save_failed()
		);
	}

	async function clearAll(): Promise<DestructiveActionOutcome> {
		try {
			await removeSlots(
				workspaceId,
				channelId,
				slots.map((slot) => slot.id)
			);
			return { ok: true };
		} catch (cause) {
			return {
				ok: false,
				message: toUserMessage(cause, m.postmovo_channel_schedule_save_failed())
			};
		}
	}
</script>

<PageContainer
	title={m.postmovo_sidebar_channel_settings()}
	themeIconRole="settings"
	headerActionLayout="inline"
	{loading}
	loadingLayout="list"
>
	{#snippet leading()}
		<Button
			variant="ghost"
			size="icon-sm"
			class="-ms-2 -me-1"
			aria-label={m.postmovo_queues()}
			href={resolveAppPath('/queues')}
		>
			<ThemeIcon role="arrow-left" class="size-5" />
		</Button>
	{/snippet}

	{#if !account}
		<InlineNotice tone="error" message={m.postmovo_channel_not_found()} />
	{:else}
		<div class="flex flex-col gap-8">
			<div class="flex items-center gap-3">
				<SocialAccountAvatar
					name={socialAccountName(account)}
					platform={account.platform}
					avatarUrl={account.account_avatar_url}
				/>
				<div class="min-w-0">
					<p class="truncate font-medium">{destinationAccountLabel(account)}</p>
					<ChannelGoal
						{workspaceId}
						channel={channelId}
						timeZone={workspaceCtx.settings.timezone || 'UTC'}
						weekStartsOn={workspaceCtx.weekStartsOn}
						{canEdit}
					/>
				</div>
			</div>

			<QueuePauseSection
				{workspaceId}
				{channelId}
				channelName={destinationAccountLabel(account)}
				{canEdit}
			/>

			<section class="flex flex-col gap-3" aria-labelledby="channel-timezone">
				<div>
					<h2 id="channel-timezone" class="font-semibold">{m.common_timezone()}</h2>
					<p class="text-sm text-muted-foreground">{m.postmovo_channel_timezone_hint()}</p>
				</div>
				<div class="max-w-sm">
					<TimezoneSelect
						id="channel-timezone-select"
						value={settingsQuery.data?.effective_timezone ?? 'UTC'}
						disabled={!canManage || busy || !settingsQuery.data}
						onchange={(zone) =>
							void run(
								() => setChannelTimezone(workspaceId, channelId, zone),
								m.postmovo_channel_schedule_save_failed(),
								m.postmovo_channel_timezone_saved()
							)}
					/>
				</div>
			</section>

			<section class="flex flex-col gap-4" aria-labelledby="channel-slots">
				<div class="flex flex-wrap items-start justify-between gap-3">
					<div class="max-w-2xl">
						<h2 id="channel-slots" class="font-semibold">{m.postmovo_channel_posting_times()}</h2>
						<p class="text-sm text-muted-foreground">{m.postmovo_channel_posting_times_hint()}</p>
					</div>
					{#if canManage}
						<AsyncActionButton
							variant="outline"
							state={busy ? 'pending' : 'idle'}
							label={m.postmovo_channel_suggest_times()}
							icon="sparkles"
							onclick={() =>
								run(
									() => suggestSlots(workspaceId, channelId),
									m.postmovo_channel_schedule_save_failed()
								)}
						/>
					{/if}
				</div>

				{#if loadError}
					<InlineNotice tone="error" message={loadError} />
				{:else if slots.length === 0}
					<InlineNotice tone="info" message={m.postmovo_channel_uses_workspace_times()} />
				{/if}

				<div
					class="grid grid-cols-1 gap-2 sm:grid-cols-2 lg:grid-cols-7"
					data-testid="channel-slot-days"
				>
					{#each days as daySlots, day (day)}
						{@const on = dayIsOn(daySlots)}
						<div class="flex flex-col gap-2 rounded-lg border p-3">
							<div class="flex items-center justify-between gap-2">
								<span class="text-sm font-medium">{dayName(day)}</span>
								{#if daySlots.length > 0}
									<Label class="flex items-center gap-1.5 text-xs text-muted-foreground">
										<Checkbox
											checked={on}
											disabled={!canManage || busy}
											aria-label={m.postmovo_channel_day_on({ day: dayName(day) })}
											onCheckedChange={(value) =>
												void run(
													() =>
														setSlotsActive(
															workspaceId,
															channelId,
															daySlots.map((slot) => slot.id),
															value === true
														),
													m.postmovo_channel_schedule_save_failed()
												)}
										/>
										{on ? m.settings_configuration_enabled() : m.settings_configuration_disabled()}
									</Label>
								{/if}
							</div>
							{#if daySlots.length === 0}
								<p class="text-xs text-muted-foreground">{m.postmovo_channel_no_times()}</p>
							{/if}
							<ul class={['flex flex-col gap-1', !on && 'opacity-50']}>
								{#each daySlots as slot (slot.id)}
									<li
										class="group flex items-center justify-between rounded-md bg-muted px-2 py-1 text-sm"
									>
										<span>{timeLabel(slot.local_hour, slot.local_minute)}</span>
										{#if canManage}
											<Button
												variant="ghost"
												size="icon-sm"
												class="size-11 text-muted-foreground md:size-6"
												disabled={busy}
												aria-label={m.postmovo_channel_remove_time({
													time: timeLabel(slot.local_hour, slot.local_minute),
													day: dayName(day)
												})}
												onclick={() =>
													run(
														() => removeSlots(workspaceId, channelId, [slot.id]),
														m.postmovo_channel_schedule_save_failed()
													)}
											>
												<ThemeIcon role="close" class="size-3.5" />
											</Button>
										{/if}
									</li>
								{/each}
							</ul>
						</div>
					{/each}
				</div>

				{#if canManage}
					<form
						class="flex flex-wrap items-end gap-3 rounded-lg border bg-muted/40 p-3"
						onsubmit={(event) => {
							event.preventDefault();
							void addTime();
						}}
					>
						<div class="flex flex-col gap-1.5">
							<Label for="channel-new-day">{m.postmovo_channel_add_time_for()}</Label>
							<AppSelect
								id="channel-new-day"
								bind:value={dayChoice}
								options={dayChoices}
								class="w-44"
							/>
						</div>
						<div class="flex flex-col gap-1.5">
							<Label for="channel-new-time">{m.postmovo_channel_at()}</Label>
							<Input id="channel-new-time" type="time" bind:value={newTime} class="w-36" required />
						</div>
						<Button type="submit" disabled={busy}>{m.settings_add_time()}</Button>
						<span class="flex-1"></span>
						{#if slots.length > 0}
							<Button
								type="button"
								variant="ghost"
								disabled={busy}
								onclick={() => (clearOpen = true)}
							>
								{m.postmovo_channel_clear_all()}
							</Button>
						{/if}
					</form>
				{:else}
					<p class="text-sm text-muted-foreground">{m.postmovo_channel_admin_only()}</p>
				{/if}
			</section>
		</div>
	{/if}
</PageContainer>

<DestructiveConfirmDialog
	bind:open={clearOpen}
	title={m.postmovo_channel_clear_title()}
	description={m.postmovo_channel_clear_body()}
	confirmLabel={m.postmovo_channel_clear_all()}
	onConfirm={clearAll}
/>
