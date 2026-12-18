<script lang="ts">
	// PostMovo fork: Settings › Saved replies, Buffer's list of answers a
	// workspace sends often. Community offers them as quick replies.
	import { createQuery } from '@tanstack/svelte-query';
	import { Button } from '@openpost/ui/components/button';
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
	import { deleteReply, saveReply, savedRepliesQueryOptions, type SavedReply } from './api.ts';

	const workspaceId = $derived(workspaceCtx.currentWorkspace?.id ?? '');
	const canEdit = $derived(workspaceCtx.currentWorkspace?.can_edit === true);
	const replies = createQuery(() => savedRepliesQueryOptions(workspaceId));
	const list = $derived(replies.data ?? []);

	let editorOpen = $state(false);
	let editing = $state.raw<SavedReply>();
	let title = $state('');
	let body = $state('');
	let busy = $state(false);
	let failure = $state('');
	let deleting = $state.raw<SavedReply>();
	let deleteOpen = $state(false);

	function openEditor(reply?: SavedReply) {
		editing = reply;
		title = reply?.title ?? '';
		body = reply?.body ?? '';
		failure = '';
		editorOpen = true;
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		if (busy || !title.trim() || !body.trim()) return;
		busy = true;
		failure = '';
		try {
			await saveReply(workspaceId, editing?.id ?? '', title.trim(), body.trim());
			editorOpen = false;
		} catch (cause) {
			failure = toUserMessage(cause, m.postmovo_replies_save_failed());
		} finally {
			busy = false;
		}
	}

	async function confirmDelete(): Promise<DestructiveActionOutcome> {
		const reply = deleting;
		if (!reply) return { ok: false };
		try {
			await deleteReply(workspaceId, reply.id);
			return { ok: true };
		} catch (cause) {
			return { ok: false, message: toUserMessage(cause, m.postmovo_replies_save_failed()) };
		}
	}
</script>

<div class="mb-6 flex flex-wrap items-start gap-3">
	<p class="min-w-0 flex-1 text-sm text-muted-foreground">{m.postmovo_replies_intro()}</p>
	{#if canEdit && list.length}
		<Button variant="focal" onclick={() => openEditor()}>
			<ThemeIcon role="add" class="size-4" />{m.postmovo_replies_new()}
		</Button>
	{/if}
</div>

{#if replies.isPending}
	<div class="grid gap-2">
		{#each [0, 1, 2] as row (row)}<Skeleton class="h-16 w-full" />{/each}
	</div>
{:else if replies.error}
	<InlineNotice
		tone="error"
		message={toUserMessage(replies.error, m.postmovo_replies_load_failed())}
	/>
{:else if !list.length}
	<div
		class="grid justify-items-center gap-3 rounded-xl border border-dashed px-6 py-12 text-center"
	>
		<ThemeIcon role="reply" class="size-8 text-muted-foreground" />
		<p class="font-medium">{m.postmovo_replies_empty()}</p>
		<p class="max-w-sm text-sm text-muted-foreground">{m.postmovo_replies_empty_hint()}</p>
		{#if canEdit}
			<Button variant="focal" onclick={() => openEditor()}>
				<ThemeIcon role="add" class="size-4" />{m.postmovo_replies_new()}
			</Button>
		{/if}
	</div>
{:else}
	<ul class="divide-y rounded-xl border">
		{#each list as reply (reply.id)}
			<li class="flex items-start gap-3 px-4 py-3">
				<div class="min-w-0 flex-1">
					<p class="font-medium break-words">{reply.title}</p>
					<p
						class="mt-0.5 line-clamp-3 text-sm break-words whitespace-pre-line text-muted-foreground"
					>
						{reply.body}
					</p>
				</div>
				{#if canEdit}
					<Button
						size="icon-sm"
						variant="ghost"
						class="[@media(pointer:coarse)]:size-11"
						aria-label={m.activity_edit_post({ title: reply.title })}
						title={m.common_edit()}
						onclick={() => openEditor(reply)}><ThemeIcon role="edit" class="size-4" /></Button
					>
					<Button
						size="icon-sm"
						variant="ghost"
						class="text-destructive [@media(pointer:coarse)]:size-11"
						aria-label={m.image_editor_public_delete_design({ title: reply.title })}
						title={m.common_delete()}
						onclick={() => {
							deleting = reply;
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
			<Dialog.Title>{editing ? m.postmovo_replies_edit() : m.postmovo_replies_new()}</Dialog.Title>
		</Dialog.Header>
		<form class="grid gap-4" onsubmit={save}>
			<div class="grid gap-1.5">
				<Label for="reply-title">{m.workflows_sample_title()}</Label>
				<Input
					id="reply-title"
					bind:value={title}
					maxlength={100}
					placeholder={m.postmovo_replies_title_placeholder()}
					required
				/>
			</div>
			<div class="grid gap-1.5">
				<Label for="reply-body">{m.engagement_reply()}</Label>
				<Textarea
					id="reply-body"
					bind:value={body}
					rows={4}
					maxlength={2000}
					placeholder={m.postmovo_replies_body_placeholder()}
					required
				/>
			</div>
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
	description={m.postmovo_replies_delete_description()}
	confirmLabel={m.common_delete()}
	onConfirm={confirmDelete}
/>
