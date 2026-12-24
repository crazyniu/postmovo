<script lang="ts">
	// The day the workspace's weeks start on, chosen where it shows. It is a
	// setting of the workspace, so only its administrators have it.
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { showToast } from '#lib/toast.ts';
	import Segmented from '../segmented.svelte';
	import { createCalendarDays } from './calendar-days.ts';

	const shown = $derived(
		workspaceCtx.currentWorkspace?.role === 'admin' && workspaceCtx.settingsReady
	);
	const labels = createCalendarDays();
	// 3 January 2027 is a Sunday.
	const name = (day: number) => labels.weekday(`2027-01-0${3 + day}`);

	async function choose(week_start: number) {
		if (week_start === workspaceCtx.settings.week_start) return;
		workspaceCtx.settings.week_start = week_start;
		try {
			await workspaceCtx.saveSettings({ week_start });
		} catch (cause) {
			workspaceCtx.discardSettings();
			showToast(toUserMessage(cause, m.postmovo_prefs_save_failed()), 'error');
		}
	}
</script>

{#if shown}
	<Segmented
		label={m.postmovo_calendar_week_starts()}
		named
		value={workspaceCtx.settings.week_start}
		options={[
			{ value: 0, label: name(0) },
			{ value: 1, label: name(1) }
		]}
		onchange={choose}
		testid="calendar-week-start"
	/>
{/if}
