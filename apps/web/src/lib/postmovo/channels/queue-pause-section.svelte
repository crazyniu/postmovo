<script lang="ts">
	// PostMovo fork: Buffer's Pause queue at the top of a channel's settings.
	import { createQuery } from '@tanstack/svelte-query';
	import { Button } from '@openpost/ui/components/button';
	import * as Dialog from '@openpost/ui/components/dialog';
	import { ProtectedIcon } from '@openpost/ui/themes/icons/index';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { channelQueueCountsQueryOptions, queuePausesQueryOptions } from '../shell.ts';
	import { pauseQueue, resumeQueue } from './queue-pause.ts';

	let {
		workspaceId,
		channelId,
		channelName,
		canEdit
	}: { workspaceId: string; channelId: string; channelName: string; canEdit: boolean } = $props();

	const pauses = createQuery(() => queuePausesQueryOptions(workspaceId));
	const counts = createQuery(() => ({
		...channelQueueCountsQueryOptions(workspaceId),
		enabled: Boolean(workspaceId)
	}));
	const pause = $derived(pauses.data?.find((item) => item.social_account_id === channelId));
	const queued = $derived(
		counts.data?.find((item) => item.social_account_id === channelId)?.queued ?? 0
	);
	const since = $derived(
		pause
			? new Intl.DateTimeFormat(getLocaleTag(), { dateStyle: 'medium', timeStyle: 'short' }).format(
					new Date(pause.paused_at)
				)
			: ''
	);

	let confirmOpen = $state(false);
	let busy = $state(false);

	async function run(action: () => Promise<boolean>) {
		busy = true;
		try {
			if (await action()) confirmOpen = false;
		} finally {
			busy = false;
		}
	}
</script>

<section
	class="flex flex-wrap items-center justify-between gap-3 border-b pb-6"
	aria-labelledby="channel-queue-pause"
	data-testid="channel-queue-pause"
>
	<div class="max-w-xl">
		<h2 id="channel-queue-pause" class="font-semibold">{m.video_editor_queue_pause()}</h2>
		<p class="text-sm text-muted-foreground">
			{pause ? m.postmovo_queue_paused_since({ time: since }) : m.postmovo_queue_pause_hint()}
		</p>
	</div>
	{#if canEdit && pauses.isSuccess}
		{#if pause}
			<Button
				variant="focal"
				disabled={busy}
				onclick={() => run(() => resumeQueue(workspaceId, channelId))}
			>
				<ProtectedIcon icon="play" class="size-4" />{m.video_editor_queue_resume()}
			</Button>
		{:else}
			<Button variant="outline" disabled={busy} onclick={() => (confirmOpen = true)}>
				<ProtectedIcon icon="pause" class="size-4" />{m.video_editor_queue_pause()}
			</Button>
		{/if}
	{/if}
</section>

<Dialog.Root bind:open={confirmOpen}>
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
			<Button variant="ghost" onclick={() => (confirmOpen = false)}>{m.common_cancel()}</Button>
			<Button
				variant="focal"
				disabled={busy}
				data-testid="channel-queue-pause-confirm"
				onclick={() => run(() => pauseQueue(workspaceId, channelId))}
			>
				<ProtectedIcon icon="pause" class="size-4" />{m.video_editor_queue_pause()}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
