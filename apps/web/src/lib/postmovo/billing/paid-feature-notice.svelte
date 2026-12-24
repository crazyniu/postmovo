<script lang="ts">
	// PostMovo fork: what Buffer shows where a plan leaves a feature out: what
	// the feature is for and the way to get it. The plan dialog offers the
	// trial first when the organization still has one.
	import { Zap } from '@lucide/svelte';
	import { Button } from '@openpost/ui/components/button';
	import { m } from '#lib/paraglide/messages.js';
	import { planDialog } from './plan-dialog-state.svelte.ts';

	let {
		title,
		body,
		trialAvailable,
		canManage
	}: { title: string; body: string; trialAvailable: boolean; canManage: boolean } = $props();
</script>

<section
	class="mb-6 flex flex-wrap items-center gap-3 rounded-xl border bg-primary/5 p-4"
	data-testid="paid-feature-notice"
>
	<span class="grid size-9 shrink-0 place-items-center rounded-lg bg-primary/10 text-primary">
		<Zap class="size-4" aria-hidden="true" />
	</span>
	<div class="min-w-0 flex-1 basis-56">
		<h2 class="text-sm font-semibold">{title}</h2>
		<p class="text-sm text-muted-foreground">{body}</p>
	</div>
	{#if canManage}
		<Button variant="focal" size="sm" onclick={() => planDialog.show()}>
			{trialAvailable ? m.postmovo_plan_trial_start() : m.postmovo_plan_upgrade()}
		</Button>
	{:else}
		<p class="text-sm text-muted-foreground">{m.postmovo_plan_trial_ask_admin()}</p>
	{/if}
</section>
