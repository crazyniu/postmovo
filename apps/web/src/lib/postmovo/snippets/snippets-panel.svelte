<script lang="ts">
	// PostMovo fork: Settings › Snippets, Buffer's text a workspace adds to
	// posts often. The composer inserts them; one may start every new post.
	import { createQuery } from '@tanstack/svelte-query';
	import { Badge } from '@openpost/ui/components/badge';
	import { Button } from '@openpost/ui/components/button';
	import { Checkbox } from '@openpost/ui/components/checkbox';
	import * as Dialog from '@openpost/ui/components/dialog';
	import { Input } from '@openpost/ui/components/input';
	import { Label } from '@openpost/ui/components/label';
	import { Skeleton } from '@openpost/ui/components/skeleton';
	import { Textarea } from '@openpost/ui/components/textarea';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { deleteSnippet, saveSnippet, snippetsQueryOptions, type Snippet } from './api.ts';

	const workspaceId = $derived(workspaceCtx.currentWorkspace?.id ?? '');
	const canEdit = $derived(workspaceCtx.currentWorkspace?.can_edit === true);
	const snippets = createQuery(() => snippetsQueryOptions(workspaceId));
	const list = $derived(snippets.data ?? []);

	let editorOpen = $state(false);
	let editing = $state.raw<Snippet>();
	let title = $state('');
	let body = $state('');
	let autoAdd = $state(false);
	let busy = $state(false);
	let failure = $state('');
	let deleting = $state.raw<Snippet>();
	let deleteOpen = $state(false);

	function openEditor(snippet?: Snippet) {
		editing = snippet;
		title = snippet?.title ?? '';
		body = snippet?.body ?? '';
		autoAdd = snippet?.auto_add ?? false;
		failure = '';
		editorOpen = true;
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		if (busy || !title.trim() || !body.trim()) return;
		busy = true;
		failure = '';
		try {
			await saveSnippet(workspaceId, editing?.id ?? '', {
				title: title.trim(),
				body,
				auto_add: autoAdd
			});
			editorOpen = false;
		} catch (cause) {
			failure = toUserMessage(cause, m.postmovo_snippets_save_failed());
		} finally {
			busy = false;
		}
	}

	async function confirmDelete(): Promise<DestructiveActionOutcome> {
		const snippet = deleting;
		if (!snippet) return { ok: false };
		try {
			await deleteSnippet(workspaceId, snippet.id);
			return { ok: true };
		} catch (cause) {
			return { ok: false, message: toUserMessage(cause, m.postmovo_snippets_save_failed()) };
		}
	}
</script>

<div class="mb-6 flex flex-wrap items-start gap-3">
	<p class="min-w-0 flex-1 text-sm text-muted-foreground">{m.postmovo_snippets_intro()}</p>
	{#if canEdit && list.length}
		<Button variant="focal" onclick={() => openEditor()}>
			<ThemeIcon role="add" class="size-4" />{m.postmovo_snippets_new()}
		</Button>
	{/if}
</div>

{#if snippets.isPending}
	<div class="grid gap-2">
		{#each [0, 1, 2] as row (row)}<Skeleton class="h-16 w-full" />{/each}
	</div>
{:else if snippets.error}
	<InlineNotice
		tone="error"
		message={toUserMessage(snippets.error, m.postmovo_snippets_load_failed())}
	/>
{:else if !list.length}
	<div
		class="grid justify-items-center gap-3 rounded-xl border border-dashed px-6 py-12 text-center"
	>
		<ThemeIcon role="file" class="size-8 text-muted-foreground" />
		<p class="font-medium">{m.postmovo_snippets_empty()}</p>
		<p class="max-w-sm text-sm text-muted-foreground">{m.postmovo_snippets_empty_hint()}</p>
		{#if canEdit}
			<Button variant="focal" onclick={() => openEditor()}>
				<ThemeIcon role="add" class="size-4" />{m.postmovo_snippets_new()}
			</Button>
		{/if}
	</div>
{:else}
	<ul class="divide-y rounded-xl border" data-testid="snippets-list">
		{#each list as snippet (snippet.id)}
			<li class="flex items-start gap-3 px-4 py-3">
				<div class="min-w-0 flex-1">
					<p class="flex flex-wrap items-center gap-2 font-medium break-words">
						{snippet.title}
						{#if snippet.auto_add}<Badge tone="info">{m.postmovo_snippets_auto_badge()}</Badge>{/if}
					</p>
					<p
						class="mt-0.5 line-clamp-3 text-sm break-words whitespace-pre-line text-muted-foreground"
					>
						{snippet.body}
					</p>
				</div>
				{#if canEdit}
					<Button
						size="icon-sm"
						variant="ghost"
						class="[@media(pointer:coarse)]:size-11"
						aria-label={m.activity_edit_post({ title: snippet.title })}
						title={m.common_edit()}
						onclick={() => openEditor(snippet)}><ThemeIcon role="edit" class="size-4" /></Button
					>
					<Button
						size="icon-sm"
						variant="ghost"
						class="text-destructive [@media(pointer:coarse)]:size-11"
						aria-label={m.image_editor_public_delete_design({ title: snippet.title })}
						title={m.common_delete()}
						onclick={() => {
							deleting = snippet;
							deleteOpen = true;
						}}><ThemeIcon role="delete" class="size-4" /></Button
					>
				{/if}
			</li>
		{/each}
	</ul>
{/if}

<Dialog.Root bind:open={editorOpen}>
	<Dialog.Content class="sm:max-w-lg">
		<Dialog.Header>
			<Dialog.Title>{editing ? m.postmovo_snippets_edit() : m.postmovo_snippets_new()}</Dialog.Title
			>
		</Dialog.Header>
		<form class="grid gap-4" onsubmit={save}>
			<div class="grid gap-1.5">
				<Label for="snippet-title">{m.workflows_sample_title()}</Label>
				<Input
					id="snippet-title"
					bind:value={title}
					maxlength={100}
					placeholder={m.postmovo_snippets_title_placeholder()}
					required
				/>
			</div>
			<div class="grid gap-1.5">
				<Label for="snippet-body">{m.workflows_response_text()}</Label>
				<Textarea
					id="snippet-body"
					bind:value={body}
					rows={5}
					maxlength={5000}
					placeholder={m.postmovo_snippets_body_placeholder()}
					required
				/>
			</div>
			<label class="flex items-start gap-2.5 text-sm">
				<Checkbox
					class="mt-0.5"
					checked={autoAdd}
					onCheckedChange={(on) => (autoAdd = on === true)}
				/>
				<span class="grid gap-0.5">
					<span>{m.postmovo_snippets_auto_label()}</span>
					<span class="text-muted-foreground">{m.postmovo_snippets_auto_hint()}</span>
				</span>
			</label>
			{#if failure}<InlineNotice tone="error" message={failure} />{/if}
			<Dialog.Footer class="gap-2">
				<Button type="button" variant="ghost" onclick={() => (editorOpen = false)}
					>{m.common_cancel()}</Button
				>
				<Button type="submit" variant="focal" disabled={busy || !title.trim() || !body.trim()}
					>{m.common_save()}</Button
				>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>

<DestructiveConfirmDialog
	bind:open={deleteOpen}
	title={m.postmovo_tags_delete_title({ name: deleting?.title ?? '' })}
	description={m.postmovo_snippets_delete_description()}
	confirmLabel={m.common_delete()}
	onConfirm={confirmDelete}
/>
