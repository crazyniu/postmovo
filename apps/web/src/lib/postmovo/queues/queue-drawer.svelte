<script lang="ts">
	// One account's queue: whether it runs, its weekly goal and time zone, and
	// the times its posts go out at.
	import { createQuery } from '@tanstack/svelte-query';
	import { Badge } from '@openpost/ui/components/badge';
	import { Button } from '@openpost/ui/components/button';
	import * as Drawer from '@openpost/ui/components/drawer';
	import type { SocialAccount } from '#lib/api/client.ts';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import TimezoneSelect from '#lib/components/timezone-select.svelte';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { getPlatformName, socialAccountHandle, socialAccountName } from '#lib/utils.ts';
	import { channelSettingsQueryOptions, setChannelTimezone } from '../channels/api.ts';
	import QueuePauseConfirm from '../channels/queue-pause-confirm.svelte';
	import { resumeQueue } from '../channels/queue-pause.ts';
	import SettingRow from '../kit/setting-row.svelte';
	import SettingSection from '../kit/setting-section.svelte';
	import ChannelGoal from '../publish/channel-goal.svelte';
	import { queuePausesQueryOptions } from '../shell.ts';
	import PostingTimes from './posting-times.svelte';
	import { createSaving } from './saving.svelte.ts';

	let {
		open = $bindable(false),
		workspaceId,
		account
	}: { open?: boolean; workspaceId: string; account: SocialAccount } = $props();

	const canManage = $derived(workspaceCtx.currentWorkspace?.role === 'admin');
	const canEdit = $derived(workspaceCtx.currentWorkspace?.can_edit === true);
	const name = $derived(socialAccountName(account));
	const subtitle = $derived(
		[socialAccountHandle(account), getPlatformName(account.platform)].filter(Boolean).join(' · ')
	);

	const settings = createQuery(() => ({
		...channelSettingsQueryOptions(workspaceId, account.id),
		enabled: open
	}));
	const saving = createSaving();

	const pauses = createQuery(() => queuePausesQueryOptions(workspaceId));
	const pause = $derived(pauses.data?.find((item) => item.social_account_id === account.id));
	const since = $derived(
		pause
			? new Intl.DateTimeFormat(getLocaleTag(), { dateStyle: 'medium', timeStyle: 'short' }).format(
					new Date(pause.paused_at)
				)
			: ''
	);
	let pauseOpen = $state(false);
	let resuming = $state(false);
	async function resume() {
		resuming = true;
		try {
			await resumeQueue(workspaceId, account.id);
		} finally {
			resuming = false;
		}
	}
</script>

<Drawer.Root bind:open>
	<Drawer.Content size="wide" data-testid="queue-drawer">
		<Drawer.Header title={name} description={subtitle}>
			{#snippet picture()}
				<SocialAccountAvatar
					{name}
					platform={account.platform}
					avatarUrl={account.account_avatar_url}
					size="lg"
				/>
			{/snippet}
			{#snippet badge()}
				{#if pause}
					<Badge variant="secondary">{m.postmovo_queue_paused_chip()}</Badge>
				{:else if pauses.isSuccess}
					<Badge variant="success">{m.workflows_active()}</Badge>
				{/if}
			{/snippet}
			{#snippet actions()}
				{#if canEdit && pause}
					<Button disabled={resuming} onclick={() => void resume()}
						>{m.video_editor_queue_resume()}</Button
					>
				{:else if canEdit && pauses.isSuccess}
					<Button variant="outline" onclick={() => (pauseOpen = true)}
						>{m.video_editor_queue_pause()}</Button
					>
				{/if}
			{/snippet}
		</Drawer.Header>
		<Drawer.Body>
			{#if pause}
				<InlineNotice tone="info" message={m.postmovo_queue_paused_since({ time: since })} />
			{/if}
			<SettingSection title={m.compose_schedule()}>
				<SettingRow label={m.create_week_goal()}>
					<ChannelGoal
						{workspaceId}
						channel={account.id}
						timeZone={workspaceCtx.settings.timezone || 'UTC'}
						weekStartsOn={workspaceCtx.weekStartsOn}
						{canEdit}
					/>
				</SettingRow>
				<SettingRow
					label={m.common_timezone()}
					for="queue-timezone"
					description={m.postmovo_channel_timezone_hint()}
				>
					<div class="w-64 max-w-full">
						<TimezoneSelect
							id="queue-timezone"
							value={settings.data?.effective_timezone ?? 'UTC'}
							disabled={!canManage || saving.busy || !settings.data}
							onchange={(zone) =>
								void saving.run(
									() => setChannelTimezone(workspaceId, account.id, zone),
									m.postmovo_channel_timezone_saved()
								)}
						/>
					</div>
				</SettingRow>
			</SettingSection>
			<PostingTimes {workspaceId} channelId={account.id} {canManage} />
		</Drawer.Body>
	</Drawer.Content>
</Drawer.Root>

<QueuePauseConfirm bind:open={pauseOpen} {workspaceId} channelId={account.id} channelName={name} />
