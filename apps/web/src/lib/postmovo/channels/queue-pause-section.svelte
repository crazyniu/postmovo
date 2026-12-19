<script lang="ts">
	// PostMovo fork: Buffer's Pause queue at the top of a channel's settings.
	import { createQuery } from '@tanstack/svelte-query';
	import { Button } from '@openpost/ui/components/button';
	import { ProtectedIcon } from '@openpost/ui/themes/icons/index';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { queuePausesQueryOptions } from '../shell.ts';
	import QueuePauseConfirm from './queue-pause-confirm.svelte';
	import { resumeQueue } from './queue-pause.ts';

	let {
		workspaceId,
		channelId,
		channelName,
		canEdit
	}: { workspaceId: string; channelId: string; channelName: string; canEdit: boolean } = $props();

	const pauses = createQuery(() => queuePausesQueryOptions(workspaceId));
	const pause = $derived(pauses.data?.find((item) => item.social_account_id === channelId));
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
			await action();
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

<QueuePauseConfirm bind:open={confirmOpen} {workspaceId} {channelId} {channelName} />
