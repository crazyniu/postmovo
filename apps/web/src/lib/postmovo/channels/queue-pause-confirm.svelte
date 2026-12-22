<script lang="ts">
	// PostMovo fork: asks before pausing a channel's queue and says how many
	// queued posts will wait. Shared by channel settings and Settings › Channels.
	import { createQuery } from '@tanstack/svelte-query';
	import { Button } from '@openpost/ui/components/button';
	import * as Dialog from '@openpost/ui/components/dialog';
	import { ProtectedIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import { channelQueueCountsQueryOptions } from '../shell.ts';
	import { pauseQueue } from './queue-pause.ts';

	let {
		open = $bindable(false),
		workspaceId,
		channelId,
		channelName
	}: { open?: boolean; workspaceId: string; channelId: string; channelName: string } = $props();

	const counts = createQuery(() => ({
		...channelQueueCountsQueryOptions(workspaceId),
		enabled: open && Boolean(workspaceId)
	}));
	const queued = $derived(
		counts.data?.find((item) => item.social_account_id === channelId)?.queued ?? 0
	);

	let busy = $state(false);
	async function confirm() {
		busy = true;
		try {
			if (await pauseQueue(workspaceId, channelId)) open = false;
		} finally {
			busy = false;
		}
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="sm:max-w-md">
		<Dialog.Header>
			<Dialog.Title>{m.postmovo_queue_pause_confirm_title({ channel: channelName })}</Dialog.Title>
			<Dialog.Description>
				{#if queued === 1}{m.postmovo_queue_pause_confirm_one()}{:else if queued > 1}{m.postmovo_queue_pause_confirm_count(
						{ count: queued }
					)}{/if}
				{m.postmovo_queue_pause_confirm_body()}
			</Dialog.Description>
		</Dialog.Header>
		<Dialog.Footer class="gap-2">
			<Button variant="outline" onclick={() => (open = false)}>{m.common_cancel()}</Button>
			<Button
				variant="focal"
				disabled={busy}
				data-testid="channel-queue-pause-confirm"
				onclick={() => void confirm()}
			>
				<ProtectedIcon icon="pause" class="size-4" />{m.video_editor_queue_pause()}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
