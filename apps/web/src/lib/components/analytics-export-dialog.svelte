<script lang="ts">
	import * as Field from '@openpost/ui/components/field';
	import { downloadBlob } from '#lib/download-blob.ts';
	import AsyncActionButton from '#lib/components/async-action-button.svelte';
	import AccountPickerList from '#lib/components/account-picker/list.svelte';
	import AccountPickerRow from '#lib/components/account-picker/row.svelte';
	import { client } from '#lib/api/client.ts';
	import type { paths } from '#lib/api/types.js';
	import { Button } from '@openpost/ui/components/button';
	import { Checkbox } from '@openpost/ui/components/checkbox';
	import * as Dialog from '@openpost/ui/components/dialog';
	import { Label } from '@openpost/ui/components/label';
	import * as Select from '@openpost/ui/components/select';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import TimezoneSelect from '#lib/components/timezone-select.svelte';
	import { analyticsMetricLabel } from '#lib/analytics-metric-label.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { formatSocialAccountName, getPlatformName } from '#lib/utils.ts';

	type ExportFormat = 'csv' | 'xlsx' | 'json';
	type GroupBy = 'post' | 'day' | 'week' | 'month' | 'platform' | 'account';
	type Dataset = 'report' | 'posts' | 'daily' | 'accounts';

	type ExportQuery = NonNullable<paths['/analytics/export']['get']['parameters']['query']>;

	interface Props {
		open?: boolean;
		workspaceId: string;
		days: number;
		from?: string;
		to?: string;
		rangeLabel?: string;
		accountIds?: string[];
		/** Keeps posts carrying any of these tags, like the page it opens from. */
		tagIds?: string[];
		/** The Workspace's time zone, which the page's days are cut in. */
		timeZone: string;
		/** Connected account identities, including multiple accounts per platform. */
		accounts: { id: string; username: string; platform: string; avatar_url?: string | null }[];
		/** Metric keys measured across the full filtered population. */
		metrics: string[];
	}

	let {
		open = $bindable(false),
		workspaceId,
		days,
		from = '',
		to = '',
		rangeLabel,
		accountIds = [],
		tagIds = [],
		timeZone,
		accounts,
		metrics
	}: Props = $props();

	function fetchExport(query: ExportQuery) {
		return client.GET('/analytics/export', { params: { query }, parseAs: 'blob' });
	}

	const groupOptions: GroupBy[] = ['post', 'day', 'week', 'month', 'platform', 'account'];
	const datasetOptions: Dataset[] = ['report', 'posts', 'daily', 'accounts'];

	let format = $state<ExportFormat>('csv');
	let timezone = $state('UTC');
	let groupBy = $state<GroupBy>('day');
	let dataset = $state<Dataset>('report');
	// Empty selections mean "everything", so the default export needs no setup.
	let selectedAccounts = $state<string[]>([]);
	let selectedMetrics = $state<string[]>([]);
	const includesYouTube = $derived(
		accounts.some(
			(account) =>
				account.platform === 'youtube' &&
				(selectedAccounts.length === 0 || selectedAccounts.includes(account.id))
		)
	);
	let exporting = $state(false);
	let error = $state('');

	$effect(() => {
		if (open) {
			selectedAccounts = [...accountIds];
			timezone = timeZone;
			error = '';
			selectedMetrics = [];
		}
	});

	const formatOptions = $derived([
		{ value: 'csv' as const, label: m.analytics_export_format_csv() },
		{ value: 'xlsx' as const, label: m.analytics_export_format_xlsx() },
		{ value: 'json' as const, label: m.common_json() }
	]);

	function groupLabel(value: GroupBy) {
		switch (value) {
			case 'post':
				return m.analytics_export_group_post();
			case 'day':
				return m.analytics_export_group_day();
			case 'week':
				return m.analytics_export_group_week();
			case 'month':
				return m.analytics_export_group_month();
			case 'platform':
				return m.analytics_export_group_platform();
			default:
				return m.common_channel();
		}
	}

	function datasetLabel(value: Dataset) {
		switch (value) {
			case 'report':
				return m.analytics_export_table_report();
			case 'posts':
				return m.common_posts();
			case 'daily':
				return m.analytics_export_table_daily();
			default:
				return m.postmovo_sidebar_channels();
		}
	}

	/** An empty selection means every account, so unchecking one keeps the rest. */
	function toggleAccount(id: string) {
		const all = accounts.map((account) => account.id);
		const current = selectedAccounts.length === 0 ? all : selectedAccounts;
		const next = toggle(current, id, !current.includes(id));
		selectedAccounts =
			next.length === all.length && all.every((item) => next.includes(item)) ? [] : next;
	}

	function toggle(list: string[], value: string, checked: boolean) {
		return checked ? [...list, value] : list.filter((item) => item !== value);
	}

	function filenameFrom(response: Response) {
		const match = /filename="?([^";]+)"?/i.exec(response.headers.get('content-disposition') ?? '');
		const range = from && to ? `${from}_${to}` : days === 0 ? 'all-time' : `last-${days}-days`;
		return match?.[1] ?? `postmovo-analytics-${range}.${format}`;
	}

	async function download() {
		if (exporting || !workspaceId) return;
		exporting = true;
		error = '';
		try {
			const result = await fetchExport({
				workspace_id: workspaceId,
				days,
				from: from || undefined,
				to: to || undefined,
				account_ids: selectedAccounts.join(',') || undefined,
				tag_ids: tagIds.join(',') || undefined,
				format,
				timezone,
				group_by: groupBy,
				dataset,
				metrics:
					format === 'xlsx' || dataset === 'report' || dataset === 'posts'
						? selectedMetrics.join(',') || undefined
						: undefined
			});
			if (result.error || !(result.data instanceof Blob))
				throw new Error('analytics export failed');
			downloadBlob(result.data, filenameFrom(result.response));
			open = false;
		} catch {
			error = m.analytics_export_failed();
		} finally {
			exporting = false;
		}
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="flex max-h-[calc(100dvh-2rem)] flex-col overflow-hidden sm:max-w-xl">
		<Dialog.Header>
			<Dialog.Title>{m.analytics_export_title()}</Dialog.Title>
			<Dialog.Description
				>{rangeLabel
					? m.analytics_range_export_description({ range: rangeLabel })
					: m.analytics_export_description({ days })}</Dialog.Description
			>
		</Dialog.Header>
		<div class="min-h-0 flex-1 space-y-5 overflow-y-auto pe-1" data-testid="analytics-export-form">
			<div class="space-y-2">
				<Label id="analytics-export-format-label">{m.video_editor_export_container()}</Label>
				<div
					class="inline-flex flex-wrap gap-0.5 rounded-md bg-muted p-0.5"
					role="group"
					aria-labelledby="analytics-export-format-label"
				>
					{#each formatOptions as option (option.value)}
						<Button
							type="button"
							variant="ghost"
							class={format === option.value
								? 'h-10 bg-background text-foreground shadow-xs hover:bg-background sm:h-8'
								: 'h-10 text-muted-foreground sm:h-8'}
							aria-pressed={format === option.value}
							onclick={() => (format = option.value)}>{option.label}</Button
						>
					{/each}
				</div>
			</div>

			<div class="grid gap-4 sm:grid-cols-2">
				<div class="space-y-2">
					<Label for="analytics-export-timezone">{m.common_timezone()}</Label>
					<TimezoneSelect
						id="analytics-export-timezone"
						bind:value={timezone}
						triggerClass="h-11 w-full sm:h-9"
					/>
				</div>
				<div class="space-y-2">
					<Label for="analytics-export-group">{m.analytics_export_group_by()}</Label>
					<Select.Root
						type="single"
						value={groupBy}
						onValueChange={(value) => (groupBy = value as GroupBy)}
					>
						<Select.Trigger id="analytics-export-group" class="h-11 w-full sm:h-9">
							{groupLabel(groupBy)}
						</Select.Trigger>
						<Select.Content>
							{#each groupOptions as option (option)}
								<Select.Item value={option}>{groupLabel(option)}</Select.Item>
							{/each}
						</Select.Content>
					</Select.Root>
				</div>
			</div>

			{#if format !== 'xlsx'}
				<div class="space-y-2">
					<Label for="analytics-export-table">{m.analytics_export_table()}</Label>
					<Select.Root
						type="single"
						value={dataset}
						onValueChange={(value) => (dataset = value as Dataset)}
					>
						<Select.Trigger id="analytics-export-table" class="h-11 w-full sm:h-9">
							{datasetLabel(dataset)}
						</Select.Trigger>
						<Select.Content>
							{#each datasetOptions as option (option)}
								<Select.Item value={option}>{datasetLabel(option)}</Select.Item>
							{/each}
						</Select.Content>
					</Select.Root>
				</div>
			{/if}

			{#if accounts.length > 0}
				<Field.Set class="min-w-0 gap-2">
					<Field.Legend variant="label">{m.postmovo_sidebar_channels()}</Field.Legend>
					<label class="flex min-h-11 cursor-pointer items-center gap-2 text-sm">
						<Checkbox
							checked={selectedAccounts.length === 0}
							indeterminate={selectedAccounts.length > 0}
							onCheckedChange={() => (selectedAccounts = [])}
						/>
						<span>{m.postmovo_publish_all_channels()}</span>
					</label>
					<AccountPickerList
						{accounts}
						searchText={(account) =>
							`${formatSocialAccountName(account.username, account.platform)} ${account.username} ${getPlatformName(account.platform)}`}
					>
						{#snippet children(account)}
							<AccountPickerRow
								name={formatSocialAccountName(account.username, account.platform) ||
									account.platform}
								platform={account.platform}
								avatarUrl={account.avatar_url}
								selected={selectedAccounts.length === 0 || selectedAccounts.includes(account.id)}
								onToggle={() => toggleAccount(account.id)}
							/>
						{/snippet}
					</AccountPickerList>
				</Field.Set>
			{/if}

			{#if metrics.length > 0 && (format === 'xlsx' || dataset === 'report' || dataset === 'posts')}
				<Field.Set class="min-w-0 gap-2">
					<Field.Legend variant="label">{m.analytics_export_metrics()}</Field.Legend>
					<p class="text-xs text-muted-foreground">{m.analytics_export_all_if_empty()}</p>
					<div class="grid grid-cols-1 gap-2 sm:grid-cols-2">
						{#each metrics as metric (metric)}
							<div class="flex min-h-11 items-center gap-2">
								<Checkbox
									id={`analytics-export-metric-${metric}`}
									checked={selectedMetrics.includes(metric)}
									onCheckedChange={(checked) =>
										(selectedMetrics = toggle(selectedMetrics, metric, checked === true))}
								/>
								<Label for={`analytics-export-metric-${metric}`} class="font-normal">
									{analyticsMetricLabel(metric)}
								</Label>
							</div>
						{/each}
					</div>
				</Field.Set>
			{/if}

			{#if error}
				<InlineNotice tone="error" message={error} />
			{/if}
			{#if includesYouTube}
				<p class="text-xs leading-5 text-muted-foreground">
					{m.analytics_export_youtube_retention()}
					<a
						href="https://postmovo.com/terms#youtube-data-exports"
						target="_blank"
						rel="noopener noreferrer"
						class="underline underline-offset-2">{m.analytics_export_youtube_terms()}</a
					>
				</p>
			{/if}
		</div>
		<Dialog.Footer>
			<Button type="button" variant="outline" onclick={() => (open = false)}>
				{m.common_cancel()}
			</Button>
			<AsyncActionButton
				label={m.common_download()}
				icon="download"
				disabled={!workspaceId}
				onclick={download}
			/>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
