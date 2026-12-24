<script lang="ts">
	// PostMovo fork: why a channel has no numbers for a post, and the way to its
	// connection when that is what is missing.
	import { resolveAppPath } from '#lib/app-path.ts';
	import type { MissingNumbers } from './missing-numbers.ts';

	let { missing, accountId }: { missing: MissingNumbers; accountId: string } = $props();
</script>

{#if missing.reconnect}
	<a
		href={resolveAppPath(`/settings?tab=channels&account_id=${encodeURIComponent(accountId)}`)}
		class="rounded-sm font-medium text-foreground underline decoration-muted-foreground/50 underline-offset-4 hover:decoration-current focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
		>{missing.text}</a
	>
{:else}{missing.text}{/if}
