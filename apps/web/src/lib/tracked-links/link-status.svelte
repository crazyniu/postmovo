<script lang="ts">
	import { Badge } from '@openpost/ui/components/badge';
	import { m } from '#lib/paraglide/messages.js';
	import type { TrackedLink } from '#lib/query/tracked-links.ts';
	import { linkStateLabel } from './format.ts';

	let { link }: { link: TrackedLink } = $props();

	const stopped = $derived(linkStateLabel(link));
</script>

{#if stopped}
	<Badge variant={link.status === 'paused' ? 'warning' : 'secondary'}>{stopped}</Badge>
{:else}
	<Badge variant="success">{m.workflows_active()}</Badge>
{/if}
