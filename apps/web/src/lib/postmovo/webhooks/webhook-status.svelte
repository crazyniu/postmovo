<script lang="ts">
	import { Badge } from '@openpost/ui/components/badge';
	import { m } from '#lib/paraglide/messages.js';
	import type { Webhook } from './api.ts';

	let { webhook }: { webhook: Webhook } = $props();
</script>

{#if !webhook.enabled}
	<Badge variant={webhook.paused_at ? 'destructive' : 'secondary'}>{m.workflows_paused()}</Badge>
{:else if webhook.failing}
	<Badge
		variant="destructive"
		title={webhook.consecutive_failures === 1
			? m.postmovo_webhooks_failures_one()
			: m.postmovo_webhooks_failures({ count: webhook.consecutive_failures })}
		>{m.postmovo_webhooks_failing()}</Badge
	>
{:else}
	<Badge variant="success">{m.workflows_active()}</Badge>
{/if}
