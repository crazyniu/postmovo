<script lang="ts">
	// A file's details: its picture, its alt text, what is known about it, its
	// tags and where it is used. The arrow keys step through the list.
	import { untrack } from 'svelte';
	import { Button } from '@openpost/ui/components/button';
	import * as Drawer from '@openpost/ui/components/drawer';
	import { Input } from '@openpost/ui/components/input';
	import { Panel, PanelRow } from '@openpost/ui/components/panel';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import GridAltEditor from '#lib/components/grid-alt-editor.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import MediaTagPicker from '#lib/components/media-tag-picker.svelte';
	import {
		canDeleteMedia,
		formatSize,
		isAudio,
		isVideo,
		mediaSourceLabel,
		type MediaItem
	} from '#lib/media-presentation.ts';
	import type { MediaTag } from '#lib/media-tags.ts';
	import { getAuthenticatedMediaURL } from '#lib/media-url.ts';
	import { m } from '#lib/paraglide/messages.js';
	import ActionButtons from '../kit/action-buttons.svelte';
	import type { MoreAction } from '../kit/actions.ts';
	import type { MediaActions } from './media-actions.svelte.ts';
	import MediaPicture from './media-picture.svelte';
	import MediaUsage from './media-usage.svelte';
	import { fileName, length, pixels, problemOf, progressOf } from './media-words.ts';

	let {
		media,
		workspaceId,
		commands,
		actions,
		tags,
		canEdit,
		blocked,
		timeZone,
		formatDate,
		place,
		onclose,
		onprevious,
		onnext,
		onreplace,
		ondelete
	}: {
		/** The open file, or nothing while the drawer is closed. */
		media: MediaItem | null;
		workspaceId: string;
		commands: MediaActions;
		/** What the file's own menu offers; the drawer has its own places for some. */
		actions: (media: MediaItem) => readonly MoreAction[];
		tags: readonly MediaTag[];
		canEdit: boolean;
		/** The file was to be deleted, but something uses it. */
		blocked: boolean;
		timeZone: string;
		formatDate: (value: string) => string;
		/** Where the file stands in the list, such as "3 of 40". */
		place: string;
		onclose: () => void;
		onprevious?: (() => void) | undefined;
		onnext?: (() => void) | undefined;
		onreplace: (media: MediaItem, file: File) => void;
		ondelete: (media: MediaItem) => void;
	} = $props();

	// Stays while the drawer slides away.
	let last = $state.raw<MediaItem | null>(null);
	$effect(() => {
		if (media) last = media;
	});
	const shown = $derived(media ?? last);
	const trashed = $derived(Boolean(shown?.trashed_at));
	const changeable = $derived(canEdit && !trashed);

	// The id alone: a fresh copy of the same file must not discard what is typed.
	const shownId = $derived(shown?.id);
	let altText = $derived.by(() => {
		void shownId;
		return untrack(() => shown?.alt_text ?? '');
	});
	let altSaving = $state(false);
	async function saveAlt() {
		if (!shown || altSaving) return;
		altSaving = true;
		try {
			await commands.saveAlt(shown, altText);
		} finally {
			altSaving = false;
		}
	}
	/** Leaving a file keeps an alt text that was typed but not saved. */
	function leave(go: () => void) {
		if (changeable && altText.trim() !== (shown?.alt_text ?? '').trim()) void saveAlt();
		go();
	}

	let fileInput = $state<HTMLInputElement | null>(null);
	function chosen() {
		const file = fileInput?.files?.[0];
		if (fileInput) fileInput.value = '';
		if (file && shown) onreplace(shown, file);
	}
	const headActions = $derived.by((): MoreAction[] => {
		if (!shown || trashed) return [];
		const own = actions(shown).filter(
			({ id, destructive }) => !destructive && id !== 'details' && id !== 'use'
		);
		if (!changeable) return own;
		const replace: MoreAction = {
			id: 'replace',
			label: m.media_replace_file(),
			icon: 'swap',
			run: () => fileInput?.click(),
			...(!canDeleteMedia(shown) && { reason: m.media_delete_blocked() })
		};
		return [...own, replace];
	});

	const wordOfFormat = (item: MediaItem) => {
		// FFmpeg names MP4 and QuickTime by one family; the file's own type is clearer.
		const type = item.mime_type.split('/')[1]?.toLowerCase();
		const container =
			item.container_format === 'mov' && type === 'mp4' ? 'mp4' : item.container_format;
		return [container, item.video_codec, item.audio_codec].filter(Boolean).join(' · ');
	};

	function step(event: KeyboardEvent) {
		if (event.defaultPrevented || event.altKey || event.metaKey || event.ctrlKey) return;
		if (event.key !== 'ArrowLeft' && event.key !== 'ArrowRight') return;
		const target = event.target instanceof Element ? event.target : null;
		if (target?.closest('input, textarea, [role="listbox"], [role="menu"], video, audio')) return;
		const go = event.key === 'ArrowRight' ? onnext : onprevious;
		if (!go) return;
		event.preventDefault();
		leave(go);
	}
	let content = $state<HTMLElement | null>(null);
</script>

{#snippet turn(label: string, icon: 'chevron-left' | 'chevron-right', go?: () => void)}
	<!-- At either end the button keeps the focus, so the keyboard can turn back. -->
	<Button
		variant="ghost"
		size="icon-xs"
		class={go ? undefined : 'opacity-40'}
		aria-label={label}
		title={label}
		aria-disabled={!go}
		onclick={() => go && leave(go)}><ThemeIcon role={icon} class="size-4" /></Button
	>
{/snippet}
{#snippet tools()}
	{#if place}<span class="text-muted-foreground tabular-nums">{place}</span>{/if}
	{#if onprevious || onnext}
		{@render turn(m.media_previous_item(), 'chevron-left', onprevious)}
		{@render turn(m.media_next_item(), 'chevron-right', onnext)}
	{/if}
{/snippet}
{#snippet buttons()}<ActionButtons actions={headActions} />{/snippet}

<Drawer.Root bind:open={() => Boolean(media), (open) => !open && leave(onclose)}>
	<Drawer.Content
		bind:ref={content}
		size="wide"
		class="outline-none"
		onOpenAutoFocus={(event) => {
			event.preventDefault();
			content?.focus();
		}}
		onkeydown={step}
		data-testid="media-drawer"
	>
		<Drawer.Header
			title={shown ? fileName(shown) : m.media_details()}
			{tools}
			actions={headActions.length ? buttons : undefined}
		/>
		{#if shown}
			{@const file = shown}
			{@const problem = problemOf(file)}
			{@const progress = progressOf(file)}
			{#key file.id}
				<Drawer.Body>
					{#if blocked}<InlineNotice tone="info" message={m.media_delete_blocked()} />{/if}
					{#if problem}
						<InlineNotice tone="error" message={problem}>
							{#snippet actions()}
								{#if changeable && isVideo(file.mime_type)}
									<Button variant="outline" onclick={() => void commands.retryAnalysis(file)}
										>{m.common_retry()}</Button
									>
								{/if}
							{/snippet}
						</InlineNotice>
					{/if}
					<div data-slot="media-stage">
						{#if !trashed && isVideo(file.mime_type)}
							<!-- svelte-ignore a11y_media_has_caption -->
							<video src={getAuthenticatedMediaURL(file.url)} controls playsinline></video>
						{:else if !trashed && isAudio(file.mime_type)}
							<audio src={getAuthenticatedMediaURL(file.url)} controls></audio>
						{:else if trashed}
							<MediaPicture media={file} class="" />
						{:else}
							<img src={getAuthenticatedMediaURL(file.url)} alt={file.alt_text || fileName(file)} />
						{/if}
					</div>
					{#if !trashed}
						<GridAltEditor
							mediaId={file.id}
							value={altText}
							savedValue={file.alt_text}
							saving={altSaving}
							{canEdit}
							onChange={(next) => (altText = next)}
							onCommit={saveAlt}
						/>
					{/if}
					<Panel title={m.common_details()}>
						<PanelRow icon="file" label={m.media_type()}>{file.mime_type}</PanelRow>
						<PanelRow icon="storage" label={m.media_sort_size()}>{formatSize(file.size)}</PanelRow>
						{#if pixels(file)}
							<PanelRow icon="layout" label={m.common_dimensions()}>{pixels(file)}</PanelRow>
						{/if}
						{#if length(file)}
							<PanelRow icon="time" label={m.common_duration()}>{length(file)}</PanelRow>
						{/if}
						{#if isVideo(file.mime_type) && wordOfFormat(file)}
							<PanelRow icon="video" label={m.media_video_format()}>{wordOfFormat(file)}</PanelRow>
						{/if}
						<PanelRow icon="upload" label={m.media_source()}
							>{mediaSourceLabel(file.source)}</PanelRow
						>
						<PanelRow icon="calendar" label={m.media_created()}
							>{formatDate(file.created_at)}</PanelRow
						>
						{#if progress !== null}
							<PanelRow icon="refresh" label={m.common_status()}
								>{m.media_video_processing({ percent: progress })}</PanelRow
							>
						{/if}
						<PanelRow icon="tag" label={m.common_tags()}>
							<span class="flex flex-wrap items-center gap-1.5">
								{#each tags.filter((tag) => file.tags.includes(tag.id)) as tag (tag.id)}
									<span class="rounded-full border px-2 py-0.5 text-xs"><bdi>{tag.name}</bdi></span>
								{:else}
									{#if !changeable}–{/if}
								{/each}
								{#if changeable}
									<MediaTagPicker
										tags={[...tags]}
										selectedIds={file.tags}
										canEdit
										onToggle={(tagId, on) => commands.setTag([file.id], tagId, on)}
										onCreate={(name) => commands.createTag(name, [file.id])}
									/>
								{/if}
							</span>
						</PanelRow>
					</Panel>
					{#if !trashed}<MediaUsage {workspaceId} mediaId={file.id} {timeZone} />{/if}
				</Drawer.Body>
			{/key}
			{#if canEdit}
				<Drawer.Footer>
					{#if trashed}
						<ActionButtons actions={actions(file)} />
					{:else}
						<Button
							variant="outline"
							class="me-auto text-destructive"
							onclick={() => ondelete(file)}>{m.common_delete()}</Button
						>
						<Button variant="focal" onclick={() => commands.useInPost([file.id])}
							>{m.media_use_in_post()}</Button
						>
					{/if}
				</Drawer.Footer>
			{/if}
			{#if changeable}
				<Input
					bind:ref={fileInput}
					type="file"
					class="sr-only"
					tabindex={-1}
					aria-hidden="true"
					accept="{file.mime_type.split('/')[0]}/*"
					onchange={chosen}
				/>
			{/if}
		{/if}
	</Drawer.Content>
</Drawer.Root>
