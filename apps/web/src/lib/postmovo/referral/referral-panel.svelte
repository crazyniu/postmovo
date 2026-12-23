<script lang="ts">
	// PostMovo fork: Settings › Refer a Friend, after Buffer's page without a
	// reward: the person's sign-up link to copy or post, how many accounts
	// joined through it, and the three steps.
	import { createQuery } from '@tanstack/svelte-query';
	import { Button } from '@openpost/ui/components/button';
	import { Input } from '@openpost/ui/components/input';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { client } from '#lib/api/client.ts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { writeClipboardText } from '#lib/clipboard.ts';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { apiProblem, toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { openComposerDialog } from '#lib/postmovo/composer/composer-modal.ts';
	import { refreshPublishViews } from '#lib/postmovo/publish/api.ts';
	import { queryTransportRequest } from '#lib/query/transport.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { showToast } from '#lib/toast.ts';
	import { referralLink } from './referral.ts';
	import SettingsHeading from '../settings/settings-heading.svelte';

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

	async function copy() {
		try {
			await writeClipboardText(link);
			showToast(m.common_copied(), 'success');
		} catch {
			showToast(m.postmovo_integrations_copy_failed(), 'error');
		}
	}

	// Buffer's Share Now: a draft with the link, opened in the post dialog.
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

<SettingsHeading intro={m.postmovo_refer_intro()} />

<div class="flex flex-col gap-6" data-testid="referral-panel">
	<section class="rounded-xl border p-4 sm:p-5" aria-labelledby="referral-link">
		<h2 id="referral-link" class="text-base font-semibold">{m.postmovo_refer_link_title()}</h2>
		{#if loadError}
			<InlineNotice tone="error" message={loadError} class="mt-3" />
		{:else}
			<div class="mt-3 flex flex-col gap-2 sm:flex-row">
				<Input
					readonly
					value={link}
					aria-labelledby="referral-link"
					class="min-w-0 flex-1 font-mono text-sm"
					onfocus={(event) => event.currentTarget.select()}
					data-testid="referral-link"
				/>
				<Button disabled={!link} onclick={copy} data-testid="referral-copy"
					><ThemeIcon role="copy" class="size-4" />{m.common_copy_link()}</Button
				>
				{#if canEdit}
					<Button
						variant="outline"
						disabled={!link || sharing}
						onclick={share}
						data-testid="referral-share">{m.postmovo_refer_share_post()}</Button
					>
				{/if}
			</div>
		{/if}
	</section>

	<dl class="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-5">
		<div class="rounded-xl bg-muted/60 px-4 py-3">
			<dt class="text-sm text-muted-foreground">{m.postmovo_refer_joined()}</dt>
			<dd class="mt-0.5 text-2xl font-semibold tabular-nums" data-testid="referral-joined">
				{referralQuery.data?.joined ?? '–'}
			</dd>
		</div>
	</dl>

	<section aria-labelledby="referral-how">
		<h2 id="referral-how" class="mb-3 text-base font-semibold">{m.postmovo_refer_how()}</h2>
		<ol class="grid gap-3 sm:grid-cols-3">
			{#each steps as step, index (index)}
				<li class="flex gap-3 rounded-xl border p-4">
					<span
						class="flex size-7 shrink-0 items-center justify-center rounded-full bg-primary/10 text-sm font-semibold text-primary tabular-nums"
						aria-hidden="true">{index + 1}</span
					>
					<div class="min-w-0">
						<h3 class="text-sm font-semibold">{step.title()}</h3>
						<p class="mt-0.5 text-sm text-muted-foreground">{step.body()}</p>
					</div>
				</li>
			{/each}
		</ol>
	</section>
</div>
