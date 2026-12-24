<script lang="ts">
	// PostMovo fork: Buffer's "3/3 channels connected" card above the account
	// button, for organizations on the Free plan or the trial. Closing it hides
	// it until the channel count or the plan changes.
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { planDialog } from './plan-dialog-state.svelte.ts';
	import { createPlanStanding } from './plan-standing.svelte.ts';

	const MAX_SEGMENTS = 12;
	const workspace = $derived(workspaceCtx.currentWorkspace);
	const plan = createPlanStanding(() => workspace?.id ?? '');
	const used = $derived(plan.usedChannels ?? 0);
	const limit = $derived(plan.channelLimit ?? 0);
	const trial = $derived(plan.trialActive);
	const title = $derived(
		trial
			? plan.trialDaysLeft > 1
				? m.postmovo_usage_trial({ days: plan.trialDaysLeft })
				: m.postmovo_usage_trial_one()
			: m.postmovo_usage_title({ used, limit })
	);
	const storageKey = $derived(`postmovo:channel-usage-closed:${workspace?.id ?? ''}`);
	const marker = $derived(trial ? `trial:${plan.trialDaysLeft}` : `${used}/${limit}`);
	let closedAt = $derived(localStorage.getItem(storageKey));
	// A count of none says nothing, so the card waits for the first channel.
	const shown = $derived(
		plan.loaded &&
			plan.enabled &&
			Boolean(workspace) &&
			!plan.paid &&
			used > 0 &&
			closedAt !== marker
	);
	const segments = $derived(!trial && limit <= MAX_SEGMENTS ? limit : 0);

	function close() {
		localStorage.setItem(storageKey, marker);
		closedAt = marker;
	}
</script>

{#if shown}
	<section
		class="mx-3 mb-1 rounded-xl border bg-background p-3 text-sm group-data-[collapsible=icon]:hidden"
		aria-label={title}
		data-testid="channel-usage-card"
	>
		<div class="flex items-center gap-2">
			<p class="min-w-0 flex-1 font-medium">{title}</p>
			<button
				type="button"
				class="-me-1 grid size-7 place-items-center rounded-md text-muted-foreground hover:bg-muted hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none [@media(pointer:coarse)]:size-11"
				aria-label={m.common_close()}
				onclick={close}><ThemeIcon role="close" class="size-4" /></button
			>
		</div>
		{#if segments}
			<div class="mt-2.5 flex gap-1" aria-hidden="true">
				{#each Array.from({ length: segments }, (_, index) => index) as index (index)}
					<span class={['h-1.5 flex-1 rounded-full', index < used ? 'bg-primary' : 'bg-muted']}
					></span>
				{/each}
			</div>
		{/if}
		{#if plan.canManage}
			<Button
				variant="outline"
				size="sm"
				class="mt-3 w-full [@media(pointer:coarse)]:min-h-11"
				onclick={() => planDialog.show()}
				data-testid="channel-usage-upgrade"
			>
				<ThemeIcon role="launch" class="size-4" />{trial
					? m.postmovo_usage_see_plans()
					: plan.trialAvailable
						? m.postmovo_usage_try_team()
						: m.postmovo_usage_upgrade()}
			</Button>
		{/if}
	</section>
{/if}
