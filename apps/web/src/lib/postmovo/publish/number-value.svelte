<script lang="ts">
	// PostMovo fork: one number of a post. Comments lead to where they are answered.
	import { detailNumber } from './number-labels.ts';
	import type { NumberKey, PostNumbers } from './post-numbers.ts';

	let {
		numbers,
		name,
		commentsHref = '',
		onleave
	}: {
		numbers: PostNumbers;
		name: NumberKey;
		commentsHref?: string;
		/** Runs before the link leads away. */
		onleave?: () => void;
	} = $props();
</script>

{#if name === 'comments' && commentsHref && numbers.comments}
	<a
		href={commentsHref}
		class="rounded-sm underline decoration-muted-foreground/50 underline-offset-4 hover:decoration-current focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
		onclick={() => onleave?.()}>{detailNumber(numbers, name)}</a
	>
{:else}{detailNumber(numbers, name)}{/if}
