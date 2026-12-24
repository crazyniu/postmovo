<script lang="ts">
	// The week of one queue: a row for every day with its times, whether it is
	// on, and a line to add a time to one day or to many.
	import { createQuery } from '@tanstack/svelte-query';
	import { Badge } from '@openpost/ui/components/badge';
	import { Button } from '@openpost/ui/components/button';
	import { Input } from '@openpost/ui/components/input';
	import { Skeleton } from '@openpost/ui/components/skeleton';
	import { Switch } from '@openpost/ui/components/switch';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import AppSelect from '#lib/components/app-select.svelte';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { showToast } from '#lib/toast.ts';
	import {
		addSlots,
		channelSlotsQueryOptions,
		removeSlots,
		setSlotsActive,
		suggestSlots,
		workspaceSlotsQueryOptions
	} from '../channels/api.ts';
	import { dayIsOn, daysFor, daysMissingTime, slotsByDay } from '../channels/schedule.ts';
	import SettingRow from '../kit/setting-row.svelte';
	import SettingSection from '../kit/setting-section.svelte';
	import { createSaving } from './saving.svelte.ts';

	let {
		workspaceId,
		channelId,
		canManage
	}: { workspaceId: string; channelId: string; canManage: boolean } = $props();

	const slotsQuery = createQuery(() => channelSlotsQueryOptions(workspaceId, channelId));
	const slots = $derived(slotsQuery.data ?? []);
	const byDay = $derived(slotsByDay(slots));
	// What applies while this queue has no times of its own.
	const shared = createQuery(() => ({
		...workspaceSlotsQueryOptions(workspaceId),
		enabled: slotsQuery.data?.length === 0
	}));
	const week = $derived(
		[0, 1, 2, 3, 4, 5, 6].map((step) => (step + workspaceCtx.weekStartsOn) % 7)
	);
	const saving = createSaving();
	const locked = $derived(!canManage || saving.busy);

	const locale = $derived(getLocaleTag());
	const weekdays = $derived(new Intl.DateTimeFormat(locale, { weekday: 'long', timeZone: 'UTC' }));
	const times = $derived(
		new Intl.DateTimeFormat(locale, { hour: 'numeric', minute: '2-digit', timeZone: 'UTC' })
	);
	// 2023-01-01 was a Sunday.
	const dayName = (day: number) => weekdays.format(Date.UTC(2023, 0, 1 + day));
	const timeName = (slot: { local_hour: number; local_minute: number }) =>
		times.format(Date.UTC(2023, 0, 1, slot.local_hour, slot.local_minute));

	const dayChoices = $derived([
		{ value: 'every', label: m.workflows_interval_daily() },
		{ value: 'weekdays', label: m.postmovo_channel_weekdays() },
		{ value: 'weekends', label: m.postmovo_channel_weekends() },
		...week.map((day) => ({ value: String(day), label: dayName(day) }))
	]);
	let dayChoice = $state('every');
	let newTime = $state('09:00');
	let clearOpen = $state(false);

	async function addTime() {
		const [hour, minute] = newTime.split(':').map(Number);
		if (hour === undefined || minute === undefined || Number.isNaN(hour) || Number.isNaN(minute))
			return;
		const missing = daysMissingTime(slots, daysFor(dayChoice), hour, minute);
		if (missing.length === 0) {
			showToast(m.postmovo_channel_time_exists(), 'warning');
			return;
		}
		await saving.run(() => addSlots(workspaceId, channelId, missing, hour, minute));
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

<SettingSection
	title={m.postmovo_channel_posting_times()}
	description={canManage
		? m.postmovo_channel_posting_times_hint()
		: m.postmovo_channel_admin_only()}
	testId="queue-times"
>
	{#snippet tools()}
		{#if canManage}
			<div class="flex shrink-0 gap-2">
				{#if slots.length > 0}
					<Button variant="ghost" disabled={saving.busy} onclick={() => (clearOpen = true)}
						>{m.postmovo_channel_clear_all()}</Button
					>
				{/if}
				<Button
					variant="outline"
					disabled={saving.busy}
					onclick={() => void saving.run(() => suggestSlots(workspaceId, channelId))}
				>
					<ThemeIcon role="sparkles" class="size-4" />{m.postmovo_channel_suggest_times()}
				</Button>
			</div>
		{/if}
	{/snippet}

	{#if canManage}
		<SettingRow label={m.settings_add_time()} for="queue-new-day">
			<form
				class="flex flex-wrap justify-end gap-2"
				onsubmit={(event) => {
					event.preventDefault();
					void addTime();
				}}
			>
				<AppSelect id="queue-new-day" bind:value={dayChoice} options={dayChoices} class="w-36" />
				<Input
					type="time"
					class="w-32"
					bind:value={newTime}
					aria-label={m.postmovo_channel_at()}
					required
				/>
				<Button type="submit" disabled={saving.busy}>{m.common_add()}</Button>
			</form>
		</SettingRow>
	{/if}
	{#if slotsQuery.isPending}
		{#each week as day (day)}
			<SettingRow label={dayName(day)}><Skeleton class="h-6 w-40" /></SettingRow>
		{/each}
	{:else}
		{#each week as day (day)}
			{@const daySlots = byDay[day] ?? []}
			{@const on = dayIsOn(daySlots)}
			<SettingRow label={dayName(day)} testId="queue-day">
				<ul class={['flex flex-wrap justify-end gap-1.5', !on && 'opacity-50']}>
					{#each daySlots as slot (slot.id)}
						<li>
							<Badge class="tabular-nums">
								{timeName(slot)}
								{#if canManage}
									<button
										type="button"
										class="-me-1 grid size-4 place-items-center rounded-[4px] hover:bg-navigation-hover focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
										disabled={saving.busy}
										aria-label={m.postmovo_channel_remove_time({
											time: timeName(slot),
											day: dayName(day)
										})}
										onclick={() =>
											void saving.run(() => removeSlots(workspaceId, channelId, [slot.id]))}
									>
										<ThemeIcon role="close" class="size-3" />
									</button>
								{/if}
							</Badge>
						</li>
					{:else}
						<li class="text-muted-foreground">{m.postmovo_channel_no_times()}</li>
					{/each}
				</ul>
				{#if daySlots.length > 0}
					<Switch
						checked={on}
						disabled={locked}
						aria-label={m.postmovo_channel_day_on({ day: dayName(day) })}
						onCheckedChange={(value) =>
							void saving.run(() =>
								setSlotsActive(
									workspaceId,
									channelId,
									daySlots.map((slot) => slot.id),
									value
								)
							)}
					/>
				{/if}
			</SettingRow>
		{/each}
	{/if}

	{#snippet after()}
		{#if slotsQuery.error}
			<InlineNotice
				tone="error"
				message={toUserMessage(slotsQuery.error, m.postmovo_channel_schedule_load_failed())}
			/>
		{:else if slotsQuery.isSuccess && slots.length === 0 && shared.data}
			<p class="text-muted-foreground">
				{shared.data.length === 0
					? m.postmovo_channel_uses_standard_times()
					: m.postmovo_channel_uses_workspace_times()}
			</p>
		{/if}
	{/snippet}
</SettingSection>

<DestructiveConfirmDialog
	bind:open={clearOpen}
	title={m.postmovo_channel_clear_title()}
	description={m.postmovo_channel_clear_body()}
	confirmLabel={m.postmovo_channel_clear_all()}
	onConfirm={clearAll}
/>
