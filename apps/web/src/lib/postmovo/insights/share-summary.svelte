<script lang="ts">
	// Share the period's headline numbers as a post. The server's
	// text-card renderer draws the picture, as for every recipe visual; Create
	// post opens the composer with the text and the picture attached.
	import { Button } from '@openpost/ui/components/button';
	import * as Popover from '@openpost/ui/components/popover';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { isAbortError, toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import CheckMenu from '../kit/check-menu.svelte';
	import Segmented from '../segmented.svelte';
	import { renderShareCard, type ShareFormat } from './share-card.ts';
	import type { TextCardImage } from '#lib/text-cards.ts';
	import { showToast } from '#lib/toast.ts';
	import { openComposerWith } from '../templates/open-composer.ts';
	import { shareSummaryText, type ShareLine } from './insights.ts';

	let {
		accountId,
		heading,
		lines,
		canEdit
	}: {
		/** The channel whose name and photo the picture carries. */
		accountId: string;
		heading: string;
		lines: ShareLine[];
		canEdit: boolean;
	} = $props();

	const known = $derived(lines.filter((line) => line.value !== ''));
	let format = $state<ShareFormat>('square');
	let chosen = $state.raw<string[]>([]);
	const shown = $derived(
		chosen.length ? known.filter((line) => chosen.includes(line.label)) : known
	);
	const text = $derived(shareSummaryText(heading, shown));
	const formats = [
		{ value: 'square', label: m.media_square() },
		{ value: 'portrait', label: m.common_portrait() },
		{ value: 'story', label: m.postmovo_format_story() }
	] as const;
	let open = $state(false);
	let image = $state.raw<TextCardImage | null>(null);
	let error = $state('');
	let starting = $state(false);
	let controller: AbortController | undefined;

	async function render() {
		controller?.abort();
		const current = new AbortController();
		controller = current;
		image = null;
		error = '';
		try {
			const rendered = await renderShareCard(accountId, text, format, current.signal);
			if (!current.signal.aborted) image = rendered;
		} catch (cause) {
			if (!isAbortError(cause))
				error = toUserMessage(cause, m.postmovo_insights_share_image_failed());
		}
	}
	function openChange(next: boolean) {
		open = next;
		if (next) void render();
		else controller?.abort();
	}
	async function createPost() {
		if (!image || starting) return;
		starting = true;
		try {
			const blob = await (await fetch(image.data_url)).blob();
			const file = new File([blob], 'postmovo-insights.jpg', { type: blob.type || 'image/jpeg' });
			open = false;
			await openComposerWith(text, [{ file, alt: text }]);
		} catch (cause) {
			showToast(toUserMessage(cause, m.postmovo_insights_share_failed()), 'error');
		} finally {
			starting = false;
		}
	}
</script>

{#if accountId && lines.length > 0}
	<Popover.Root {open} onOpenChange={openChange}>
		<Popover.Trigger>
			{#snippet child({ props })}
				<Button
					{...props}
					variant="outline"
					title={m.postmovo_insights_share()}
					data-testid="insights-share"
				>
					<ThemeIcon role="share" class="size-4" />{m.preview_share()}
				</Button>
			{/snippet}
		</Popover.Trigger>
		<Popover.Content
			align="end"
			class="w-96 max-w-[calc(100vw-2rem)]"
			data-testid="insights-share-popover"
		>
			<h3 class="font-semibold">{m.postmovo_insights_share()}</h3>
			<p class="text-sm text-muted-foreground">{m.postmovo_insights_share_hint()}</p>
			<div class="mt-3 flex flex-wrap items-center gap-2">
				<Segmented
					label={m.video_editor_format()}
					options={formats}
					value={format}
					onchange={(next) => {
						format = next;
						void render();
					}}
				/>
				<CheckMenu
					label={m.postmovo_insights_share_numbers()}
					all={m.postmovo_insights_share_all_numbers()}
					options={known.map(({ label }) => ({ value: label, label }))}
					{chosen}
					onchange={(next) => {
						chosen = next;
						void render();
					}}
					testId="insights-share-numbers"
				/>
			</div>
			<div
				class="mt-3 grid aspect-square place-items-center overflow-hidden rounded-md border bg-muted"
			>
				{#if image}
					<img src={image.data_url} alt={text} class="size-full object-contain" />
				{:else if error}
					<p class="p-4 text-center text-sm text-destructive">{error}</p>
				{:else}
					<span class="text-sm text-muted-foreground">{m.common_loading()}</span>
				{/if}
			</div>
			<div class="mt-3 flex justify-end gap-2">
				{#if error}
					<Button variant="ghost" onclick={() => void render()}>{m.common_retry()}</Button>
				{/if}
				<Button
					variant="ghost"
					href={image?.data_url}
					download="postmovo-insights.jpg"
					disabled={!image}
				>
					<ThemeIcon role="download" class="size-4" />{m.common_download()}
				</Button>
				{#if canEdit}
					<Button disabled={!image || starting} onclick={() => void createPost()}>
						<ThemeIcon role="add" class="size-4" />{m.common_create_post()}
					</Button>
				{/if}
			</div>
		</Popover.Content>
	</Popover.Root>
{/if}
