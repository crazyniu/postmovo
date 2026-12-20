<script lang="ts">
	// PostMovo fork: Buffer's "3/3 channels connected" card above the account
	// button, for organizations on the free plan. Closing it hides it until
	// the channel count or the plan changes.
	import { goto } from '$app/navigation';
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { createPlanStanding } from './plan-standing.svelte.ts';

	let { channelCount }: { channelCount: number } = $props();

	const MAX_SEGMENTS = 12;
	const workspace = $derived(workspaceCtx.currentWorkspace);
	const plan = createPlanStanding(() => workspace?.id ?? '');
	const used = $derived(plan.billedChannels ?? channelCount);
	const limit = $derived(plan.standing.channelLimit);
	const managesBilling = $derived(
		(workspace?.organization_role === 'owner' || workspace?.organization_role === 'admin') &&
			plan.canManageBilling
	);
	const storageKey = $derived(`postmovo:channel-usage-closed:${workspace?.id ?? ''}`);
	const marker = $derived(`${used}/${limit}`);
	let closedAt = $derived(localStorage.getItem(storageKey));
	const shown = $derived(Boolean(workspace) && !plan.standing.paid && closedAt !== marker);
	const segments = $derived(limit <= MAX_SEGMENTS ? limit : 0);

	function close() {
		localStorage.setItem(storageKey, marker);
		closedAt = marker;
	}
</script>

{#if shown}
	<section
		class="mx-3 mb-1 rounded-xl border bg-background p-3 text-sm group-data-[collapsible=icon]:hidden"
		aria-label={m.postmovo_usage_title({ used, limit })}
		data-testid="channel-usage-card"
	>
		<div class="flex items-center gap-2">
			<p class="min-w-0 flex-1 font-medium">{m.postmovo_usage_title({ used, limit })}</p>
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
		{:else}
			<div class="mt-2.5 h-1.5 overflow-hidden rounded-full bg-muted" aria-hidden="true">
				<span
					class="block h-full rounded-full bg-primary"
					style:width="{Math.min(100, (used / limit) * 100)}%"
				></span>
			</div>
		{/if}
		{#if managesBilling}
			<Button
				variant="outline"
				size="sm"
				class="mt-3 w-full [@media(pointer:coarse)]:min-h-11"
				onclick={() => goto(resolveAppPath('/settings?tab=plans'))}
				data-testid="channel-usage-upgrade"
			>
				<ThemeIcon role="launch" class="size-4" />{m.postmovo_usage_upgrade()}
			</Button>
		{/if}
	</section>
{/if}
