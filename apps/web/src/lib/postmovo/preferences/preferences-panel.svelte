<script lang="ts">
	// PostMovo fork: Settings › Preferences, after Buffer's page: one setting per
	// row, its name and what it does at the start and its control at the end.
	// Every control applies at once. The time zone and the start of the week
	// belong to the workspace; the rest stay on this device.
	import { onMount } from 'svelte';
	import { setMode, userPrefersMode } from 'mode-watcher';
	import {
		setTelemetryPreference,
		subscribeTelemetryPreference,
		type TelemetryPreferenceStatus
	} from '@openpost/telemetry';
	import { Checkbox } from '@openpost/ui/components/checkbox';
	import AppSelect from '#lib/components/app-select.svelte';
	import TimezoneSelect from '#lib/components/timezone-select.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { getCurrentLocale, localeLabels, switchLocale } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { locales, type Locale } from '#lib/paraglide/runtime.js';
	import { getSettingsAutosave } from '#lib/settings-autosave.svelte.ts';
	import { composerPreferences } from '#lib/stores/composer-preferences.svelte.ts';
	import { soundPreferences } from '#lib/stores/sound-preferences.svelte.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { showToast } from '#lib/toast.ts';
	import { personalPreferences } from './personal.svelte.ts';
	import { parseLandingPage, parseTimeFormat } from './personal.ts';

	const autosave = getSettingsAutosave();
	const saved = () => autosave?.markSaved();

	let telemetry = $state<TelemetryPreferenceStatus>('unavailable');
	onMount(() => subscribeTelemetryPreference((next) => (telemetry = next)));

	const canSetWorkspace = $derived(
		workspaceCtx.currentWorkspace?.role === 'admin' && workspaceCtx.settingsReady
	);

	let savingWorkspace = $state(false);
	async function saveWorkspace(updates: { timezone?: string; week_start?: number }) {
		if (savingWorkspace) return;
		savingWorkspace = true;
		try {
			await workspaceCtx.saveSettings(updates);
			saved();
		} catch (cause) {
			workspaceCtx.discardSettings();
			showToast(toUserMessage(cause, m.postmovo_prefs_save_failed()), 'error');
		} finally {
			savingWorkspace = false;
		}
	}

	const selectClass = 'min-h-9 w-44 max-w-full [@media(pointer:coarse)]:min-h-11';
</script>

{#snippet text(id: string, title: string, body: string)}
	<div class="min-w-0 flex-1 basis-64">
		<h2 {id} class="font-medium">{title}</h2>
		<p class="mt-1 text-sm text-muted-foreground">{body}</p>
	</div>
{/snippet}

<div class="mx-auto w-full max-w-2xl divide-y" data-testid="preferences-panel">
	<section class="flex flex-wrap items-start gap-x-6 gap-y-3 py-6 first:pt-0">
		{@render text('pref-appearance', m.common_appearance(), m.postmovo_prefs_appearance_body())}
		<AppSelect
			id="pref-appearance-select"
			ariaLabel={m.common_appearance()}
			class={selectClass}
			value={userPrefersMode.current}
			options={[
				{ value: 'light', label: m.sidebar_appearance_light() },
				{ value: 'dark', label: m.common_dark() },
				{ value: 'system', label: m.sidebar_appearance_system() }
			]}
			onValueChange={(value) => {
				if (value === 'light' || value === 'dark' || value === 'system') {
					setMode(value);
					saved();
				}
			}}
		/>
	</section>

	<section class="flex flex-wrap items-start gap-x-6 gap-y-3 py-6">
		{@render text('pref-language', m.common_language(), m.postmovo_prefs_language_body())}
		<AppSelect
			id="pref-language-select"
			ariaLabel={m.common_language()}
			class={selectClass}
			value={getCurrentLocale()}
			options={locales.map((value) => ({ value, label: localeLabels[value] }))}
			onValueChange={(value) => {
				// The options are the locale list, so the value is one of them.
				switchLocale(value as Locale);
				saved();
			}}
		/>
	</section>

	<section class="flex flex-wrap items-start gap-x-6 gap-y-3 py-6" data-testid="pref-timezone">
		{@render text(
			'pref-timezone',
			m.common_timezone(),
			canSetWorkspace ? m.postmovo_prefs_timezone_body() : m.postmovo_prefs_timezone_locked()
		)}
		<TimezoneSelect
			id="pref-timezone-select"
			triggerClass={selectClass}
			disabled={!canSetWorkspace || savingWorkspace}
			bind:value={workspaceCtx.settings.timezone}
			onchange={(timezone) => void saveWorkspace({ timezone })}
		/>
	</section>

	<section class="flex flex-wrap items-start gap-x-6 gap-y-3 py-6" data-testid="pref-time-format">
		{@render text(
			'pref-time-format',
			m.video_editor_timer_format(),
			m.postmovo_prefs_time_format_body()
		)}
		<AppSelect
			id="pref-time-format-select"
			ariaLabel={m.video_editor_timer_format()}
			class={selectClass}
			value={personalPreferences.timeFormat}
			options={[
				{ value: 'auto', label: m.postmovo_prefs_time_auto() },
				{ value: '12', label: m.postmovo_prefs_time_12() },
				{ value: '24', label: m.postmovo_prefs_time_24() }
			]}
			onValueChange={(value) => {
				personalPreferences.setTimeFormat(parseTimeFormat(value));
				saved();
			}}
		/>
	</section>

	<section class="flex flex-wrap items-start gap-x-6 gap-y-3 py-6" data-testid="pref-week-start">
		{@render text(
			'pref-week-start',
			m.postmovo_prefs_week_start(),
			m.postmovo_prefs_week_start_body()
		)}
		<AppSelect
			id="pref-week-start-select"
			ariaLabel={m.postmovo_prefs_week_start()}
			class={selectClass}
			disabled={!canSetWorkspace || savingWorkspace}
			value={String(workspaceCtx.settings.week_start)}
			options={[
				{ value: '0', label: m.settings_sunday() },
				{ value: '1', label: m.settings_monday() }
			]}
			onValueChange={(value) => {
				const week_start = value === '0' ? 0 : 1;
				workspaceCtx.settings.week_start = week_start;
				void saveWorkspace({ week_start });
			}}
		/>
	</section>

	<section class="flex flex-wrap items-start gap-x-6 gap-y-3 py-6" data-testid="pref-landing">
		{@render text('pref-landing', m.postmovo_prefs_landing(), m.postmovo_prefs_landing_body())}
		<AppSelect
			id="pref-landing-select"
			ariaLabel={m.postmovo_prefs_landing()}
			class={selectClass}
			value={personalPreferences.landing}
			options={[
				{ value: 'home', label: m.preview_home() },
				{ value: 'publish', label: m.postmovo_nav_publish() },
				{ value: 'compose', label: m.common_new_post() }
			]}
			onValueChange={(value) => {
				personalPreferences.setLanding(parseLandingPage(value));
				saved();
			}}
		/>
	</section>

	<section class="flex flex-wrap items-start gap-x-6 gap-y-3 py-6">
		{@render text(
			'pref-compact-tabs',
			m.postmovo_prefs_compact_tabs(),
			m.postmovo_prefs_compact_tabs_body()
		)}
		<span class="flex min-h-9 items-center [@media(pointer:coarse)]:min-h-11">
			<Checkbox
				aria-labelledby="pref-compact-tabs"
				checked={composerPreferences.compactDestinationTabs}
				onCheckedChange={(checked) => {
					composerPreferences.setCompactDestinationTabs(checked === true);
					saved();
				}}
			/>
		</span>
	</section>

	<section class="flex flex-wrap items-start gap-x-6 gap-y-3 py-6">
		{@render text('pref-sounds', m.common_interface_sounds(), m.postmovo_prefs_sounds_body())}
		<span class="flex min-h-9 items-center [@media(pointer:coarse)]:min-h-11">
			<Checkbox
				aria-labelledby="pref-sounds"
				data-cuelume-toggle={undefined}
				checked={soundPreferences.enabled}
				onCheckedChange={(checked) => {
					soundPreferences.setEnabled(checked === true);
					saved();
				}}
			/>
		</span>
	</section>

	{#if telemetry !== 'unavailable'}
		<section class="flex flex-wrap items-start gap-x-6 gap-y-3 py-6">
			{@render text('pref-usage', m.personal_usage_data(), m.telemetry_consent_description())}
			<AppSelect
				id="pref-usage-select"
				ariaLabel={m.personal_usage_data()}
				class={selectClass}
				value={telemetry}
				options={[
					{ value: 'persistent', label: m.telemetry_consent_allow() },
					{ value: 'cookieless', label: m.telemetry_consent_cookieless() },
					{ value: 'off', label: m.telemetry_consent_off() }
				]}
				onValueChange={(value) => {
					if (value === 'persistent' || value === 'cookieless' || value === 'off') {
						setTelemetryPreference(value);
						saved();
					}
				}}
			/>
		</section>
	{/if}
</div>
