<script lang="ts">
	// What can be done with the thing a drawer shows, at the head of the drawer.
	import { Button } from '@openpost/ui/components/button';
	import type { MoreAction } from './actions.ts';

	let { actions }: { actions: readonly MoreAction[] } = $props();
</script>

{#each actions as action (action.id)}
	<Button
		variant="outline"
		class={action.destructive ? 'text-destructive' : undefined}
		disabled={Boolean(action.reason)}
		title={action.reason}
		onclick={action.run}>{action.label}</Button
	>
{/each}
