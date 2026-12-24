<script lang="ts">
	// The foot of the composer: what stands in the way, and one button that says
	// what it will do.
	import type { Snippet } from 'svelte';
	import { Button } from '@openpost/ui/components/button';
	import { ProtectedIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';

	interface Props {
		label: string;
		enabled: boolean;
		busy?: boolean;
		/** Why the post cannot go out as chosen. */
		reasons?: readonly string[];
		/** Leads to the first of the reasons. */
		onReason?: () => void;
		onSubmit: () => void;
		/** A second way to go on, such as asking for approval. */
		beside?: Snippet;
		/** Above everything: what the networks want said before a post goes out. */
		notices?: Snippet;
	}

	let {
		label,
		enabled,
		busy = false,
		reasons = [],
		onReason,
		onSubmit,
		beside,
		notices
	}: Props = $props();
</script>

<div data-slot="split-form-foot" data-testid="composer-submit-bar">
	{@render notices?.()}
	{#if reasons.length}
		<button
			type="button"
			class="line-clamp-2 text-start text-destructive hover:underline focus-visible:outline-2 focus-visible:outline-ring"
			onclick={onReason}
			data-testid="composer-blocked"
			>{reasons[0]}{reasons.length > 1
				? ` · ${m.postmovo_submit_more_issues({ count: reasons.length - 1 })}`
				: ''}</button
		>
	{/if}
	<div class="flex gap-2">
		{@render beside?.()}
		<Button
			variant="focal"
			class="min-w-0 flex-1"
			disabled={!enabled || busy}
			aria-busy={busy}
			onclick={onSubmit}
			data-testid="composer-submit"
		>
			{#if busy}
				<ProtectedIcon icon="loading" class="size-4 animate-spin motion-reduce:animate-none" />
			{/if}
			<span class="truncate">{label}</span>
		</Button>
	</div>
</div>
