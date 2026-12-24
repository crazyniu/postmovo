<script lang="ts">
	// PostMovo fork: how many API requests the person has made against their
	// plan's three windows, after Buffer's Usage card.
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { planDialog } from '#lib/postmovo/billing/plan-dialog-state.svelte.ts';
	import { planName } from '#lib/postmovo/billing/plan-standing.svelte.ts';
	import type { APIUsage } from './api-access.ts';
	import { usagePercent, usageTone, type UsageTone } from './api.ts';

	interface Props {
		usage: APIUsage;
	}
	let { usage }: Props = $props();

	const number = $derived(new Intl.NumberFormat(getLocaleTag()));
	const windows = $derived([
		{ id: '15m', label: m.postmovo_api_usage_15m(), ...usage.quarter_hour },
		{ id: '24h', label: m.postmovo_api_usage_24h(), ...usage.day },
		{ id: '30d', label: m.settings_instance_last_30_days(), ...usage.month }
	]);
	const barTone = {
		ok: 'bg-primary',
		near: 'bg-warning-foreground',
		full: 'bg-destructive'
	} satisfies Record<UsageTone, string>;

	let detailsOpen = $state(false);
</script>

<section aria-labelledby="api-usage" data-testid="api-usage">
	<h2 id="api-usage" class="mb-3 text-base font-semibold">{m.media_filter_usage()}</h2>
	<div class="rounded-xl border">
		<div class="grid gap-5 p-4 sm:grid-cols-3">
			{#each windows as window (window.id)}
				<div data-testid="api-usage-{window.id}">
					<p class="text-sm text-muted-foreground">{window.label}</p>
					<p class="mt-1 text-sm font-medium tabular-nums">
						<span class="text-lg font-semibold">{number.format(window.used)}</span>
						/ {number.format(window.limit)}
					</p>
					<div
						class="mt-2 h-1.5 overflow-hidden rounded-full bg-muted"
						role="progressbar"
						aria-label={window.label}
						aria-valuemin={0}
						aria-valuemax={window.limit}
						aria-valuenow={Math.min(window.used, window.limit)}
					>
						<div
							class={['h-full rounded-full', barTone[usageTone(window.used, window.limit)]]}
							style:width="{usagePercent(window.used, window.limit)}%"
						></div>
					</div>
				</div>
			{/each}
		</div>
		<div class="border-t px-4 py-2">
			<button
				type="button"
				class="flex min-h-9 w-full items-center justify-between gap-2 rounded-md text-sm font-medium focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none [@media(pointer:coarse)]:min-h-11"
				aria-expanded={detailsOpen}
				aria-controls="api-usage-details"
				onclick={() => (detailsOpen = !detailsOpen)}
				data-testid="api-usage-toggle"
			>
				{detailsOpen ? m.postmovo_api_usage_hide() : m.postmovo_api_usage_show()}
				<ThemeIcon
					role={detailsOpen ? 'chevron-up' : 'chevron-down'}
					class="size-4 text-muted-foreground"
					aria-hidden="true"
				/>
			</button>
			{#if detailsOpen}
				<div id="api-usage-details" class="pt-1 pb-2 text-sm" data-testid="api-usage-details">
					<p class="font-medium">{m.postmovo_api_usage_plan({ plan: planName(usage.plan) })}</p>
					<dl class="mt-2 divide-y">
						<div class="flex flex-wrap justify-between gap-x-4 gap-y-0.5 py-2">
							<dt class="text-muted-foreground">{m.postmovo_api_usage_15m()}</dt>
							<dd class="tabular-nums">
								{number.format(usage.quarter_hour.limit)} · {m.postmovo_api_usage_fixed()}
							</dd>
						</div>
						<div class="flex flex-wrap justify-between gap-x-4 gap-y-0.5 py-2">
							<dt class="text-muted-foreground">{m.postmovo_api_usage_24h()}</dt>
							<dd class="tabular-nums">
								{number.format(usage.day.limit)} · {m.postmovo_api_usage_fixed()}
							</dd>
						</div>
						<div class="flex flex-wrap justify-between gap-x-4 gap-y-0.5 py-2">
							<dt class="text-muted-foreground">{m.settings_instance_last_30_days()}</dt>
							<dd class="tabular-nums">
								{m.postmovo_api_usage_per_channel({
									count: number.format(usage.month_per_channel),
									cap: number.format(usage.month_cap)
								})}
							</dd>
						</div>
					</dl>
					{#if usage.plan !== 'agency'}
						<div class="mt-2 flex flex-wrap items-center gap-3 rounded-lg bg-muted/40 p-3">
							<p class="min-w-0 flex-1 basis-56 text-muted-foreground">
								{m.postmovo_api_usage_more()}
							</p>
							<Button
								variant="outline"
								size="sm"
								class="[@media(pointer:coarse)]:min-h-11"
								onclick={() => planDialog.show()}>{m.settings_instance_change_plan()}</Button
							>
						</div>
					{/if}
				</div>
			{/if}
		</div>
	</div>
	<p class="mt-2 text-sm text-muted-foreground">{m.postmovo_api_usage_shared()}</p>
</section>
