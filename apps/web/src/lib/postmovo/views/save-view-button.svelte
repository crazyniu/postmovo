<script lang="ts">
	// PostMovo fork: Buffer's bookmark beside a page's title. It saves the page
	// and filters being looked at as a named view in the person's sidebar, and
	// shows when the page is already one of their views.
	import { Bookmark, BookmarkCheck } from '@lucide/svelte';
	import { createQuery } from '@tanstack/svelte-query';
	import { Button } from '@openpost/ui/components/button';
	import { Input } from '@openpost/ui/components/input';
	import * as Popover from '@openpost/ui/components/popover';
	import { page } from '$app/state';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { showToast } from '#lib/toast.ts';
	import { deleteView, savedViewsQueryOptions, saveView } from './api.ts';
	import { sameView, suggestedViewName, viewPath } from './views.ts';

	let { channelName = '' }: { channelName?: string } = $props();

	const workspaceId = $derived(workspaceCtx.currentWorkspace?.id ?? '');
	const views = createQuery(() => savedViewsQueryOptions(workspaceId));
	const path = $derived(viewPath(page.url));
	const saved = $derived((views.data ?? []).find((view) => sameView(view.path, page.url)));

	let open = $state(false);
	let name = $state('');
	let busy = $state(false);
	const trimmed = $derived(name.trim());

	function openChange(next: boolean) {
		open = next;
		if (next) name = suggestedViewName(page.url.pathname, channelName);
	}
	async function save() {
		if (!path || !trimmed || busy) return;
		busy = true;
		try {
			await saveView(workspaceId, trimmed, path);
			open = false;
			showToast(m.postmovo_views_saved({ name: trimmed }), 'success');
		} catch (error) {
			showToast(toUserMessage(error, m.postmovo_views_save_failed()), 'error');
		} finally {
			busy = false;
		}
	}
	async function remove() {
		if (!saved || busy) return;
		busy = true;
		try {
			await deleteView(workspaceId, saved.id);
			open = false;
		} catch (error) {
			showToast(toUserMessage(error, m.postmovo_views_delete_failed()), 'error');
		} finally {
			busy = false;
		}
	}
</script>

{#if path && views.isSuccess}
	{@const label = saved ? m.postmovo_views_saved_as({ name: saved.name }) : m.postmovo_views_save()}
	<Popover.Root {open} onOpenChange={openChange}>
		<Popover.Trigger>
			{#snippet child({ props })}
				<button
					{...props}
					type="button"
					class={[
						'inline-flex size-8 shrink-0 items-center justify-center rounded-md hover:bg-muted focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none [@media(pointer:coarse)]:size-11',
						saved ? 'text-primary' : 'text-muted-foreground hover:text-foreground'
					]}
					aria-label={label}
					title={label}
					data-testid="save-view"
					data-saved={saved ? 'true' : undefined}
				>
					{#if saved}
						<BookmarkCheck class="size-4" aria-hidden="true" />
					{:else}
						<Bookmark class="size-4" aria-hidden="true" />
					{/if}
				</button>
			{/snippet}
		</Popover.Trigger>
		<Popover.Content align="start" class="w-72" data-testid="save-view-popover">
			{#if saved}
				<p class="text-sm font-medium break-words">
					{m.postmovo_views_saved_as({ name: saved.name })}
				</p>
				<p class="mt-1 text-sm text-muted-foreground">{m.postmovo_views_saved_hint()}</p>
				<Button
					class="mt-3"
					variant="outline"
					size="sm"
					disabled={busy}
					onclick={() => void remove()}>{m.postmovo_views_remove()}</Button
				>
			{:else}
				<form
					class="flex flex-col gap-3"
					onsubmit={(event) => {
						event.preventDefault();
						void save();
					}}
				>
					<label class="flex flex-col gap-1.5 text-sm font-medium">
						{m.media_sort_name()}
						<Input bind:value={name} maxlength={60} required data-testid="save-view-name" />
					</label>
					<p class="text-xs text-muted-foreground">{m.postmovo_views_hint()}</p>
					<Button type="submit" size="sm" class="self-start" disabled={!trimmed || busy}
						>{m.postmovo_views_save()}</Button
					>
				</form>
			{/if}
		</Popover.Content>
	</Popover.Root>
{/if}
