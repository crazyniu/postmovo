<script lang="ts">
	import { onDestroy } from 'svelte';
	import { createPreviewModel, normalizePreviewPlatform } from '@openpost/social-preview';
	import type { SocialAccount } from '#lib/api/client.ts';
	import type { PublicationPostOption } from '#lib/post-builder/client.ts';
	import { getAuthenticatedMediaByID } from '#lib/media-url.ts';
	import { socialAccountName } from '#lib/utils.ts';
	import ComposerPreview from '#lib/components/composer-preview.svelte';
	import { Button } from '@openpost/ui/components/button';
	import { Textarea } from '@openpost/ui/components/textarea';
	import { m } from '#lib/paraglide/messages.js';
	import { serverWords } from '#lib/postmovo/server-words.ts';
	import { openPreviewWindow, type PreviewWindowSession } from '#lib/preview-window.ts';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	let {
		option,
		account,
		sources = [],
		busy = false,
		prominent = true,
		onUse,
		onChange
	}: {
		option: PublicationPostOption;
		account?: SocialAccount;
		sources?: NonNullable<import('#lib/post-builder/client.ts').PublicationBuildResult['sources']>;
		busy?: boolean;
		/** Fill the use action only when it is the one choice on screen. */
		prominent?: boolean;
		onUse: (option: PublicationPostOption) => void;
		onChange: (option: PublicationPostOption) => void;
	} = $props();
	let fullPreview = $state.raw<PreviewWindowSession | null>(null);
	let editing = $state(false);
	const plan = $derived(
		option.destinations.find((destination) => destination.account_id === account?.id)
	);
	const source = $derived(sources.find((item) => item.id === plan?.media.source_ref));
	const model = $derived(
		createPreviewModel({
			platform: normalizePreviewPlatform(account?.platform ?? ''),
			identity: {
				displayName: account ? socialAccountName(account) : '',
				handle: account?.account_username ?? '',
				avatarUrl: account?.account_avatar_url
			},
			format: plan && plan.segments.length > 1 ? 'thread' : 'post',
			segments: (plan?.segments ?? []).map((segment, i) => ({
				id: `${option.id}-${i}`,
				text: segment.body,
				media:
					i === 0 &&
					plan?.media.treatment === 'use_source' &&
					plan.media.source_ref?.startsWith('media:')
						? [
								{
									id: plan.media.source_ref,
									kind: source?.mime_type?.startsWith('video/')
										? 'video'
										: source?.mime_type?.startsWith('audio/')
											? 'document'
											: source?.mime_type?.startsWith('image/')
												? 'image'
												: 'document',
									src: getAuthenticatedMediaByID(plan.media.source_ref.slice(6))
								}
							]
						: []
			}))
		})
	);
	$effect(() => {
		fullPreview?.update(model);
	});
	onDestroy(() => {
		fullPreview?.close();
	});

	function changeBody(index: number, body: string) {
		if (!plan) return;
		const next = structuredClone($state.snapshot(option));
		const destination = next.destinations.find((item) => item.account_id === plan.account_id);
		if (destination) destination.segments[index].body = body;
		onChange(next);
	}
</script>

<article
	class="min-w-0 space-y-3 rounded-xl border border-border bg-card p-3 sm:p-4"
	data-testid="ideate-option"
>
	<header class="flex min-w-0 items-center justify-between gap-2">
		<h2 class="min-w-0 text-sm font-medium">{option.label}</h2>
		<Button
			variant="ghost"
			size="icon"
			onclick={() => (editing = !editing)}
			aria-label={m.ideate_edit_text()}
			aria-pressed={editing}
			disabled={busy}><ThemeIcon role="edit" class="size-4" /></Button
		>
	</header>
	{#if plan}
		<ComposerPreview {model} />
		{#if plan.media.treatment === 'attach_image' || plan.media.treatment === 'attach_video'}
			<div class="rounded-lg border border-dashed p-3 text-sm">
				<p class="font-medium">
					{plan.media.treatment === 'attach_video'
						? m.ideate_video_needed()
						: m.ideate_image_needed()}
				</p>
				<p class="mt-1 text-muted-foreground">{plan.media.brief}</p>
				<p class="mt-2 text-xs text-muted-foreground">{m.ideate_attach_later()}</p>
			</div>
		{/if}
		{#if editing}<div class="grid gap-2">
				{#each plan.segments as segment, i (i)}<label class="grid gap-1 text-xs font-medium"
						>{m.common_post_text()}<Textarea
							value={segment.body}
							rows={4}
							oninput={(event) => changeBody(i, event.currentTarget.value)}
							disabled={busy}
						/></label
					>{/each}
			</div>{/if}
	{:else}<p class="text-sm text-muted-foreground">
			{serverWords(
				option.skipped?.find((destination) => destination.account_id === account?.id)?.reason ?? ''
			) || m.ideate_destination_skipped()}
		</p>{/if}
	{#if (option.skipped ?? []).length > 0}<p class="text-xs text-muted-foreground">
			{m.ideate_skipped_count({ count: option.skipped!.length })}
		</p>{/if}
	<div class="flex flex-wrap items-center gap-1">
		{#if plan}<Button
				variant="ghost"
				size="sm"
				class="px-1"
				onclick={() => {
					if (account) {
						fullPreview?.close();
						fullPreview = openPreviewWindow(account.id, model);
					}
				}}>{m.compose_full_preview()}</Button
			>
		{/if}
		<Button
			size="sm"
			variant={prominent ? 'default' : 'outline'}
			class="ms-auto px-2"
			onclick={() => onUse(option)}
			disabled={busy}>{m.ideate_use_post()}</Button
		>
	</div>
</article>
