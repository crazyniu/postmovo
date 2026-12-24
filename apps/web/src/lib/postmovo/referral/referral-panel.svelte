<script lang="ts">
	// Settings › Refer a friend: the person's sign-up link to copy or post, how
	// many accounts joined through it, and how that works.
	import { createQuery } from '@tanstack/svelte-query';
	import { Button } from '@openpost/ui/components/button';
	import { client } from '#lib/api/client.ts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { apiProblem, toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { openComposerDialog } from '#lib/postmovo/composer/composer-modal.ts';
	import { refreshPublishViews } from '#lib/postmovo/publish/api.ts';
	import { queryTransportRequest } from '#lib/query/transport.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { showToast } from '#lib/toast.ts';
	import CopyLine from '../kit/copy-line.svelte';
	import SettingRow from '../kit/setting-row.svelte';
	import SettingSection from '../kit/setting-section.svelte';
	import { referralLink } from './referral.ts';

	const workspaceId = $derived(workspaceCtx.currentWorkspace?.id ?? '');
	const canEdit = $derived(workspaceCtx.currentWorkspace?.can_edit === true);

	const referralQuery = createQuery(() => ({
		queryKey: ['postmovo', 'referral'],
		staleTime: 30_000,
		queryFn: async ({ signal }) => {
			const result = await queryTransportRequest(signal, (requestSignal) =>
				client.GET('/referrals', { signal: requestSignal })
			);
			if (result.error !== undefined) throw apiProblem(result);
			return result.data;
		}
	}));
	const link = $derived(
		referralQuery.data
			? referralLink(
					globalThis.location?.origin ?? 'https://app.postmovo.com',
					referralQuery.data.code
				)
			: ''
	);
	const loadError = $derived(
		referralQuery.error ? toUserMessage(referralQuery.error, m.postmovo_refer_load_failed()) : ''
	);
	const steps = [
		{ title: m.postmovo_refer_step_share, body: m.postmovo_refer_step_share_body },
		{ title: m.postmovo_refer_step_join, body: m.postmovo_refer_step_join_body },
		{ title: m.postmovo_refer_step_count, body: m.postmovo_refer_step_count_body }
	];

	// A draft with the link, opened in the post editor.
	let sharing = $state(false);
	async function share() {
		if (sharing || !link || !workspaceId) return;
		sharing = true;
		try {
			const result = await client.POST('/publications', {
				body: {
					workspace_id: workspaceId,
					title: '',
					content_profile: '',
					source_text: m.postmovo_refer_post_text({ link })
				}
			});
			if (result.error !== undefined) throw apiProblem(result);
			refreshPublishViews(workspaceId);
			await openComposerDialog(
				resolveAppPath(`/publications/${encodeURIComponent(result.data.id)}`)
			);
		} catch (cause) {
			showToast(toUserMessage(cause, m.postmovo_refer_share_failed()), 'error');
		} finally {
			sharing = false;
		}
	}
</script>

<SettingSection
	title={m.postmovo_settings_refer()}
	description={m.postmovo_refer_intro()}
	testId="referral-panel"
>
	{#if loadError}
		<SettingRow label={loadError}>
			<Button variant="outline" onclick={() => void referralQuery.refetch()}
				>{m.common_retry()}</Button
			>
		</SettingRow>
	{:else}
		<SettingRow label={m.postmovo_refer_link_title()}>
			{#if canEdit}
				<Button
					variant="outline"
					disabled={!link || sharing}
					onclick={share}
					data-testid="referral-share">{m.postmovo_refer_share_post()}</Button
				>
			{/if}
			{#snippet below()}
				<CopyLine value={link} label={m.postmovo_refer_link_title()} testId="referral-link" />
			{/snippet}
		</SettingRow>
		<SettingRow label={m.postmovo_refer_joined()}>
			<span class="font-medium tabular-nums" data-testid="referral-joined"
				>{referralQuery.data?.joined ?? '–'}</span
			>
		</SettingRow>
	{/if}
</SettingSection>

<SettingSection title={m.postmovo_refer_how()}>
	{#each steps as step, index (index)}
		<SettingRow label={step.title()} description={step.body()}>
			{#snippet lead()}
				<span class="w-5 text-center font-medium text-muted-foreground tabular-nums"
					>{index + 1}</span
				>
			{/snippet}
		</SettingRow>
	{/each}
</SettingSection>
