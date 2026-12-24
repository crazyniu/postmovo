<script lang="ts">
	// PostMovo fork: the composer's required details, one collapsible row per
	// channel instead of upstream's flat grid,
	// with networks' raw option values written as words.
	import type { SocialAccount } from '#lib/api/client.ts';
	import type { components } from '#lib/api/types.js';
	import { Button } from '@openpost/ui/components/button';
	import { Checkbox } from '@openpost/ui/components/checkbox';
	import { Input } from '@openpost/ui/components/input';
	import { Textarea } from '@openpost/ui/components/textarea';
	import CheckIcon from '@lucide/svelte/icons/check';
	import ChevronDownIcon from '@lucide/svelte/icons/chevron-down';
	import { onDestroy } from 'svelte';
	import { SvelteMap, SvelteSet } from 'svelte/reactivity';
	import AppSelect from '#lib/components/app-select.svelte';
	import DestinationOptionCombobox from '#lib/components/destination-option-combobox.svelte';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { destinationAccountLabel } from '#lib/components/account-presentation.ts';
	import type { ComposerSettings, ComposerSettingValue } from '#lib/components/compose/modes.ts';
	import {
		activeRequiredDestinationFields,
		requiredFieldIsMissing
	} from '#lib/components/compose/required-destination-fields.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { settingLabel, staticAudienceLabel } from '#lib/setting-label.ts';
	import { formatSocialAccountName, getPlatformKey, getPlatformName } from '#lib/utils.ts';
	import LanguagePicker from './language-picker.svelte';
	import { choiceLabel } from './option-labels.ts';

	type ResolvedAccountCapability = components['schemas']['ResolvedAccountCapability'];
	type DestinationOption = components['schemas']['DestinationOption'];
	type SettingDefinition = components['schemas']['SettingDefinition'];

	interface Props {
		accounts: SocialAccount[];
		resolvedByAccount: Record<string, ResolvedAccountCapability>;
		valuesByAccount: Record<string, ComposerSettings>;
		optionGroupsByAccount: Record<string, Record<string, DestinationOption[]>>;
		optionErrorsByAccount?: Record<string, string>;
		optionsLoadingAccountIds?: ReadonlySet<string>;
		onChange: (account: SocialAccount, key: string, value: ComposerSettingValue) => void;
		/** Searches a list that lives on the network. */
		onOptionSearch?: (account: SocialAccount, setting: SettingDefinition, search: string) => void;
		onFormatChange: (account: SocialAccount, outputProfile: string) => void;
		onAddMedia: () => void;
		mediaActionDisabled?: boolean;
		/** Accounts whose link URL the post's link choice supplies. */
		linkedAccountIds?: ReadonlySet<string>;
	}

	let {
		accounts,
		resolvedByAccount,
		valuesByAccount,
		optionGroupsByAccount,
		optionErrorsByAccount = {},
		optionsLoadingAccountIds,
		onChange,
		onOptionSearch,
		onFormatChange,
		onAddMedia,
		mediaActionDisabled = false,
		linkedAccountIds
	}: Props = $props();

	const requiredFields = $derived(
		activeRequiredDestinationFields(
			accounts.map((account) => account.id),
			resolvedByAccount,
			valuesByAccount
		).filter(
			// The link in the post, or the one chosen in its preview, is the URL;
			// asking for it again would repeat the link.
			(field) =>
				!(
					(field.setting.key === 'url' || field.setting.key === 'link_url') &&
					linkedAccountIds?.has(field.accountId) &&
					!requiredFieldIsMissing(field.setting, valuesByAccount[field.accountId] ?? {})
				)
		)
	);

	// What one channel still needs: a format, its own fields, media.
	const groups = $derived(
		accounts
			.map((account) => {
				const capability = resolvedByAccount[account.id];
				const values = valuesByAccount[account.id] ?? {};
				const settings = requiredFields
					.filter((field) => field.accountId === account.id)
					.map((field) => field.setting);
				const formats = capability?.format_selection_required
					? (capability.available_formats ?? []).filter((format) => format.compatible)
					: undefined;
				const media = (capability?.issues ?? []).some((issue) => issue.code === 'media_required');
				const missing =
					settings.filter((setting) => requiredFieldIsMissing(setting, values)).length +
					(formats ? 1 : 0) +
					(media ? 1 : 0);
				return { account, settings, formats, media, missing };
			})
			.filter((group) => group.settings.length > 0 || group.formats || group.media)
	);

	// A channel opens by itself when it first shows with something to fill;
	// after that only its header toggles it, so a row never closes under a
	// field someone is typing in.
	const firstSeen = new Map<string, boolean>();
	const toggled = new SvelteMap<string, boolean>();
	// A field is only marked wrong once its author has left it empty.
	const left = new SvelteSet<string>();
	function isOpen(accountId: string, missing: number) {
		if (!firstSeen.has(accountId)) firstSeen.set(accountId, missing > 0);
		return toggled.get(accountId) ?? firstSeen.get(accountId) ?? true;
	}

	function accountName(account: SocialAccount): string {
		return (
			formatSocialAccountName(account.account_username, account.platform, account.alias) ||
			account.slug ||
			getPlatformName(account.platform)
		);
	}

	function valueAsString(accountId: string, key: string): string {
		const value = valuesByAccount[accountId]?.[key];
		return value === undefined || value === null ? '' : String(value);
	}

	function optionsFor(accountId: string, setting: SettingDefinition) {
		if (setting.options_source) {
			return (optionGroupsByAccount[accountId]?.[setting.options_source] ?? []).map((option) => ({
				value: option.value,
				label: option.label
			}));
		}
		return (setting.options ?? []).map((option) => ({
			value: option,
			label: staticAudienceLabel(setting, option) ?? choiceLabel(setting.key, option)
		}));
	}

	let searchTimer: ReturnType<typeof setTimeout> | undefined;
	function search(account: SocialAccount, setting: SettingDefinition, words: string) {
		clearTimeout(searchTimer);
		searchTimer = setTimeout(() => onOptionSearch?.(account, setting, words), 250);
	}
	onDestroy(() => clearTimeout(searchTimer));
</script>

{#if groups.length > 0}
	<section
		class="mt-4 overflow-hidden rounded-xl border border-border/70 bg-card"
		aria-labelledby="required-destination-fields-title"
		data-testid="required-details"
	>
		<h2
			id="required-destination-fields-title"
			class="border-b border-border/70 bg-muted/30 px-3 py-2 text-sm font-semibold sm:px-4"
		>
			{m.compose_required_details()}
		</h2>

		<ul class="divide-y divide-border/70">
			{#each groups as group (group.account.id)}
				{@const account = group.account}
				{@const open = isOpen(account.id, group.missing)}
				<li
					data-testid="required-details-channel"
					data-account={account.id}
					data-missing={group.missing}
				>
					<button
						type="button"
						class="flex min-h-11 w-full items-center gap-3 px-3 py-2 text-start hover:bg-muted/40 focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none focus-visible:ring-inset sm:px-4"
						aria-expanded={open}
						aria-controls="required-details-{account.id}"
						data-testid="required-details-toggle"
						onclick={() => toggled.set(account.id, !open)}
					>
						<SocialAccountAvatar
							name={accountName(account)}
							platform={account.platform}
							avatarUrl={account.account_avatar_url}
							size="sm"
						/>
						<span class="min-w-0 flex-1">
							<span class="block truncate text-sm font-medium">{accountName(account)}</span>
							<span class="block truncate text-xs text-muted-foreground">
								{getPlatformName(account.platform)}
							</span>
						</span>
						{#if group.missing > 0}
							<span
								class="shrink-0 rounded-full bg-destructive/10 px-2 py-0.5 text-xs font-medium text-destructive"
							>
								{m.postmovo_required_to_fill({ count: group.missing })}
							</span>
						{:else}
							<span
								class="flex shrink-0 items-center gap-1 text-xs font-medium text-muted-foreground"
							>
								<CheckIcon class="size-3.5" aria-hidden="true" />
								{m.common_done()}
							</span>
						{/if}
						<ChevronDownIcon
							class="size-4 shrink-0 text-muted-foreground transition-transform motion-reduce:transition-none {open
								? 'rotate-180'
								: ''}"
							aria-hidden="true"
						/>
					</button>

					{#if open}
						<div
							id="required-details-{account.id}"
							class="grid gap-3 px-3 pt-1 pb-4 sm:grid-cols-2 sm:px-4"
						>
							{#if group.formats}
								<div class="min-w-0">
									<label
										class="mb-1 block text-xs font-medium text-muted-foreground"
										for="required-format-{account.id}"
									>
										{m.video_editor_format()}
										<span class="text-destructive" aria-hidden="true">*</span>
									</label>
									<AppSelect
										value=""
										options={group.formats.map((format) => ({
											value: format.output_profile,
											label: format.label
										}))}
										placeholder={m.common_choose_a_format()}
										ariaLabel={m.compose_format_for_account({
											account: destinationAccountLabel(account)
										})}
										class="h-11 w-full"
										onValueChange={(value) => onFormatChange(account, value)}
									/>
								</div>
							{/if}

							{#each group.settings as setting (setting.key)}
								{@const missing = requiredFieldIsMissing(
									setting,
									valuesByAccount[account.id] ?? {}
								)}
								{@const label = settingLabel(setting)}
								<div class={['min-w-0', setting.type === 'textarea' ? 'sm:col-span-2' : '']}>
									{#if setting.type === 'boolean'}
										<label
											class="flex min-h-11 items-center gap-3 rounded-md border bg-background px-3 py-2 text-sm sm:mt-5"
										>
											<Checkbox
												checked={valuesByAccount[account.id]?.[setting.key] === true}
												onCheckedChange={(checked) => onChange(account, setting.key, checked)}
											/>
											<span class="min-w-0">
												{label}
												<span class="text-destructive" aria-hidden="true">*</span>
											</span>
										</label>
									{:else}
										<label
											class="mb-1 block text-xs font-medium text-muted-foreground"
											for="required-{account.id}-{setting.key}"
										>
											{label}
											<span class="text-destructive" aria-hidden="true">*</span>
										</label>
										{#if setting.control === 'language'}
											<LanguagePicker
												id="required-{account.id}-{setting.key}"
												{label}
												platform={getPlatformKey(account.platform)}
												value={valueAsString(account.id, setting.key)}
												required
												onChange={(value) => onChange(account, setting.key, value)}
											/>
										{:else if setting.control !== 'remote_picker' && (setting.control === 'select' || setting.type === 'select')}
											<AppSelect
												value={valueAsString(account.id, setting.key)}
												options={optionsFor(account.id, setting)}
												placeholder={m.compose_choose_value({ field: label })}
												ariaLabel={`${label} · ${destinationAccountLabel(account)}`}
												class="h-11 w-full"
												onValueChange={(value) => onChange(account, setting.key, value)}
											/>
										{:else if setting.control === 'remote_picker'}
											<DestinationOptionCombobox
												id="required-{account.id}-{setting.key}"
												value={valueAsString(account.id, setting.key)}
												label={`${label} · ${destinationAccountLabel(account)}`}
												placeholder={m.compose_choose_value({ field: label })}
												searchPlaceholder={m.compose_search_options()}
												emptyLabel={m.compose_no_provider_options({ setting: label })}
												loadingLabel={m.compose_loading_provider_options()}
												loading={optionsLoadingAccountIds?.has(account.id)}
												options={optionsFor(account.id, setting)}
												onSearch={(words) => search(account, setting, words)}
												onValueChange={(value) => onChange(account, setting.key, value)}
												class="w-full"
											/>
											{#if optionErrorsByAccount[account.id]}
												<p class="mt-1 text-xs text-destructive">
													{optionErrorsByAccount[account.id]}
												</p>
											{/if}
										{:else if setting.type === 'textarea'}
											<Textarea
												id="required-{account.id}-{setting.key}"
												value={valueAsString(account.id, setting.key)}
												class="min-h-24"
												aria-invalid={missing && left.has(`${account.id}:${setting.key}`)}
												onblur={() => left.add(`${account.id}:${setting.key}`)}
												oninput={(event) =>
													onChange(account, setting.key, event.currentTarget.value)}
											/>
										{:else}
											<Input
												id="required-{account.id}-{setting.key}"
												type={setting.type === 'number'
													? 'number'
													: setting.type === 'url'
														? 'url'
														: 'text'}
												value={valueAsString(account.id, setting.key)}
												class="h-11 w-full"
												aria-invalid={missing && left.has(`${account.id}:${setting.key}`)}
												onblur={() => left.add(`${account.id}:${setting.key}`)}
												oninput={(event) =>
													onChange(account, setting.key, event.currentTarget.value)}
											/>
										{/if}
									{/if}
								</div>
							{/each}

							{#if group.media}
								<div
									class="flex min-h-11 min-w-0 items-center justify-between gap-3 rounded-md border bg-background px-3 py-2 sm:col-span-2"
								>
									<p class="min-w-0 text-sm font-medium">{m.compose_media_required()}</p>
									<Button
										type="button"
										variant="outline"
										size="sm"
										class="shrink-0"
										disabled={mediaActionDisabled}
										aria-busy={mediaActionDisabled}
										onclick={onAddMedia}
									>
										{m.media_picker_add_media()}
									</Button>
								</div>
							{/if}
						</div>
					{/if}
				</li>
			{/each}
		</ul>
	</section>
{/if}
