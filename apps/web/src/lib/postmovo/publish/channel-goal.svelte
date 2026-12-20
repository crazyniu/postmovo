<script lang="ts">
	// PostMovo fork: Buffer's weekly posting goal under a channel's name. Shows
	// this week's sent posts against the goal; editors set or remove it here.
	import { createQuery } from '@tanstack/svelte-query';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { Button } from '@openpost/ui/components/button';
	import { Input } from '@openpost/ui/components/input';
	import * as Popover from '@openpost/ui/components/popover';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { showToast } from '#lib/toast.ts';
	import { postingGoalsQueryOptions, setPostingGoal } from './api.ts';
	import { addDays, calendarDays, zonedDayStart } from './calendar.ts';
	import { dayInZone } from './queue.ts';

	let {
		workspaceId,
		channel,
		timeZone,
		weekStartsOn,
		canEdit
	}: {
		workspaceId: string;
		channel: string;
		timeZone: string;
		weekStartsOn: number;
		canEdit: boolean;
	} = $props();

	const weekStart = $derived(
		calendarDays(dayInZone(new Date(), timeZone), 'week', weekStartsOn)[0]
	);
	const from = $derived(zonedDayStart(weekStart, timeZone).toISOString());
	const before = $derived(zonedDayStart(addDays(weekStart, 7), timeZone).toISOString());
	const goals = createQuery(() => postingGoalsQueryOptions(workspaceId, from, before));
	const goal = $derived(goals.data?.find((item) => item.social_account_id === channel));
	const reached = $derived(Boolean(goal && goal.sent >= goal.weekly_posts));

	let open = $state(false);
	let draft = $state('');
	let saving = $state(false);
	const draftNumber = $derived(Number(draft));
	const valid = $derived(Number.isInteger(draftNumber) && draftNumber >= 1 && draftNumber <= 100);

	function openChange(next: boolean) {
		open = next;
		if (next) draft = String(goal?.weekly_posts ?? 3);
	}
	// The streak's "Set a posting goal" lands here with ?goal=set: open the
	// editor once and drop the parameter, so a reload does not reopen it.
	$effect(() => {
		if (!canEdit || !goals.isSuccess || page.url.searchParams.get('goal') !== 'set') return;
		openChange(true);
		const url = new URL(page.url.href);
		url.searchParams.delete('goal');
		void goto(url, { replace: true, reset: false });
	});
	async function save(weeklyPosts: number) {
		saving = true;
		try {
			await setPostingGoal(workspaceId, channel, weeklyPosts);
			open = false;
		} catch (error) {
			showToast(toUserMessage(error, m.postmovo_goal_save_failed()), 'error');
		} finally {
			saving = false;
		}
	}
</script>

{#snippet label()}
	<ThemeIcon
		role="favorite"
		class={['size-3.5', reached ? 'text-success-foreground' : 'text-muted-foreground']}
	/>
	{#if goal}
		{m.postmovo_goal_progress({ sent: goal.sent, goal: goal.weekly_posts })}
	{:else}
		{m.postmovo_goal_set()}
	{/if}
{/snippet}

{#if goals.isSuccess && (goal || canEdit)}
	{#if canEdit}
		<Popover.Root {open} onOpenChange={openChange}>
			<Popover.Trigger>
				{#snippet child({ props })}
					<button
						{...props}
						type="button"
						class="-ms-1 inline-flex items-center gap-1.5 rounded-md px-1 py-0.5 text-sm text-muted-foreground hover:bg-muted hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
						data-testid="channel-goal">{@render label()}</button
					>
				{/snippet}
			</Popover.Trigger>
			<Popover.Content align="start" class="w-72">
				<form
					class="flex flex-col gap-3"
					onsubmit={(event) => {
						event.preventDefault();
						if (valid) void save(draftNumber);
					}}
				>
					<label class="flex flex-col gap-1.5 text-sm font-medium">
						{m.create_week_goal()}
						<Input type="number" min="1" max="100" step="1" bind:value={draft} required />
					</label>
					<div class="flex items-center gap-2">
						<Button type="submit" size="sm" disabled={!valid || saving}>{m.common_save()}</Button>
						{#if goal}
							<Button
								type="button"
								variant="ghost"
								size="sm"
								disabled={saving}
								onclick={() => void save(0)}>{m.postmovo_goal_remove()}</Button
							>
						{/if}
					</div>
				</form>
			</Popover.Content>
		</Popover.Root>
	{:else}
		<span
			class="inline-flex items-center gap-1.5 text-sm text-muted-foreground"
			data-testid="channel-goal">{@render label()}</span
		>
	{/if}
{/if}
