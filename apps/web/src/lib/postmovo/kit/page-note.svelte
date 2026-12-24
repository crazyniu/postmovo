<script lang="ts">
	// One quiet line above a list.
	import { ProtectedIcon } from '@openpost/ui/themes/icons/index';
	import type { Snippet } from 'svelte';

	let { children, testId }: { children: Snippet; testId?: string } = $props();
</script>

<p data-slot="page-note" data-testid={testId}>
	<ProtectedIcon icon="info" class="size-4 shrink-0" />{@render children()}
</p>
