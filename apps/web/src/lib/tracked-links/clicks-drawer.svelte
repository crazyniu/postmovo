<script lang="ts">
	// How often the workspace's links were opened, all of them together.
	import { createQuery } from '@tanstack/svelte-query';
	import * as Drawer from '@openpost/ui/components/drawer';
	import { m } from '#lib/paraglide/messages.js';
	import { linkReportQuery } from '#lib/query/tracked-links.ts';
	import ClickReport from './click-report.svelte';

	let {
		open = $bindable(false),
		workspaceId,
		onlink
	}: { open?: boolean; workspaceId: string; onlink: (id: string) => void } = $props();

	let days = $state(30);
	const query = createQuery(() => ({
		...linkReportQuery(workspaceId, { days }),
		enabled: open && Boolean(workspaceId)
	}));
</script>

<Drawer.Root bind:open>
	<Drawer.Content size="wide" data-testid="clicks-drawer">
		<Drawer.Header title={m.common_clicks()} />
		<Drawer.Body>
			<ClickReport
				report={query.data}
				{days}
				ondays={(value) => (days = value)}
				error={query.isError ? query.error : undefined}
				onretry={() => void query.refetch()}
				filename="links"
				{onlink}
			/>
		</Drawer.Body>
	</Drawer.Content>
</Drawer.Root>
