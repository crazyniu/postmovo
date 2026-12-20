<script lang="ts">
	// PostMovo fork: Buffer's Plans and billing. Prices are per channel: the
	// stepper sets how many channels and every card follows it. On the hosted
	// edition the subscription itself opens upstream's plan page.
	import { goto } from '$app/navigation';
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { createPlanStanding } from './plan-standing.svelte.ts';
	import {
		FREE_CHANNEL_LIMIT,
		hostedBillingAvailable,
		paidPlans,
		planPrice,
		type BillingCycle,
		type PaidPlanID
	} from './plans.ts';

	const MAX_CHANNELS = 100;
	const workspace = $derived(workspaceCtx.currentWorkspace);
	const plan = createPlanStanding(() => workspace?.id ?? '');
	const hosted = hostedBillingAvailable();

	let channels = $state(FREE_CHANNEL_LIMIT);
	let cycle = $state<BillingCycle>('yearly');
	let preview = $state(false);
	let picked = false;
	$effect(() => {
		const billed = plan.billedChannels;
		if (picked || billed === undefined) return;
		channels = Math.min(MAX_CHANNELS, Math.max(1, billed));
	});

	const names = {
		essentials: m.postmovo_plan_essentials,
		team: m.settings_plan_team
	} satisfies Record<PaidPlanID, () => string>;
	const features = {
		free: [
			m.postmovo_plan_feature_free_channels,
			m.postmovo_plan_feature_scheduling,
			m.postmovo_nav_insights,
			m.postmovo_plan_feature_community,
			m.postmovo_plan_feature_api
		],
		essentials: [
			m.postmovo_plan_feature_any_channels,
			m.postmovo_plan_feature_first_comment,
			m.postmovo_plan_feature_links,
			m.postmovo_groups_title,
			m.postmovo_admin_media_library
		],
		team: [
			m.postmovo_plan_feature_members,
			m.postmovo_plan_feature_access,
			m.postmovo_plan_feature_approval,
			m.postmovo_plan_feature_workspaces
		]
	} satisfies Record<'free' | PaidPlanID, (() => string)[]>;

	function setChannels(next: number) {
		picked = true;
		channels = Math.min(MAX_CHANNELS, Math.max(1, next));
	}

	function upgrade() {
		if (hosted) void goto(resolveAppPath('/settings?tab=plan'));
		else preview = true;
	}

	function priceLine(id: PaidPlanID) {
		const definition = paidPlans.find((candidate) => candidate.id === id)!;
		const total = planPrice(definition, channels, cycle);
		return cycle === 'yearly'
			? m.postmovo_plan_price_yearly({ count: channels, total })
			: m.postmovo_plan_price_monthly({ count: channels, total });
	}
</script>

<div class="grid gap-6" data-testid="plans-panel">
	<div class="flex flex-wrap items-start gap-4">
		<div class="min-w-0 flex-1">
			<h2 class="text-xl font-semibold">{m.postmovo_plan_headline()}</h2>
			<p class="mt-1 text-sm text-muted-foreground">
				{plan.standing.paid
					? m.postmovo_plan_current_paid({
							plan: plan.standing.name ?? '',
							count: plan.standing.channelLimit
						})
					: m.postmovo_plan_current_free({ count: FREE_CHANNEL_LIMIT })}
			</p>
		</div>
		<div
			class="flex h-10 items-center gap-1 rounded-lg border px-1"
			role="group"
			aria-label={m.postmovo_sidebar_channels()}
		>
			<Button
				size="icon-sm"
				variant="ghost"
				class="[@media(pointer:coarse)]:size-11"
				aria-label={m.postmovo_plan_fewer_channels()}
				disabled={channels <= 1}
				onclick={() => setChannels(channels - 1)}><ThemeIcon role="remove" class="size-4" /></Button
			>
			<span class="min-w-24 text-center text-sm tabular-nums" aria-live="polite"
				>{m.theme_preview_channels({ count: channels })}</span
			>
			<Button
				size="icon-sm"
				variant="ghost"
				class="[@media(pointer:coarse)]:size-11"
				aria-label={m.postmovo_plan_more_channels()}
				disabled={channels >= MAX_CHANNELS}
				onclick={() => setChannels(channels + 1)}><ThemeIcon role="add" class="size-4" /></Button
			>
		</div>
		<div class="flex h-10 rounded-lg border p-0.5" role="group">
			{#each [['monthly', m.postmovo_plan_pay_monthly], ['yearly', m.postmovo_plan_pay_yearly]] as const as [value, label] (value)}
				<button
					type="button"
					aria-pressed={cycle === value}
					class={[
						'flex items-center gap-1.5 rounded-md px-3 text-sm transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none',
						cycle === value
							? 'bg-primary/10 font-medium text-primary'
							: 'text-muted-foreground hover:text-foreground'
					]}
					onclick={() => (cycle = value)}
				>
					{label()}
					{#if value === 'yearly'}<span class="text-xs text-success-foreground"
							>{m.postmovo_plan_save_months()}</span
						>{/if}
				</button>
			{/each}
		</div>
	</div>

	{#if preview}
		<InlineNotice tone="info" message={m.postmovo_plan_not_on_sale()} />
	{/if}

	<div class="grid gap-4 lg:grid-cols-3">
		<section class="relative flex flex-col rounded-2xl border p-5" data-testid="plan-free">
			{#if !plan.standing.paid}
				<span
					class="absolute start-5 -top-2.5 rounded-full bg-foreground px-2.5 py-0.5 text-xs font-semibold text-background"
					>{m.settings_current_plan()}</span
				>
			{/if}
			<h3 class="font-semibold">{m.postmovo_plan_free()}</h3>
			<p class="mt-3 text-3xl font-semibold">$0</p>
			<p class="mt-1 min-h-10 text-sm text-muted-foreground">
				{m.postmovo_plan_free_line({ count: FREE_CHANNEL_LIMIT })}
			</p>
			<ul class="mt-4 grid gap-2 text-sm">
				{#each features.free as feature (feature)}
					<li class="flex gap-2">
						<ThemeIcon
							role="check"
							class="mt-0.5 size-4 shrink-0 text-success-foreground"
						/>{feature()}
					</li>
				{/each}
			</ul>
		</section>
		{#each paidPlans as paid (paid.id)}
			{@const current = plan.standing.paid && plan.standing.name === names[paid.id]()}
			{@const recommended = paid.id === 'essentials'}
			<section
				class={[
					'relative flex flex-col rounded-2xl border p-5',
					recommended ? 'border-primary ring-1 ring-primary' : ''
				]}
				data-testid="plan-{paid.id}"
			>
				{#if current || recommended}
					<span
						class={[
							'absolute start-5 -top-2.5 rounded-full px-2.5 py-0.5 text-xs font-semibold',
							current ? 'bg-foreground text-background' : 'bg-primary text-primary-foreground'
						]}>{current ? m.settings_current_plan() : m.common_recommended()}</span
					>
				{/if}
				<h3 class="font-semibold">{names[paid.id]()}</h3>
				<p class="mt-3 text-3xl font-semibold">
					${cycle === 'yearly' ? paid.monthlyPerChannel * 10 : paid.monthlyPerChannel}<span
						class="ms-1 text-sm font-normal text-muted-foreground"
						>{cycle === 'yearly'
							? m.postmovo_plan_per_channel_year()
							: m.postmovo_plan_per_channel_month()}</span
					>
				</p>
				<p class="mt-1 min-h-10 text-sm text-muted-foreground">{priceLine(paid.id)}</p>
				<Button
					variant={recommended ? 'focal' : 'outline'}
					class="mt-4 w-full [@media(pointer:coarse)]:min-h-11"
					disabled={current}
					onclick={upgrade}
					data-testid="plan-upgrade-{paid.id}"
				>
					{current ? m.settings_current_plan() : m.postmovo_plan_upgrade_short()}
					{#if !current}<ThemeIcon role="chevron-right" class="size-4" />{/if}
				</Button>
				<p class="mt-4 text-xs font-medium text-muted-foreground">
					{paid.id === 'essentials'
						? m.postmovo_plan_everything_free()
						: m.postmovo_plan_everything_essentials()}
				</p>
				<ul class="mt-2 grid gap-2 text-sm">
					{#each features[paid.id] as feature (feature)}
						<li class="flex gap-2">
							<ThemeIcon
								role="check"
								class="mt-0.5 size-4 shrink-0 text-success-foreground"
							/>{feature()}
						</li>
					{/each}
				</ul>
			</section>
		{/each}
	</div>

	{#if hosted && plan.standing.paid}
		<a
			class="justify-self-center text-sm font-medium text-primary hover:underline"
			href={resolveAppPath('/settings?tab=plan')}>{m.postmovo_plan_manage()}</a
		>
	{/if}
</div>
