<script lang="ts">
	// Writes one idea in a drawer. The title is the idea's note; only the body
	// (draft text) and media go into the post.
	import { untrack } from 'svelte';
	import { createQuery } from '@tanstack/svelte-query';
	import { mediaMetadataQueryOptions, type ScratchpadItem } from '@openpost/query-catalog';
	import { Button } from '@openpost/ui/components/button';
	import * as Drawer from '@openpost/ui/components/drawer';
	import { Input } from '@openpost/ui/components/input';
	import { Textarea } from '@openpost/ui/components/textarea';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { openComposerDialog } from '#lib/postmovo/composer/composer-modal.ts';
	import AppSelect from '#lib/components/app-select.svelte';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import FormField from '#lib/components/form-field.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import MediaThumbnail from '#lib/components/media-thumbnail.svelte';
	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { fileDialogTypes } from '#lib/media-input.ts';
	import { uploadMediaFile } from '#lib/media-upload-client.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { mediaQueryAPI } from '#lib/query/media.ts';
	import { editInput, postDraft, removeNote, saveNote } from '#lib/scratchpad/client.ts';
	import { showToast } from '#lib/toast.ts';
	import { getOptionalUnsavedChanges } from '#lib/unsaved-changes.svelte.ts';
	import FormSection from '../kit/form-section.svelte';
	import { setTags } from '../tags/api.ts';
	import TagChip from '../tags/tag-chip.svelte';
	import TagPicker from '../tags/tag-picker.svelte';
	import { tagsFor, type Tag } from '../tags/tags.ts';
	import { placeIdeas } from './api.ts';
	import { ideaSummary, unassigned, type BoardColumn } from './board.ts';

	let {
		open = $bindable(false),
		workspaceId,
		item,
		column,
		columns,
		tags,
		tagIds = []
	}: {
		open?: boolean;
		workspaceId: string;
		item?: ScratchpadItem;
		column: string;
		columns: readonly BoardColumn[];
		tags: readonly Tag[];
		tagIds?: readonly string[];
	} = $props();

	let title = $state('');
	let body = $state('');
	let mediaIds = $state<string[]>([]);
	let group = $state('');
	let chosenTags = $state<string[]>([]);
	let busy = $state(false);
	let uploading = $state(false);
	let failure = $state('');
	let confirmDelete = $state(false);
	let fileInput = $state<HTMLInputElement | null>(null);
	// What is saved already when a later step fails. Trying again goes on from
	// there instead of adding the idea or its post a second time.
	let stored: ScratchpadItem | undefined;
	let storedGroup = '';
	let storedTags: readonly string[] = [];
	let draftedPost = '';

	// Escape or a click beside the drawer asks before it drops what was written.
	const unsavedChanges = getOptionalUnsavedChanges();
	const form = $derived(formState(title, body, mediaIds, group, chosenTags));
	let filled = $state('');
	const dirty = $derived(open && (uploading || form !== filled));
	$effect(() => {
		unsavedChanges?.set('idea-editor', dirty, m.postmovo_ideas_unsaved());
		return () => unsavedChanges?.clear('idea-editor');
	});
	function formState(
		note: string,
		text: string,
		media: readonly string[],
		column: string,
		tagged: readonly string[]
	) {
		return JSON.stringify([note, text, media, column, [...tagged].sort()]);
	}
	async function requestClose() {
		if (busy) return;
		if (!dirty || !unsavedChanges || (await unsavedChanges.confirmDiscard())) open = false;
	}

	// Fill the form each time the drawer opens.
	let filledFor: string | undefined;
	$effect(() => {
		if (!open) {
			filledFor = undefined;
			return;
		}
		const key = item ? `${item.id}:${item.revision}` : `new:${column}`;
		if (filledFor === key) return;
		filledFor = key;
		// A one-block note splits into title and body; draft-only text stays the body.
		const summary = item?.text.trim() ? ideaSummary(item) : undefined;
		title = summary?.title ?? '';
		body = summary?.body ?? item?.draft_text ?? '';
		mediaIds = [...(item?.media_ids ?? [])];
		group = column;
		chosenTags = [...tagIds];
		filled = untrack(() => form);
		failure = '';
		stored = item;
		// A new idea starts in Unassigned, wherever the editor was opened from.
		storedGroup = item ? column : unassigned;
		storedTags = tagIds;
		draftedPost = '';
	});

	const media = createQuery(() => mediaMetadataQueryOptions(mediaQueryAPI, workspaceId, mediaIds));
	const groupOptions = $derived(
		columns.map((option) => ({ value: option.id, label: option.name }))
	);
	const empty = $derived(!title.trim() && !body.trim() && mediaIds.length === 0);
	const linked = $derived(item?.publication_id);

	async function store(): Promise<ScratchpadItem> {
		const fields = { text: title, draft_text: body, media_ids: mediaIds };
		const saved = await saveNote(
			stored ? { ...editInput(stored), ...fields } : { workspace_id: workspaceId, ...fields },
			stored?.id
		);
		stored = saved;
		if (group !== storedGroup) {
			const target = columns.find((option) => option.id === group);
			const rest = (target?.ideas ?? []).map((idea) => idea.id).filter((id) => id !== saved.id);
			await placeIdeas(workspaceId, group, group ? [...rest, saved.id] : [saved.id]);
			storedGroup = group;
		}
		if ([...chosenTags].sort().join() !== [...storedTags].sort().join()) {
			await setTags(workspaceId, 'idea', saved.id, chosenTags);
			storedTags = [...chosenTags];
		}
		return saved;
	}

	async function run(action: () => Promise<void>) {
		if (busy) return;
		busy = true;
		failure = '';
		try {
			await action();
		} catch (cause) {
			failure = toUserMessage(cause, m.scratchpad_failed());
		} finally {
			busy = false;
		}
	}

	function saveIdea() {
		void run(async () => {
			await store();
			open = false;
			showToast(m.postmovo_ideas_saved(), 'success');
		});
	}

	// The body becomes a linked draft; media follow through the composer link.
	function createPost() {
		void run(async () => {
			const saved = await store();
			const params = new URLSearchParams();
			if (saved.publication_id && saved.publication_id !== draftedPost) {
				open = false;
				await openComposerDialog(
					resolveAppPath(`/publications/${encodeURIComponent(saved.publication_id)}`)
				);
				return;
			}
			for (const id of saved.media_ids ?? []) params.append('media_id', id);
			if (!draftedPost && !saved.draft_text.trim()) {
				open = false;
				await openComposerDialog(resolveAppPath(`/?${params.toString()}`));
				return;
			}
			if (!draftedPost) {
				const drafted = await postDraft(saved);
				if (!drafted?.publication_id) throw new Error(m.scratchpad_failed());
				stored = drafted;
				draftedPost = drafted.publication_id;
			}
			const postId = draftedPost;
			// The new post keeps the idea's tags.
			if (chosenTags.length) await setTags(workspaceId, 'post', postId, chosenTags);
			open = false;
			const query = params.size ? `?${params.toString()}` : '';
			await openComposerDialog(
				resolveAppPath(`/publications/${encodeURIComponent(postId)}${query}`)
			);
		});
	}

	async function attach(files: FileList | null) {
		if (!files?.length) return;
		uploading = true;
		failure = '';
		try {
			for (const file of files) {
				const uploaded = await uploadMediaFile({ workspaceId, file, source: 'upload' });
				mediaIds = [...mediaIds, uploaded.id];
			}
		} catch (cause) {
			failure = toUserMessage(cause, m.scratchpad_failed());
		} finally {
			uploading = false;
			if (fileInput) fileInput.value = '';
		}
	}

	async function deleteIdea(): Promise<DestructiveActionOutcome> {
		if (!item) return { ok: false };
		try {
			await removeNote(stored ?? item);
			open = false;
			return { ok: true };
		} catch (cause) {
			return { ok: false, message: toUserMessage(cause, m.scratchpad_failed()) };
		}
	}
</script>

<Drawer.Root bind:open={() => open, (next) => (next ? (open = true) : void requestClose())}>
	<Drawer.Content data-testid="idea-editor">
		<Drawer.Header title={item ? m.postmovo_ideas_edit() : m.postmovo_ideas_new()} />
		<Drawer.Body>
			<FormField id="idea-title" label={m.workflows_sample_title()}>
				{#snippet children({ id })}
					<Input
						{id}
						bind:value={title}
						maxlength={50000}
						placeholder={m.postmovo_ideas_title_placeholder()}
					/>
				{/snippet}
			</FormField>
			<FormField id="idea-body" label={m.common_post_text()}>
				{#snippet children({ id })}
					<Textarea
						{id}
						rows={8}
						bind:value={body}
						maxlength={50000}
						placeholder={m.postmovo_ideas_body_placeholder()}
					/>
				{/snippet}
			</FormField>
			<FormSection label={m.common_media()}>
				<div data-slot="media-tiles">
					{#each media.data?.media ?? [] as asset (asset.id)}
						<div data-slot="media-tile">
							<div data-slot="media-tile-picture">
								<MediaThumbnail
									item={{ ...asset, url: asset.url ?? '', mime_type: asset.mime_type ?? '' }}
									class="size-full object-cover"
								/>
							</div>
							<button
								type="button"
								data-slot="media-tile-remove"
								aria-label={m.common_remove()}
								onclick={() => (mediaIds = mediaIds.filter((id) => id !== asset.id))}
								><ThemeIcon role="close" class="size-3.5" /></button
							>
						</div>
					{/each}
					<button
						type="button"
						data-slot="media-tile"
						data-add
						aria-label={m.scratchpad_attach()}
						title={m.scratchpad_attach()}
						disabled={uploading || busy}
						onclick={() => fileInput?.click()}
					>
						<span data-slot="media-tile-picture"
							><ThemeIcon role={uploading ? 'refresh' : 'image-add'} class="size-5" /></span
						>
					</button>
				</div>
				<Input
					bind:ref={fileInput}
					type="file"
					accept={fileDialogTypes(['image/*', 'video/*'])}
					multiple
					class="hidden"
					onchange={() => attach(fileInput?.files ?? null)}
				/>
			</FormSection>
			<FormSection label={m.common_tags()}>
				<div class="flex flex-wrap items-center gap-2">
					{#each tagsFor(chosenTags, tags) as tag (tag.id)}
						<span class="inline-flex items-center gap-0.5">
							<TagChip name={tag.name} color={tag.color} />
							<Button
								size="icon-xs"
								variant="ghost"
								aria-label={m.media_upload_remove({ name: tag.name })}
								onclick={() => (chosenTags = chosenTags.filter((id) => id !== tag.id))}
								><ThemeIcon role="close" class="size-3.5" /></Button
							>
						</span>
					{/each}
					<TagPicker
						{workspaceId}
						{tags}
						selected={chosenTags}
						onchange={(ids) => (chosenTags = ids)}
					/>
				</div>
			</FormSection>
			<FormField id="idea-group" label={m.image_editor_group()}>
				{#snippet children({ id })}
					<AppSelect
						{id}
						value={group}
						options={groupOptions}
						onValueChange={(value) => (group = value)}
					/>
				{/snippet}
			</FormField>
			{#if failure}<InlineNotice tone="error" message={failure} />{/if}
		</Drawer.Body>
		<Drawer.Footer>
			{#if item}
				<Button
					variant="outline"
					class="me-auto text-destructive"
					disabled={busy}
					onclick={() => (confirmDelete = true)}>{m.common_delete()}</Button
				>
			{/if}
			<Button variant="outline" disabled={busy || uploading || empty} onclick={saveIdea}
				>{m.postmovo_ideas_save()}</Button
			>
			<Button
				variant="focal"
				disabled={busy || uploading || (!body.trim() && mediaIds.length === 0 && !linked)}
				onclick={createPost}>{linked ? m.common_open_post() : m.common_create_post()}</Button
			>
		</Drawer.Footer>
	</Drawer.Content>
</Drawer.Root>

<DestructiveConfirmDialog
	bind:open={confirmDelete}
	title={m.postmovo_ideas_delete_title()}
	description={m.postmovo_ideas_delete_description()}
	confirmLabel={m.common_delete()}
	onConfirm={deleteIdea}
/>
