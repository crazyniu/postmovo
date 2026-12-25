<script lang="ts">
	import * as Field from '@openpost/ui/components/field';
	// What a network offers for a post on one account: its own fields, with the
	// values already chosen, in place under the account.
	import type { SocialAccount } from '#lib/api/client.ts';
	import { Label } from '@openpost/ui/components/label';
	import type { components } from '#lib/api/types.js';
	import { Button } from '@openpost/ui/components/button';
	import { Checkbox } from '@openpost/ui/components/checkbox';
	import { Input } from '@openpost/ui/components/input';
	import { Skeleton } from '@openpost/ui/components/skeleton';
	import { Textarea } from '@openpost/ui/components/textarea';
	import Disclosure from '#lib/components/disclosure.svelte';
	import { countPlatformText, YOUTUBE_DESCRIPTION_MAX_BYTES } from '@openpost/platform-text';
	import AppSelect from './app-select.svelte';
	import DestinationOptionCombobox from './destination-option-combobox.svelte';
	import { getPlatformKey } from '#lib/utils.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { onDestroy } from 'svelte';
	import InlineNotice from './inline-notice.svelte';
	import PollBuilder from './compose/poll-builder.svelte';
	import MediaTagEditor from './compose/media-tag-editor.svelte';
	import TagInput from './tag-input.svelte';
	import type { ComposerSettingValue } from '#lib/components/compose/modes.ts';
	import { coverSettingKeys } from '#lib/postmovo/composer/cover.ts';
	import LanguagePicker from '#lib/postmovo/composer/language-picker.svelte';
	import { choiceDetail, choiceLabel } from '#lib/postmovo/composer/option-labels.ts';
	import PeopleInput from '#lib/postmovo/composer/people-input.svelte';
	import SettingFile from '#lib/postmovo/composer/setting-file.svelte';
	import TagPeople from '#lib/postmovo/composer/tag-people.svelte';
	import TrialReel from '#lib/postmovo/composer/trial-reel.svelte';
	import { webAddress } from '#lib/postmovo/composer/web-address.ts';
	import { settingLabel, staticAudienceLabel } from '#lib/setting-label.ts';
	import ChoiceBar from '#lib/postmovo/kit/choice-bar.svelte';
	import SwitchRow from '#lib/postmovo/kit/switch-row.svelte';
	import DiscordEmbedEditor from './discord-embed-editor.svelte';
	import type { TextCardResult } from '#lib/text-cards.ts';
	import { textCardDefaultsFrom } from '#lib/text-cards.ts';
	import TextCardSettings from './text-card-settings.svelte';
	import SettingNoticeText from './setting-notice-text.svelte';
	import {
		conditionsMet,
		optionDisabledReason,
		requiresAnyOfUnmet,
		settingDisabledReason,
		settingIsDisabled,
		visibleNotices,
		type SettingNotice
	} from './compose/setting-rules';

	type SettingDefinition = components['schemas']['SettingDefinition'];
	type DestinationOption = components['schemas']['DestinationOption'];
	type SettingGroup = SettingDefinition['group'];
	type DestinationSettings = import('#lib/components/compose/modes.ts').ComposerSettings;

	interface DestinationMediaItem {
		id: string;
		label: string;
		mimeType: string;
	}

	interface Props {
		account: SocialAccount;
		settings: SettingDefinition[];
		values: DestinationSettings;
		mediaItems?: DestinationMediaItem[];
		mediaValues?: Record<string, DestinationSettings>;
		optionGroups?: Record<string, DestinationOption[]>;
		optionNextCursors?: Record<string, string>;
		/** The account's settings are still being read. */
		loading?: boolean;
		optionsLoading?: boolean;
		optionsError?: string;
		/** The form the post takes on this account. */
		formatValue?: string;
		textCardSavedPreview?: TextCardResult;
		textCardText?: string;
		textCardAttachmentCount?: number;
		/** Provider notices; only `setting` placements render here. */
		notices?: SettingNotice[];
		onChange: (key: string, value: ComposerSettingValue) => void;
		onMediaChange?: (mediaId: string, key: string, value: ComposerSettingValue) => void;
		onOptionSearch?: (setting: SettingDefinition, search: string) => void;
		onOptionLoadMore?: (setting: SettingDefinition) => void;
		onRetry?: () => void;
		onFileChange?: (setting: SettingDefinition, file: File) => void | Promise<void>;
		/** PostMovo fork: opens the cover dialog, on channels whose video takes a cover. */
		onEditCover?: () => void;
		/** The title that goes out while the title field is empty. */
		emptyTitle?: string;
		/** The fields most posts need, in this order. The others wait under "More options". */
		first?: readonly string[];
	}

	let {
		account,
		settings,
		values,
		mediaItems = [],
		mediaValues = {},
		optionGroups = {},
		optionNextCursors = {},
		loading = false,
		optionsLoading = false,
		optionsError = '',
		formatValue = '',
		textCardSavedPreview,
		textCardText = '',
		textCardAttachmentCount = 0,
		notices = [],
		onChange,
		onMediaChange,
		onOptionSearch,
		onOptionLoadMore,
		onRetry,
		onFileChange,
		onEditCover,
		emptyTitle = '',
		first
	}: Props = $props();

	let searchBySetting = $state<Record<string, string>>({});
	let searchTimers: Record<string, ReturnType<typeof setTimeout>> = {};
	const uid = $props.id();
	const fieldId = (key: string) => `${uid}-${key}`;
	const mediaFieldId = (mediaId: string, key: string) => `${uid}-${mediaId}-${key}`;

	const groupOrder: SettingGroup[] = [
		'content',
		'conversation',
		'distribution',
		'disclosure',
		'media_accessibility'
	];
	// TikTok's guidelines ask for a greyed-out Duet, Stitch or comment control
	// when the creator turned that interaction off, not a missing one.
	function lockedInteraction(setting: SettingDefinition): boolean {
		return (
			account.platform === 'tiktok' &&
			setting.type === 'boolean' &&
			setting.scope !== 'media_item' &&
			Boolean(setting.unavailable_reason)
		);
	}
	// One row stands for every way a network stores a cover.
	const coverKey = $derived(
		onEditCover && settings.find((setting) => coverSettingKeys.has(setting.key))?.key
	);
	// Tagged people have their own switch instead of a field on every file.
	const tagsPeople = (setting: SettingDefinition) => setting.key === 'user_tags';
	function shownSetting(setting: SettingDefinition): boolean {
		if (tagsPeople(setting)) return mediaItems.length > 0 && Boolean(onMediaChange);
		return (
			// The trial Reel's own choice holds it.
			setting.key !== 'graduation_strategy' &&
			!(setting.key === 'share_to_feed' && booleanOn('is_trial_reel')) &&
			(!coverSettingKeys.has(setting.key) || setting.key === coverKey) &&
			setting.key !== 'text_card' &&
			!setting.key.startsWith('text_card_') &&
			setting.scope !== 'media_item' &&
			dependenciesMet(setting, values) &&
			parentAllows(setting) &&
			(!setting.legacy || hasVisibleValue(setting, values)) &&
			(!setting.unavailable_reason ||
				lockedInteraction(setting) ||
				isAlwaysRequired(setting) ||
				hasVisibleValue(setting, values))
		);
	}
	const shown = $derived(
		groupOrder.flatMap((group) =>
			settings.filter((setting) => setting.group === group && shownSetting(setting))
		)
	);
	// What the network cannot do without is never hidden under "More options".
	const leading = $derived(
		first
			? [
					...first.flatMap((key) => shown.filter((setting) => setting.key === key)),
					...shown.filter((setting) => isAlwaysRequired(setting) && !first.includes(setting.key))
				]
			: shown
	);
	const others = $derived(shown.filter((setting) => !leading.includes(setting)));
	// Text becomes a picture only where the post has none of its own, unless the
	// author asked for the card beside the files too.
	const cardApplies = $derived(
		settings.some((setting) => setting.key === 'text_card') &&
			formatValue !== 'instagram.reel' &&
			(textCardAttachmentCount === 0 || values.text_card === 'always')
	);
	const mediaSettings = $derived(
		settings.filter((setting) => setting.scope === 'media_item' && !tagsPeople(setting))
	);
	const fileSettings = $derived(
		mediaItems.length > 0 && mediaSettings.some((setting) => !setting.unavailable_reason)
	);
	// The resolved catalogue owns the text-card defaults; the settings panel must
	// show them rather than restating a colour literal.
	const textCardDefaults = $derived(textCardDefaultsFrom(settings));
	const unavailableSettings = $derived(
		settings.filter(
			(setting) =>
				setting.unavailable_reason &&
				!setting.legacy &&
				!lockedInteraction(setting) &&
				!isAlwaysRequired(setting) &&
				(setting.scope === 'media_item'
					? mediaItems.length > 0 &&
						!mediaItems.some((item) => hasVisibleValue(setting, mediaValues[item.id] ?? {}))
					: dependenciesMet(setting, values) && !hasVisibleValue(setting, values))
		)
	);
	function youtubeDescriptionInvalid(setting: SettingDefinition): boolean {
		if (account.platform !== 'youtube' || setting.key !== 'description') return false;
		const text = valueAsString(setting.key).trim();
		return countPlatformText('youtube', text) > YOUTUBE_DESCRIPTION_MAX_BYTES || /[<>]/.test(text);
	}

	function valueAsString(key: string, scopedValues = values): string {
		const value = scopedValues[key];
		return value === undefined || value === null ? '' : String(value);
	}

	function valueAsBoolean(key: string, scopedValues = values): boolean {
		return Boolean(scopedValues[key]);
	}

	function hasVisibleValue(setting: SettingDefinition, scopedValues: DestinationSettings): boolean {
		const value = scopedValues[setting.key];
		if (value === undefined || value === null || value === '') return false;
		if (value === false) return setting.default === true;
		if (Array.isArray(value) && value.length === 0) return false;
		return value !== setting.default;
	}

	function isAlwaysRequired(setting: SettingDefinition): boolean {
		return setting.required && setting.required_policy !== 'when_available';
	}

	function dynamicOptions(setting: SettingDefinition): DestinationOption[] {
		if (!setting.options_source) return [];
		const query = searchBySetting[setting.key]?.trim().toLocaleLowerCase() ?? '';
		const options = optionGroups[setting.options_source] ?? [];
		if (!query) return options;
		return options.filter((option) =>
			`${option.label} ${option.value}`.toLocaleLowerCase().includes(query)
		);
	}

	function dependenciesMet(setting: SettingDefinition, scopedValues: DestinationSettings): boolean {
		return conditionsMet(setting.dependencies, scopedValues);
	}

	// A parent toggle counts as on while any of its children is on. Posts saved
	// before the parent existed have only the child values, and the server
	// applies the same rule.
	function booleanOn(key: string): boolean {
		return (
			values[key] === true ||
			settings.some((child) => child.parent === key && Boolean(values[child.key]))
		);
	}

	function parentAllows(setting: SettingDefinition): boolean {
		return !setting.parent || booleanOn(setting.parent);
	}

	function acceptsFor(setting: SettingDefinition): string {
		const configured = setting.constraints?.accept ?? [];
		if (configured.length > 0) return configured.join(',');
		return setting.control === 'captions_file' ? '.srt,.vtt' : '';
	}

	function removeFile(setting: SettingDefinition): void {
		onChange(setting.key, '');
		if (setting.control === 'captions_file') onChange('caption_language', '');
	}

	/** Who sees a video: few enough choices to stand side by side. */
	function isPrivacyBar(setting: SettingDefinition): boolean {
		return setting.key === 'privacy' && setting.type === 'select' && !setting.options_source;
	}

	/** TikTok takes a post straight to the profile or as a draft to finish in its app. */
	function postingMethod(setting: SettingDefinition): string {
		return valueAsString(setting.key) || defaultSelectOption(setting);
	}

	function sendsToInbox(setting: SettingDefinition): boolean {
		return postingMethod(setting) === 'UPLOAD';
	}

	function canSwitchPostingMethod(setting: SettingDefinition): boolean {
		const next = sendsToInbox(setting) ? 'DIRECT_POST' : 'UPLOAD';
		return (setting.options ?? []).includes(next);
	}

	function selectPostingMethod(setting: SettingDefinition, on: boolean): void {
		const next = on ? 'UPLOAD' : 'DIRECT_POST';
		if ((setting.options ?? []).includes(next)) onChange(setting.key, next);
	}

	function changeText(setting: SettingDefinition, value: string): void {
		// Threads refuses these two in a topic.
		onChange(setting.key, setting.key === 'topic_tag' ? value.replaceAll(/[.&]/g, '') : value);
	}

	function completeAddress(setting: SettingDefinition): void {
		if (inputType(setting) !== 'url') return;
		const typed = valueAsString(setting.key);
		const address = webAddress(typed);
		if (address !== typed) onChange(setting.key, address);
	}

	/** A title is read as one line, so it gets the whole row. */
	function isLongLine(setting: SettingDefinition): boolean {
		return (
			setting.key === 'video_title' ||
			(setting.type === 'text' && (setting.constraints?.max_length ?? 0) >= 80)
		);
	}

	/** A field with a limit shows how much of it is used, beside its name. */
	function countsCharacters(setting: SettingDefinition): boolean {
		return (
			Boolean(setting.constraints?.max_length) &&
			(setting.type === 'textarea' || (setting.type === 'text' && inputType(setting) === 'text'))
		);
	}

	function hasChildren(key: string): boolean {
		return settings.some((setting) => setting.parent === key);
	}

	function changeBoolean(setting: SettingDefinition, checked: boolean): void {
		onChange(setting.key, checked);
		if (checked) return;
		for (const child of settings.filter((candidate) => candidate.parent === setting.key)) {
			onChange(child.key, false);
		}
	}

	const visibleSettingNotices = $derived(visibleNotices(notices, 'setting', values));

	function noticesAfter(key: string): SettingNotice[] {
		return visibleSettingNotices.filter((notice) => notice.after === key);
	}

	function requiresMessage(setting: SettingDefinition): string {
		return (
			setting.requires_any_of_message ||
			m.compose_setting_requires_one({ setting: settingLabel(setting) })
		);
	}

	// An unmet "turn on at least one" rule shows under the last visible option
	// of its group, so the message sits below the choices it asks for.
	function unmetRequirementsAfter(key: string): SettingDefinition[] {
		return shown.filter((setting) => {
			if (!requiresAnyOfUnmet(setting, values)) return false;
			const family = shown.filter(
				(candidate) =>
					candidate.key === setting.key ||
					candidate.parent === setting.key ||
					(setting.requires_any_of ?? []).includes(candidate.key)
			);
			return family.at(-1)?.key === key;
		});
	}

	function withOptionRules<T extends { value: string; label: string }>(
		setting: SettingDefinition,
		options: T[]
	): Array<T & { disabled?: boolean; reason?: string }> {
		return options.map((option) => {
			const reason = optionDisabledReason(setting, option.value, values);
			return reason === undefined ? option : { ...option, disabled: true, reason };
		});
	}

	function controlFor(setting: SettingDefinition): string {
		return setting.control || setting.type;
	}

	function defaultSelectOption(setting: SettingDefinition): string {
		if (setting.default === undefined || setting.default === null) return '';
		const candidate = String(setting.default);
		return (setting.options ?? []).includes(candidate) ? candidate : '';
	}

	function selectOptionsFor(setting: SettingDefinition, authoredValue: string) {
		const options = setting.options ?? [];
		const defaultOption = defaultSelectOption(setting);
		const unavailableSaved =
			authoredValue && !options.includes(authoredValue)
				? [
						{
							value: authoredValue,
							label: optionLabel(setting, authoredValue),
							disabled: true,
							reason: m.compose_setting_option_unavailable()
						}
					]
				: [];
		return [
			// Without a choice of the author the network applies its own.
			...(setting.required || defaultOption
				? []
				: [{ value: '__none__', label: m.social_set_default() }]),
			...unavailableSaved,
			...withOptionRules(
				setting,
				options.map((option) => ({
					value: option,
					label: optionLabel(setting, option)
				}))
			)
		];
	}

	function optionLabel(setting: SettingDefinition, option: string): string {
		const audience = staticAudienceLabel(setting, option);
		if (audience) return audience;
		if (setting.key === 'mention_policy') {
			if (option === 'none') return m.compose_setting_mention_none();
			if (option === 'everyone') return m.compose_setting_mention_everyone();
			return m.compose_setting_mention_selected();
		}
		return choiceLabel(setting.key, option);
	}

	function selectedChoices(key: string, scopedValues = values): string[] {
		const value = scopedValues[key];
		return (Array.isArray(value) ? value.map(String) : valueAsString(key, scopedValues).split(','))
			.map((item) => item.trim())
			.filter(Boolean);
	}

	function toggleChoice(setting: SettingDefinition, choice: string, checked: boolean): void {
		const current = selectedChoices(setting.key);
		const next = checked ? [...current, choice] : current.filter((item) => item !== choice);
		onChange(setting.key, [...new Set(next)].join(', '));
	}

	function isMultipleRemotePicker(setting: SettingDefinition): boolean {
		return setting.key === 'mention_user_ids' || setting.key === 'mention_role_ids';
	}

	function changeRemotePicker(setting: SettingDefinition, value: string): void {
		// What one Discord channel allows says nothing about the next.
		if (setting.key === 'channel_id')
			for (const key of ['tts', 'crosspost']) if (values[key]) onChange(key, false);
		if (!isMultipleRemotePicker(setting)) {
			onChange(setting.key, value === '__none__' ? '' : value);
			return;
		}
		const selected = selectedChoices(setting.key);
		if (!selected.includes(value)) onChange(setting.key, [...selected, value]);
	}

	function removeRemoteChoice(setting: SettingDefinition, value: string): void {
		onChange(
			setting.key,
			selectedChoices(setting.key).filter((item) => item !== value)
		);
	}

	function inputType(setting: SettingDefinition): 'number' | 'url' | 'text' {
		if (setting.type === 'number') return 'number';
		if (setting.type === 'url' || setting.control === 'quote_url') return 'url';
		return 'text';
	}

	function updateOptionSearch(setting: SettingDefinition, search: string) {
		searchBySetting = { ...searchBySetting, [setting.key]: search };
		if (!onOptionSearch) return;
		clearTimeout(searchTimers[setting.key]);
		searchTimers[setting.key] = setTimeout(() => onOptionSearch(setting, search), 250);
	}

	onDestroy(() => {
		for (const timer of Object.values(searchTimers)) clearTimeout(timer);
	});
</script>

{#snippet fields(entries: SettingDefinition[])}
	<div class="grid gap-3 sm:grid-cols-2">
		{#each entries as setting (setting.key)}
			{@const remoteOptions = dynamicOptions(setting)}
			{@const control = controlFor(setting)}
			<div
				data-setting={setting.key}
				class={control === 'poll' ||
				setting.type === 'textarea' ||
				setting.type === 'tags' ||
				setting.type === 'boolean' ||
				tagsPeople(setting) ||
				isPrivacyBar(setting) ||
				setting.key === 'content_posting_method' ||
				isLongLine(setting) ||
				control === 'structured_editor' ||
				control === 'chips' ||
				control === 'follow_up' ||
				isMultipleRemotePicker(setting) ||
				setting.parent ||
				hasChildren(setting.key)
					? ['sm:col-span-2', setting.parent && 'ms-8']
					: ''}
			>
				{#if setting.key === coverKey}
					<Label for={fieldId(setting.key)}>{m.compose_cover()}</Label>
					<Button
						id={fieldId(setting.key)}
						class="mt-1"
						variant="outline"
						aria-label="{m.common_edit()}: {m.compose_cover()}"
						onclick={onEditCover}
					>
						<ThemeIcon role="image" class="size-3.5" />{m.common_edit()}
					</Button>
				{:else if tagsPeople(setting)}
					<TagPeople
						files={mediaItems.map(({ id, mimeType }) => ({
							id,
							mimeType,
							tags: valueAsString(setting.key, mediaValues[id] ?? {})
						}))}
						maximum={setting.constraints?.max_items ?? 20}
						onChange={(mediaId, tags) => onMediaChange?.(mediaId, setting.key, tags)}
					/>
				{:else if setting.key === 'is_trial_reel'}
					<TrialReel
						id={fieldId(setting.key)}
						on={booleanOn(setting.key)}
						graduation={valueAsString('graduation_strategy')}
						onChange={(on, graduation) => {
							onChange(setting.key, on);
							onChange('graduation_strategy', graduation);
						}}
					/>
				{:else if setting.unavailable_reason && !lockedInteraction(setting)}
					<p id={fieldId(setting.key)} tabindex="-1" class="text-foreground">
						{settingLabel(setting)}
					</p>
					<p class="mt-1 text-xs text-muted-foreground">
						{setting.unavailable_reason}
					</p>
					{#if hasVisibleValue(setting, values)}
						<code class="mt-2 block rounded-md bg-muted px-2 py-1 text-xs break-all">
							{valueAsString(setting.key)}
						</code>
					{/if}
				{:else if setting.key === 'content_posting_method' && ['UPLOAD', 'DIRECT_POST'].includes(postingMethod(setting))}
					{@const options = setting.options ?? []}
					<SwitchRow
						label={m.postmovo_tiktok_inbox()}
						description={options.length === 0
							? m.compose_no_provider_options({ setting: settingLabel(setting) })
							: options.length === 1
								? options.includes('UPLOAD')
									? m.postmovo_tiktok_only_way()
									: m.postmovo_option_post_directly()
								: m.postmovo_tiktok_inbox_about()}
						checked={sendsToInbox(setting)}
						disabled={!canSwitchPostingMethod(setting)}
						onchange={(on) => selectPostingMethod(setting, on)}
					/>
				{:else if control === 'optional_boolean'}
					<Label for={fieldId(setting.key)}>{settingLabel(setting)}</Label>
					<AppSelect
						id={fieldId(setting.key)}
						ariaLabel={settingLabel(setting)}
						class="mt-1 w-full"
						value={valueAsString(setting.key) || 'inherit'}
						options={[
							{ value: 'inherit', label: m.common_not_specified() },
							{ value: 'true', label: m.common_yes() },
							{ value: 'false', label: m.common_no() }
						]}
						onValueChange={(value) =>
							onChange(setting.key, value === 'inherit' ? null : value === 'true')}
					/>
				{:else if setting.type === 'boolean'}
					{@const blocked = lockedInteraction(setting) || settingIsDisabled(setting, values)}
					<SwitchRow
						label={settingLabel(setting)}
						description={blocked
							? setting.unavailable_reason ||
								settingDisabledReason(setting, values) ||
								m.compose_setting_blocked()
							: setting.help}
						checked={booleanOn(setting.key)}
						disabled={blocked && !booleanOn(setting.key)}
						onchange={(checked) => changeBoolean(setting, checked)}
					/>
				{:else}
					{#if control === 'structured_editor'}
						<p class="font-medium">{settingLabel(setting)}</p>
					{:else}
						<div class="flex items-center justify-between gap-2">
							<Label for={fieldId(setting.key)} class="gap-1">
								{settingLabel(setting)}
								{#if setting.required}
									<span class="text-destructive" aria-hidden="true">*</span>
								{/if}
							</Label>
							{#if countsCharacters(setting)}
								<span class="text-xs text-muted-foreground tabular-nums">
									{m.postmovo_setting_character_count({
										count: Array.from(valueAsString(setting.key)).length,
										limit: setting.constraints?.max_length ?? 0
									})}
								</span>
							{/if}
						</div>
					{/if}

					{#if control === 'poll'}
						<div class="mt-2">
							<PollBuilder
								id={fieldId(setting.key)}
								value={valueAsString(setting.key)}
								constraints={setting.constraints}
								onChange={(value) => onChange(setting.key, value)}
							/>
						</div>
					{:else if control === 'structured_editor' && setting.key === 'embed'}
						<DiscordEmbedEditor
							id={fieldId(setting.key)}
							value={valueAsString(setting.key)}
							onChange={(value) => onChange(setting.key, value)}
						/>
					{:else if control === 'cover_index'}
						{#if mediaItems.length > 0}
							<AppSelect
								id={fieldId(setting.key)}
								value={valueAsString(setting.key) || '__none__'}
								ariaLabel={settingLabel(setting)}
								options={[
									{ value: '__none__', label: m.common_none() },
									...mediaItems.map((item, index) => ({
										value: String(index),
										label: item.label
									}))
								]}
								onValueChange={(value) =>
									onChange(setting.key, value === '__none__' ? '' : Number(value))}
								class="mt-1 w-full"
							/>
						{:else}
							<p class="mt-1 text-xs text-muted-foreground">{m.compose_add_media()}</p>
						{/if}
					{:else if control === 'remote_picker'}
						<div class="mt-1">
							{#if isMultipleRemotePicker(setting) && selectedChoices(setting.key).length > 0}
								<div class="mb-2 flex flex-wrap gap-2">
									{#each selectedChoices(setting.key) as selected (selected)}
										{@const selectedLabel =
											(optionGroups[setting.options_source ?? ''] ?? []).find(
												(option) => option.value === selected
											)?.label ?? selected}
										<Button
											type="button"
											variant="outline"
											class="min-h-8"
											aria-label={m.compose_remove_tag({ tag: selectedLabel })}
											onclick={() => removeRemoteChoice(setting, selected)}
										>
											{selectedLabel}
											<ThemeIcon role="remove" class="ms-1 size-3" />
										</Button>
									{/each}
								</div>
							{/if}
							<DestinationOptionCombobox
								id={fieldId(setting.key)}
								value={isMultipleRemotePicker(setting)
									? ''
									: valueAsString(setting.key) || (setting.required ? '' : '__none__')}
								label={settingLabel(setting)}
								placeholder={m.preview_choose_one()}
								searchPlaceholder={m.compose_search_options()}
								emptyLabel={m.compose_no_provider_options({
									setting: settingLabel(setting)
								})}
								loadingLabel={m.compose_loading_provider_options()}
								disabled={Boolean(setting.unavailable_reason)}
								loading={optionsLoading}
								onValueChange={(value) => changeRemotePicker(setting, value)}
								onSearch={(search) => updateOptionSearch(setting, search)}
								options={[
									...(setting.required || isMultipleRemotePicker(setting)
										? []
										: [{ value: '__none__', label: m.common_none() }]),
									...withOptionRules(
										setting,
										remoteOptions.map((option) => ({
											value: option.value,
											label: option.label
										}))
									)
								]}
								class="w-full"
							/>
							{#if setting.options_source && optionNextCursors[setting.options_source]}
								<Button
									class="mt-2 min-h-8 w-full"
									variant="outline"
									disabled={optionsLoading}
									onclick={() => onOptionLoadMore?.(setting)}
								>
									{m.compose_load_more_provider_options()}
								</Button>
							{/if}
						</div>
					{:else if setting.type === 'select' && !setting.options?.length && !setting.options_source}
						<p class="mt-1 text-xs text-muted-foreground">
							{m.compose_no_provider_options({ setting: settingLabel(setting) })}
						</p>
					{:else if isPrivacyBar(setting)}
						<div class="mt-1">
							<ChoiceBar
								value={valueAsString(setting.key) || defaultSelectOption(setting)}
								options={(setting.options ?? []).map((option) => ({
									value: option,
									label: optionLabel(setting, option),
									detail: choiceDetail(setting.key, option)
								}))}
								label={settingLabel(setting)}
								onpick={(value) => onChange(setting.key, value)}
							/>
						</div>
					{:else if setting.type === 'select'}
						{@const authoredSelectValue = valueAsString(setting.key)}
						{@const defaultOption = defaultSelectOption(setting)}
						{@const effectiveSelectValue =
							authoredSelectValue || defaultOption || (setting.required ? '' : '__none__')}
						<AppSelect
							id={fieldId(setting.key)}
							ariaLabel={settingLabel(setting)}
							value={effectiveSelectValue}
							placeholder={m.preview_choose_one()}
							disabled={Boolean(setting.unavailable_reason)}
							onValueChange={(value) => onChange(setting.key, value === '__none__' ? '' : value)}
							options={selectOptionsFor(setting, authoredSelectValue)}
							class="mt-1 w-full"
						/>
					{:else if control === 'chips' && setting.options?.length}
						<div
							class="mt-2 flex flex-wrap gap-x-4 gap-y-1"
							role="group"
							aria-label={settingLabel(setting)}
						>
							{#each setting.options as choice (choice)}
								<label class="flex min-h-8 items-center gap-2 text-sm">
									<Checkbox
										checked={selectedChoices(setting.key).includes(choice)}
										onCheckedChange={(checked) => toggleChoice(setting, choice, checked)}
									/>
									{optionLabel(setting, choice)}
								</label>
							{/each}
						</div>
					{:else if control === 'language'}
						<div class="mt-1">
							<LanguagePicker
								id={fieldId(setting.key)}
								label={settingLabel(setting)}
								platform={getPlatformKey(account.platform)}
								value={valueAsString(setting.key) || String(setting.default ?? '')}
								limit={setting.key === 'languages' ? 3 : 1}
								required={setting.required}
								disabled={Boolean(setting.unavailable_reason)}
								onChange={(value) => onChange(setting.key, value)}
							/>
						</div>
					{:else if getPlatformKey(account.platform) === 'instagram' && setting.key === 'collaborators'}
						<PeopleInput
							id={fieldId(setting.key)}
							names={selectedChoices(setting.key)}
							maximum={setting.constraints?.max_items ?? 3}
							onChange={(names) => onChange(setting.key, names.join(', '))}
						/>
					{:else if ['tags', 'user_picker', 'media_tags'].includes(control)}
						<TagInput
							id={fieldId(setting.key)}
							value={valueAsString(setting.key)}
							placeholder={control === 'user_picker' ? '@' : undefined}
							onChange={(value) => onChange(setting.key, value)}
						/>
					{:else if ['media_picker', 'captions_file'].includes(control) && onFileChange}
						<SettingFile
							id={fieldId(setting.key)}
							label={settingLabel(setting)}
							value={valueAsString(setting.key)}
							added={control === 'captions_file'
								? m.postmovo_caption_file_added()
								: m.compose_uploaded_media()}
							accept={acceptsFor(setting)}
							onChoose={(file) => onFileChange(setting, file)}
							onRemove={() => removeFile(setting)}
						/>
					{:else if setting.type === 'textarea' || control === 'follow_up'}
						<Textarea
							id={fieldId(setting.key)}
							class={account.platform === 'youtube' && setting.key === 'description'
								? 'mt-1 max-h-48 min-h-20 overflow-y-auto'
								: 'mt-1 min-h-20'}
							value={valueAsString(setting.key)}
							placeholder={setting.key === 'first_comment'
								? m.postmovo_first_comment_placeholder()
								: undefined}
							aria-invalid={youtubeDescriptionInvalid(setting)}
							aria-describedby={account.platform === 'youtube' && setting.key === 'description'
								? /[<>]/.test(valueAsString(setting.key))
									? `${uid}-usage ${uid}-characters`
									: `${uid}-usage`
								: undefined}
							disabled={Boolean(setting.unavailable_reason)}
							oninput={(event) => onChange(setting.key, event.currentTarget.value)}
						/>
						{#if account.platform === 'youtube' && setting.key === 'description'}
							<p
								id="{uid}-usage"
								class="mt-1 text-xs"
								class:text-destructive={youtubeDescriptionInvalid(setting)}
								class:text-muted-foreground={!youtubeDescriptionInvalid(setting)}
							>
								{m.compose_description_bytes({
									count: countPlatformText('youtube', valueAsString(setting.key)),
									limit: YOUTUBE_DESCRIPTION_MAX_BYTES
								})}
							</p>
							{#if /[<>]/.test(valueAsString(setting.key))}
								<p id="{uid}-characters" class="mt-1 text-xs text-destructive">
									{m.compose_description_angle_brackets()}
								</p>
							{/if}
						{/if}
					{:else}
						<Input
							id={fieldId(setting.key)}
							class="mt-1"
							type={inputType(setting)}
							value={valueAsString(setting.key)}
							placeholder={['title', 'pin_title'].includes(setting.key) ? emptyTitle : undefined}
							min={setting.constraints?.minimum}
							max={setting.constraints?.maximum}
							maxlength={setting.constraints?.max_length}
							disabled={Boolean(setting.unavailable_reason)}
							oninput={(event) => changeText(setting, event.currentTarget.value)}
							onblur={() => completeAddress(setting)}
						/>
					{/if}
				{/if}

				{#if !setting.unavailable_reason && setting.help && setting.type !== 'boolean'}
					<p class="mt-1 text-xs text-muted-foreground">{setting.help}</p>
				{/if}
			</div>
			{#each unmetRequirementsAfter(setting.key) as parent (parent.key)}
				<InlineNotice
					tone="error"
					size="compact"
					class="sm:col-span-2"
					message={requiresMessage(parent)}
				/>
			{/each}
			{#each noticesAfter(setting.key) as notice (notice.key)}
				<InlineNotice tone="info" size="compact" class="sm:col-span-2">
					<p><SettingNoticeText {notice} /></p>
				</InlineNotice>
			{/each}
		{/each}
	</div>
{/snippet}

{#snippet perFile()}
	{#if mediaSettings.length > 0 && mediaItems.length > 0 && onMediaChange}
		<section aria-label={m.compose_setting_group_media_accessibility()}>
			<div class="space-y-3">
				{#each mediaItems as item, mediaIndex (item.id)}
					{@const scopedValues = mediaValues[item.id] ?? {}}
					{@const applicableSettings = mediaSettings.filter(
						(setting) =>
							dependenciesMet(setting, scopedValues) &&
							(!setting.unavailable_reason ||
								isAlwaysRequired(setting) ||
								hasVisibleValue(setting, scopedValues))
					)}
					{#if applicableSettings.length > 0}
						<Field.Set class="gap-3 rounded-md border p-3">
							<Field.Legend variant="label" class="max-w-full truncate px-1">
								{mediaIndex + 1}. {item.label}
							</Field.Legend>
							<div class="grid gap-3 sm:grid-cols-2">
								{#each applicableSettings as setting (setting.key)}
									{@const remoteOptions = dynamicOptions(setting)}
									{@const control = controlFor(setting)}
									<div
										class={setting.type === 'textarea' ||
										setting.type === 'tags' ||
										['media_tags', 'chips', 'user_picker'].includes(control)
											? 'sm:col-span-2'
											: ''}
									>
										{#if setting.unavailable_reason}
											<p class="text-foreground">{settingLabel(setting)}</p>
											<p class="mt-1 text-xs text-muted-foreground">
												{setting.unavailable_reason}
											</p>
											{#if hasVisibleValue(setting, scopedValues)}
												<code class="mt-2 block rounded-md bg-muted px-2 py-1 text-xs break-all">
													{valueAsString(setting.key, scopedValues)}
												</code>
											{/if}
										{:else if setting.type === 'boolean'}
											<label class="flex min-h-8 items-center gap-3 text-sm">
												<Checkbox
													class="size-5"
													checked={valueAsBoolean(setting.key, scopedValues)}
													disabled={Boolean(setting.unavailable_reason)}
													onCheckedChange={(checked) =>
														onMediaChange?.(item.id, setting.key, checked)}
												/>
												<span>{settingLabel(setting)}</span>
											</label>
										{:else}
											<label class="text-muted-foreground" for={mediaFieldId(item.id, setting.key)}>
												{settingLabel(setting)}
												{#if setting.required}
													<span class="text-destructive" aria-hidden="true">*</span>
												{/if}
											</label>

											{#if control === 'remote_picker'}
												<DestinationOptionCombobox
													id={mediaFieldId(item.id, setting.key)}
													value={valueAsString(setting.key, scopedValues) ||
														(setting.required ? '' : '__none__')}
													label={settingLabel(setting)}
													placeholder={m.preview_choose_one()}
													searchPlaceholder={m.compose_search_options()}
													emptyLabel={m.compose_no_provider_options({
														setting: settingLabel(setting)
													})}
													loadingLabel={m.compose_loading_provider_options()}
													disabled={Boolean(setting.unavailable_reason)}
													loading={optionsLoading}
													onValueChange={(value) =>
														onMediaChange?.(
															item.id,
															setting.key,
															value === '__none__' ? '' : value
														)}
													onSearch={(search) => updateOptionSearch(setting, search)}
													options={[
														...(setting.required
															? []
															: [{ value: '__none__', label: m.common_none() }]),
														...remoteOptions.map((option) => ({
															value: option.value,
															label: option.label
														}))
													]}
													class="mt-1 w-full"
												/>
											{:else if setting.type === 'select'}
												{@const mediaDefaultOption = defaultSelectOption(setting)}
												<AppSelect
													id={mediaFieldId(item.id, setting.key)}
													ariaLabel={settingLabel(setting)}
													value={valueAsString(setting.key, scopedValues) ||
														mediaDefaultOption ||
														(setting.required ? '' : '__none__')}
													placeholder={m.preview_choose_one()}
													disabled={Boolean(setting.unavailable_reason)}
													onValueChange={(value) =>
														onMediaChange?.(
															item.id,
															setting.key,
															value === '__none__' ? '' : value
														)}
													options={[
														...(setting.required || mediaDefaultOption
															? []
															: [{ value: '__none__', label: m.common_none() }]),
														...(setting.options ?? []).map((option) => ({
															value: option,
															label: option
														}))
													]}
													class="mt-1 w-full"
												/>
											{:else if control === 'media_tags'}
												<MediaTagEditor
													id={mediaFieldId(item.id, setting.key)}
													value={valueAsString(setting.key, scopedValues)}
													valueKey={setting.key === 'product_tags' ? 'product_id' : 'username'}
													maximum={setting.constraints?.max_items ?? 20}
													disabled={Boolean(setting.unavailable_reason)}
													onChange={(value) => onMediaChange?.(item.id, setting.key, value)}
												/>
											{:else if ['tags', 'language', 'chips', 'user_picker'].includes(control)}
												<TagInput
													id={mediaFieldId(item.id, setting.key)}
													value={valueAsString(setting.key, scopedValues)}
													placeholder={control === 'user_picker' ? '@' : undefined}
													onChange={(value) => onMediaChange?.(item.id, setting.key, value)}
												/>
											{:else if setting.type === 'textarea'}
												<Textarea
													id={mediaFieldId(item.id, setting.key)}
													class="mt-1 min-h-24"
													value={valueAsString(setting.key, scopedValues)}
													maxlength={setting.constraints?.max_length}
													disabled={Boolean(setting.unavailable_reason)}
													oninput={(event) =>
														onMediaChange?.(item.id, setting.key, event.currentTarget.value)}
												/>
											{:else}
												<Input
													id={mediaFieldId(item.id, setting.key)}
													class="mt-1"
													type={inputType(setting)}
													value={valueAsString(setting.key, scopedValues)}
													min={setting.constraints?.minimum}
													max={setting.constraints?.maximum}
													maxlength={setting.constraints?.max_length}
													disabled={Boolean(setting.unavailable_reason)}
													oninput={(event) =>
														onMediaChange?.(item.id, setting.key, event.currentTarget.value)}
												/>
											{/if}
										{/if}

										{#if !setting.unavailable_reason && setting.help}
											<p class="mt-1 text-xs text-muted-foreground">{setting.help}</p>
										{/if}
									</div>
								{/each}
							</div>
						</Field.Set>
					{/if}
				{/each}
			</div>
		</section>
	{/if}
{/snippet}

<div class="grid gap-3" data-testid="destination-settings">
	{#if loading && settings.length === 0}
		<div class="space-y-5" role="status" data-testid="destination-settings-loading">
			<span class="sr-only">{m.common_loading()}</span>
			{#each ['w-24', 'w-32', 'w-20'] as width (width)}
				<div class="space-y-2">
					<Skeleton class={['h-3', width]} />
					<Skeleton class="h-9 w-full rounded-md" />
				</div>
			{/each}
		</div>
	{/if}
	{#if optionsError}
		<InlineNotice tone="error" message={optionsError}>
			{#snippet actions()}
				{#if onRetry}
					<Button type="button" variant="outline" onclick={onRetry}>
						<ThemeIcon role="refresh" class="size-3.5" />
						{m.common_retry()}
					</Button>
				{/if}
			{/snippet}
		</InlineNotice>
	{/if}

	{#if leading.length}{@render fields(leading)}{/if}
	{#if cardApplies}
		<TextCardSettings
			savedPreview={textCardSavedPreview}
			{account}
			{values}
			defaults={textCardDefaults}
			outputProfile={formatValue}
			text={textCardText}
			attachmentCount={textCardAttachmentCount}
			{onChange}
		/>
	{/if}
	{#if others.length || fileSettings}
		<Disclosure
			summary={m.common_more_options()}
			open={others.some((setting) => hasVisibleValue(setting, values))}
		>
			<div class="grid gap-3">
				{#if others.length}{@render fields(others)}{/if}
				{@render perFile()}
			</div>
		</Disclosure>
	{/if}

	{#if unavailableSettings.length > 0}
		<Disclosure
			summary={`${m.accounts_provider_unavailable()} (${unavailableSettings.length})`}
			summaryClass="text-muted-foreground"
			class="border-t pt-3"
		>
			<ul class="space-y-3 pb-2">
				{#each unavailableSettings as setting (setting.key)}
					<li>
						<p class="text-muted-foreground">{settingLabel(setting)}</p>
						<p class="text-xs text-muted-foreground">{setting.unavailable_reason}</p>
					</li>
				{/each}
			</ul>
		</Disclosure>
	{/if}
</div>
