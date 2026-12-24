<script lang="ts">
	// Settings › Preferences. Every control applies at once. What this device
	// remembers comes first, what the whole workspace shares after it.
	import { onMount } from 'svelte';
	import { setMode, userPrefersMode } from 'mode-watcher';
	import {
		setTelemetryPreference,
		subscribeTelemetryPreference,
		type TelemetryPreferenceStatus
	} from '@openpost/telemetry';
	import { Switch } from '@openpost/ui/components/switch';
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
	import SettingRow from '../kit/setting-row.svelte';
	import SettingSection from '../kit/setting-section.svelte';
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

	const wide = 'w-56 max-w-full';
</script>

<div class="contents" data-testid="preferences-panel">
	<SettingSection
		title={m.postmovo_settings_this_device()}
		description={m.postmovo_settings_device_only()}
	>
		<SettingRow
			label={m.common_appearance()}
			for="pref-appearance"
			description={m.postmovo_prefs_appearance_body()}
		>
			<AppSelect
				id="pref-appearance"
				ariaLabel={m.common_appearance()}
				class={wide}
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
		</SettingRow>
		<SettingRow
			label={m.common_language()}
			for="pref-language"
			description={m.postmovo_prefs_language_body()}
		>
			<AppSelect
				id="pref-language"
				ariaLabel={m.common_language()}
				class={wide}
				value={getCurrentLocale()}
				options={locales.map((value) => ({ value, label: localeLabels[value] }))}
				onValueChange={(value) => {
					// The options are the locale list, so the value is one of them.
					switchLocale(value as Locale);
					saved();
				}}
			/>
		</SettingRow>
		<SettingRow
			label={m.video_editor_timer_format()}
			for="pref-time-format-select"
			description={m.postmovo_prefs_time_format_body()}
			testId="pref-time-format"
		>
			<AppSelect
				id="pref-time-format-select"
				ariaLabel={m.video_editor_timer_format()}
				class={wide}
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
		</SettingRow>
		<SettingRow
			label={m.postmovo_prefs_landing()}
			for="pref-landing-select"
			description={m.postmovo_prefs_landing_body()}
			testId="pref-landing"
		>
			<AppSelect
				id="pref-landing-select"
				ariaLabel={m.postmovo_prefs_landing()}
				class={wide}
				value={personalPreferences.landing}
				options={[
					{ value: 'home', label: m.preview_home() },
					{ value: 'publish', label: m.common_posts() },
					{ value: 'compose', label: m.common_new_post() }
				]}
				onValueChange={(value) => {
					personalPreferences.setLanding(parseLandingPage(value));
					saved();
				}}
			/>
		</SettingRow>
		<SettingRow
			label={m.postmovo_prefs_compact_tabs()}
			labelId="pref-compact-tabs"
			description={m.postmovo_prefs_compact_tabs_body()}
		>
			<Switch
				aria-labelledby="pref-compact-tabs"
				checked={composerPreferences.compactDestinationTabs}
				onCheckedChange={(checked) => {
					composerPreferences.setCompactDestinationTabs(checked === true);
					saved();
				}}
			/>
		</SettingRow>
		<SettingRow
			label={m.common_interface_sounds()}
			labelId="pref-sounds"
			description={m.postmovo_prefs_sounds_body()}
		>
			<Switch
				aria-labelledby="pref-sounds"
				data-cuelume-toggle={undefined}
				checked={soundPreferences.enabled}
				onCheckedChange={(checked) => {
					soundPreferences.setEnabled(checked === true);
					saved();
				}}
			/>
		</SettingRow>
		{#if telemetry !== 'unavailable'}
			<SettingRow
				label={m.personal_usage_data()}
				for="pref-usage"
				description={m.telemetry_consent_description()}
			>
				<AppSelect
					id="pref-usage"
					ariaLabel={m.personal_usage_data()}
					class={wide}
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
			</SettingRow>
		{/if}
	</SettingSection>

	<SettingSection
		title={m.settings_workspace()}
		description={canSetWorkspace
			? m.postmovo_settings_for_everyone({ workspace: workspaceCtx.currentWorkspace?.name ?? '' })
			: m.settings_workspace_admin_only()}
	>
		<SettingRow
			label={m.common_timezone()}
			for="pref-timezone-select"
			description={m.postmovo_prefs_timezone_body()}
			testId="pref-timezone"
		>
			<TimezoneSelect
				id="pref-timezone-select"
				triggerClass={wide}
				disabled={!canSetWorkspace || savingWorkspace}
				bind:value={workspaceCtx.settings.timezone}
				onchange={(timezone) => void saveWorkspace({ timezone })}
			/>
		</SettingRow>
		<SettingRow
			label={m.postmovo_prefs_week_start()}
			for="pref-week-start-select"
			description={m.postmovo_prefs_week_start_body()}
			testId="pref-week-start"
		>
			<AppSelect
				id="pref-week-start-select"
				ariaLabel={m.postmovo_prefs_week_start()}
				class={wide}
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
		</SettingRow>
	</SettingSection>
</div>
