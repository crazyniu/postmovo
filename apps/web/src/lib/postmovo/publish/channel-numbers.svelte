<script lang="ts">
	// PostMovo fork: one channel's own numbers for a post, or why it has none.
	import type { MissingNumbers } from './missing-numbers.ts';
	import { numberLabel } from './number-labels.ts';
	import NumberValue from './number-value.svelte';
	import NumbersNote from './numbers-note.svelte';
	import { detailKeys, reportedKeys, type NumberKey, type PostNumbers } from './post-numbers.ts';

	let {
		numbers = {},
		missing,
		accountId,
		commentsHref,
		onleave
	}: {
		numbers?: PostNumbers;
		missing: MissingNumbers | null;
		accountId: string;
		commentsHref?: string;
		onleave?: () => void;
	} = $props();

	const keys = $derived<NumberKey[]>(reportedKeys(numbers, ['seen', ...detailKeys]));
</script>

{#if keys.length > 0}
	<dl class="mt-2.5 flex flex-wrap gap-x-5 gap-y-2 text-sm" data-testid="channel-numbers">
		{#each keys as key (key)}
			<div>
				<dt class="text-xs text-muted-foreground">{numberLabel(numbers, key)}</dt>
				<dd class="font-medium tabular-nums">
					<NumberValue {numbers} name={key} {commentsHref} {onleave} />
				</dd>
			</div>
		{/each}
	</dl>
{/if}
{#if missing}
	<p class="mt-2 text-xs text-muted-foreground"><NumbersNote {missing} {accountId} /></p>
{/if}
