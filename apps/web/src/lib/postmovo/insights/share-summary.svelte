<script lang="ts">
	// PostMovo fork: share the period's headline numbers as a post. The server's
	// text-card renderer draws the picture, as for every recipe visual; Create
	// post opens the composer with the text and the picture attached.
	import { Button } from '@openpost/ui/components/button';
	import * as Popover from '@openpost/ui/components/popover';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { isAbortError, toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { renderTextCardPreview } from '#lib/text-card-renderer.ts';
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

	const text = $derived(shareSummaryText(heading, lines));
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
			const [first] = await renderTextCardPreview(
				{ social_account_id: accountId, text },
				current.signal
			);
			if (!current.signal.aborted) image = first ?? null;
		} catch (cause) {
			if (!isAbortError(cause)) error = toUserMessage(cause, m.text_card_preview_failed());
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
					size="icon-sm"
					class="size-11 md:size-8"
					aria-label={m.postmovo_insights_share()}
					title={m.postmovo_insights_share()}
					data-testid="insights-share"
				>
					<ThemeIcon role="share" class="size-4" />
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
					<Button variant="ghost" size="sm" onclick={() => void render()}>{m.common_retry()}</Button
					>
				{/if}
				<Button
					variant="ghost"
					size="sm"
					href={image?.data_url}
					download="postmovo-insights.jpg"
					disabled={!image}
				>
					<ThemeIcon role="download" class="size-4" />{m.common_download()}
				</Button>
				{#if canEdit}
					<Button
						variant="focal"
						size="sm"
						disabled={!image || starting}
						onclick={() => void createPost()}
					>
						<ThemeIcon role="add" class="size-4" />{m.common_create_post()}
					</Button>
				{/if}
			</div>
		</Popover.Content>
	</Popover.Root>
{/if}
