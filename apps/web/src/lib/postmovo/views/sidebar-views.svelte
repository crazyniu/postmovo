<script lang="ts">
	// PostMovo fork: the person's saved views in the sidebar, above Channels,
	// as Buffer's Views section. A view opens its page and filters; its menu
	// renames or deletes it, and its handle moves it.
	import { Bookmark } from '@lucide/svelte';
	import { createQuery } from '@tanstack/svelte-query';
	import { Button } from '@openpost/ui/components/button';
	import * as Dialog from '@openpost/ui/components/dialog';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import { Input } from '@openpost/ui/components/input';
	import { Label } from '@openpost/ui/components/label';
	import * as Sidebar from '@openpost/ui/components/sidebar';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { page } from '$app/state';
	import { resolveAppPath } from '#lib/app-path.ts';
	import ReorderList from '#lib/components/reorder-list.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { showToast } from '#lib/toast.ts';
	import {
		deleteView,
		orderViews,
		renameView,
		savedViewsQueryOptions,
		type SavedView
	} from './api.ts';
	import { sameView } from './views.ts';

	let { workspaceId, onnavigate }: { workspaceId: string; onnavigate: () => void } = $props();

	const query = createQuery(() => savedViewsQueryOptions(workspaceId));
	const views = $derived(query.data ?? []);
	const entries = $derived(views.map((view) => ({ key: view.id, view })));

	let renaming = $state.raw<SavedView | null>(null);
	let name = $state('');
	let busy = $state(false);
	const trimmed = $derived(name.trim());

	function startRename(view: SavedView) {
		renaming = view;
		name = view.name;
	}
	async function rename(event: SubmitEvent) {
		event.preventDefault();
		if (!renaming || !trimmed || busy) return;
		busy = true;
		try {
			await renameView(workspaceId, renaming.id, trimmed);
			renaming = null;
		} catch (error) {
			showToast(toUserMessage(error, m.postmovo_views_rename_failed()), 'error');
		} finally {
			busy = false;
		}
	}
	async function remove(view: SavedView) {
		try {
			await deleteView(workspaceId, view.id);
		} catch (error) {
			showToast(toUserMessage(error, m.postmovo_views_delete_failed()), 'error');
		}
	}
	async function reorder(next: { key: string; view: SavedView }[]) {
		try {
			await orderViews(
				workspaceId,
				next.map((entry) => entry.view)
			);
		} catch (error) {
			showToast(toUserMessage(error, m.postmovo_views_order_failed()), 'error');
		}
	}
</script>

{#if views.length > 0}
	<Sidebar.Group class="mt-3 p-0 group-data-[collapsible=icon]:hidden" data-testid="sidebar-views">
		<Sidebar.GroupLabel class="h-auto px-2 pt-2 pb-1.5 text-xs font-normal text-muted-foreground"
			>{m.postmovo_views_title()}</Sidebar.GroupLabel
		>
		<ReorderList
			items={entries}
			scope={workspaceId}
			label={m.postmovo_views_title()}
			onReorder={(next) => void reorder(next)}
		>
			{#snippet item({ view }, _index, handle)}
				{@const active = sameView(view.path, page.url)}
				<div data-sidebar="menu-item" data-testid="sidebar-view" class="group/view relative mb-0.5">
					{#if views.length > 1}
						<button
							{...handle}
							type="button"
							class="absolute -start-3 top-1/2 z-10 flex h-6 w-3 -translate-y-1/2 cursor-grab items-center justify-center rounded-sm text-muted-foreground opacity-0 group-focus-within/view:opacity-100 group-hover/view:opacity-100 hover:text-foreground focus-visible:opacity-100 focus-visible:ring-2 focus-visible:ring-sidebar-ring focus-visible:outline-none [@media(pointer:coarse)]:hidden"
							aria-label={m.image_editor_reorder_layer({ name: view.name })}
							title={m.common_drag_to_reorder()}
						>
							<ThemeIcon role="drag" class="size-3.5" />
						</button>
					{/if}
					<Sidebar.MenuButton
						isActive={active}
						class="h-9 pe-9 text-sm [@media(pointer:coarse)]:h-11"
						onclick={onnavigate}
					>
						{#snippet child({ props })}
							<a
								{...props}
								href={resolveAppPath(view.path)}
								aria-current={active ? 'page' : undefined}
							>
								<Bookmark class="size-4 shrink-0" aria-hidden="true" />
								<span class="min-w-0 flex-1 truncate">{view.name}</span>
							</a>
						{/snippet}
					</Sidebar.MenuButton>
					<DropdownMenu.Root>
						<DropdownMenu.Trigger>
							{#snippet child({ props })}
								<button
									{...props}
									type="button"
									class="absolute end-1 top-1/2 flex size-7 -translate-y-1/2 items-center justify-center rounded-md text-muted-foreground opacity-0 group-focus-within/view:opacity-100 group-hover/view:opacity-100 hover:bg-navigation-hover hover:text-foreground focus-visible:opacity-100 focus-visible:ring-2 focus-visible:ring-sidebar-ring focus-visible:outline-none data-[state=open]:opacity-100 [@media(pointer:coarse)]:opacity-100"
									aria-label={m.common_actions_for({ name: view.name })}
									data-testid="sidebar-view-menu"
								>
									<ThemeIcon role="more-horizontal" class="size-4" />
								</button>
							{/snippet}
						</DropdownMenu.Trigger>
						<DropdownMenu.Content align="start" class="w-40">
							<DropdownMenu.Item onSelect={() => startRename(view)}
								>{m.common_rename()}</DropdownMenu.Item
							>
							<DropdownMenu.Item variant="destructive" onSelect={() => void remove(view)}
								>{m.common_delete()}</DropdownMenu.Item
							>
						</DropdownMenu.Content>
					</DropdownMenu.Root>
				</div>
			{/snippet}
		</ReorderList>
	</Sidebar.Group>
{/if}

<Dialog.Root
	open={renaming !== null}
	onOpenChange={(next) => {
		if (!next) renaming = null;
	}}
>
	<Dialog.Content class="sm:max-w-md">
		<Dialog.Header>
			<Dialog.Title>{m.postmovo_views_rename()}</Dialog.Title>
		</Dialog.Header>
		<form class="grid gap-4" onsubmit={rename}>
			<div class="grid gap-1.5">
				<Label for="saved-view-name">{m.media_sort_name()}</Label>
				<Input id="saved-view-name" bind:value={name} maxlength={60} required />
			</div>
			<Dialog.Footer class="gap-2">
				<Button type="button" variant="outline" onclick={() => (renaming = null)}
					>{m.common_cancel()}</Button
				>
				<Button type="submit" disabled={!trimmed || busy}>{m.common_save()}</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
