<script lang="ts">
	// PostMovo fork: Buffer's idea editor. The title is the idea's note; only
	// the body (draft text) and media go into the post.
	import { untrack } from 'svelte';
	import { createQuery } from '@tanstack/svelte-query';
	import { mediaMetadataQueryOptions, type ScratchpadItem } from '@openpost/query-catalog';
	import { Button } from '@openpost/ui/components/button';
	import * as Dialog from '@openpost/ui/components/dialog';
	import { Input } from '@openpost/ui/components/input';
	import { Label } from '@openpost/ui/components/label';
	import { Textarea } from '@openpost/ui/components/textarea';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { openComposerDialog } from '#lib/postmovo/composer/composer-modal.ts';
	import AppSelect from '#lib/components/app-select.svelte';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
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

	// Escape or a click beside the dialog asks before it drops what was written.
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

	// Fill the form each time the dialog opens.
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
			// Like Buffer, the new post keeps the idea's tags.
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

<Dialog.Root bind:open={() => open, (next) => (next ? (open = true) : void requestClose())}>
	<Dialog.Content class="flex max-h-[calc(100dvh-2rem)] flex-col overflow-hidden sm:max-w-2xl">
		<Dialog.Header>
			<Dialog.Title>{item ? m.postmovo_ideas_edit() : m.postmovo_ideas_new()}</Dialog.Title>
		</Dialog.Header>
		<div class="-mx-1 grid min-h-0 gap-4 overflow-y-auto px-1 pb-1">
			<div class="grid gap-1.5">
				<Label for="idea-title">{m.workflows_sample_title()}</Label>
				<Input
					id="idea-title"
					bind:value={title}
					maxlength={50000}
					placeholder={m.postmovo_ideas_title_placeholder()}
				/>
			</div>
			<div class="grid gap-1.5">
				<Label for="idea-body">{m.common_post_text()}</Label>
				<Textarea
					id="idea-body"
					class="min-h-32"
					bind:value={body}
					maxlength={50000}
					placeholder={m.postmovo_ideas_body_placeholder()}
				/>
			</div>
			<div class="flex flex-wrap gap-2">
				{#each media.data?.media ?? [] as asset (asset.id)}
					<div class="relative size-20 overflow-hidden rounded-md border">
						<MediaThumbnail
							item={{ ...asset, url: asset.url ?? '', mime_type: asset.mime_type ?? '' }}
							class="size-full object-cover"
						/>
						<Button
							size="icon-sm"
							variant="secondary"
							class="absolute end-1 top-1 size-6"
							aria-label={m.common_remove()}
							onclick={() => (mediaIds = mediaIds.filter((id) => id !== asset.id))}
							><ThemeIcon role="close" class="size-3.5" /></Button
						>
					</div>
				{/each}
				<button
					type="button"
					class="grid size-20 place-items-center rounded-md border border-dashed text-muted-foreground hover:bg-muted/50 hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none disabled:opacity-50"
					aria-label={m.scratchpad_attach()}
					title={m.scratchpad_attach()}
					disabled={uploading || busy}
					onclick={() => fileInput?.click()}
				>
					<ThemeIcon role={uploading ? 'refresh' : 'image-add'} class="size-5" />
				</button>
				<Input
					bind:ref={fileInput}
					type="file"
					accept={fileDialogTypes(['image/*', 'video/*'])}
					multiple
					class="hidden"
					onchange={() => attach(fileInput?.files ?? null)}
				/>
			</div>
			<div class="flex flex-wrap items-center gap-2">
				{#each tagsFor(chosenTags, tags) as tag (tag.id)}
					<span class="inline-flex items-center gap-0.5">
						<TagChip name={tag.name} color={tag.color} />
						<Button
							size="icon-sm"
							variant="ghost"
							class="size-6"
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
			<div class="grid gap-1.5 sm:max-w-64">
				<Label for="idea-group">{m.image_editor_group()}</Label>
				<AppSelect
					id="idea-group"
					value={group}
					options={groupOptions}
					onValueChange={(value) => (group = value)}
				/>
			</div>
			{#if failure}<InlineNotice tone="error" message={failure} />{/if}
		</div>
		<Dialog.Footer class="gap-2 sm:justify-between">
			{#if item}
				<Button
					variant="ghost"
					class="text-destructive hover:text-destructive"
					disabled={busy}
					onclick={() => (confirmDelete = true)}
				>
					<ThemeIcon role="delete" class="size-4" />{m.common_delete()}
				</Button>
			{:else}
				<span></span>
			{/if}
			<div class="flex flex-wrap justify-end gap-2">
				<Button variant="outline" disabled={busy || uploading || empty} onclick={saveIdea}
					>{m.postmovo_ideas_save()}</Button
				>
				<Button
					variant="focal"
					disabled={busy || uploading || (!body.trim() && mediaIds.length === 0 && !linked)}
					onclick={createPost}
				>
					<ThemeIcon role="send" class="size-4" />{linked
						? m.common_open_post()
						: m.common_create_post()}
				</Button>
			</div>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

<DestructiveConfirmDialog
	bind:open={confirmDelete}
	title={m.postmovo_ideas_delete_title()}
	description={m.postmovo_ideas_delete_description()}
	confirmLabel={m.common_delete()}
	onConfirm={deleteIdea}
/>
