<script lang="ts">
	// The ideas in their groups, side by side. Ideas are dragged between and
	// within groups; the Group field of an idea does the same by keyboard.
	import { tick } from 'svelte';
	import type { ScratchpadItem } from '@openpost/query-catalog';
	import { Button } from '@openpost/ui/components/button';
	import { Input } from '@openpost/ui/components/input';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { showToast } from '#lib/toast.ts';
	import type { MoreAction } from '../kit/actions.ts';
	import MoreMenu from '../kit/more-menu.svelte';
	import type { Tag } from '../tags/tags.ts';
	import { addGroup, orderGroups, placeIdeas, removeGroup, renameGroup } from './api.ts';
	import { moveIdea, unassigned, wholeColumnIndex, type BoardColumn } from './board.ts';
	import IdeaCard from './idea-card.svelte';

	let {
		workspaceId,
		all,
		columns,
		filtered,
		tagsOf,
		onopen,
		onnew
	}: {
		workspaceId: string;
		/** Every group with every idea in it, which moves work on. */
		all: readonly BoardColumn[];
		/** The groups with the ideas that are shown. */
		columns: readonly BoardColumn[];
		/** Some ideas are hidden, so where one would land can't be seen. */
		filtered: boolean;
		tagsOf: (item: ScratchpadItem) => readonly Tag[];
		onopen: (item: ScratchpadItem) => void;
		onnew: (column: string) => void;
	} = $props();

	const noIdeas = $derived(all.every((column) => column.ideas.length === 0));

	async function run(action: () => Promise<void>) {
		try {
			await action();
		} catch (cause) {
			showToast(toUserMessage(cause, m.scratchpad_failed()), 'error');
		}
	}

	// Group ids are UUIDs, so this key never names one.
	const newGroup = 'new';
	let naming = $state<{ id: string; name: string }>();
	let nameField = $state<HTMLInputElement | null>(null);
	async function startNaming(id: string, name: string) {
		naming = { id, name };
		await tick();
		nameField?.focus();
		nameField?.select();
	}
	function finishNaming() {
		const current = naming;
		naming = undefined;
		const name = current?.name.trim();
		if (!current || !name) return;
		if (current.id === newGroup) void run(() => addGroup(workspaceId, name));
		else if (name !== columns.find((column) => column.id === current.id)?.name)
			void run(() => renameGroup(workspaceId, current.id, name));
	}
	function nameKeydown(event: KeyboardEvent) {
		if (event.key !== 'Enter' && event.key !== 'Escape') return;
		event.preventDefault();
		if (event.key === 'Enter') finishNaming();
		else naming = undefined;
	}

	function shiftGroup(id: string, by: number) {
		const ids = columns.slice(1).map((column) => column.id);
		const from = ids.indexOf(id);
		ids.splice(from + by, 0, ...ids.splice(from, 1));
		void run(() => orderGroups(workspaceId, ids));
	}

	let deleting = $state.raw<BoardColumn>();
	let deleteOpen = $state(false);
	async function confirmDelete(): Promise<DestructiveActionOutcome> {
		if (!deleting) return { ok: false };
		try {
			await removeGroup(workspaceId, deleting.id);
			return { ok: true };
		} catch (cause) {
			return { ok: false, message: toUserMessage(cause, m.scratchpad_failed()) };
		}
	}

	function groupActions(column: BoardColumn, position: number): MoreAction[] {
		const actions: MoreAction[] = [
			{
				id: 'rename',
				label: m.common_rename(),
				icon: 'edit',
				run: () => void startNaming(column.id, column.name)
			}
		];
		// "Unassigned" always stands first.
		if (position > 1)
			actions.push({
				id: 'earlier',
				label: m.postmovo_ideas_move_earlier(),
				icon: 'arrow-left',
				run: () => shiftGroup(column.id, -1)
			});
		if (position < columns.length - 1)
			actions.push({
				id: 'later',
				label: m.postmovo_ideas_move_later(),
				icon: 'arrow-right',
				run: () => shiftGroup(column.id, 1)
			});
		actions.push({
			id: 'delete',
			label: m.common_delete(),
			icon: 'delete',
			destructive: true,
			run: () => {
				deleting = column;
				deleteOpen = true;
			}
		});
		return actions;
	}

	let dragged = $state('');
	let drop = $state<{ column: string; index: number }>();
	function dragStart(event: DragEvent, id: string) {
		dragged = id;
		event.dataTransfer?.setData('text/plain', id);
		if (event.dataTransfer) event.dataTransfer.effectAllowed = 'move';
	}
	function dragOver(event: DragEvent, column: BoardColumn) {
		if (!dragged) return;
		event.preventDefault();
		const list = event.currentTarget instanceof HTMLElement ? event.currentTarget : null;
		const cards = [...(list?.querySelectorAll<HTMLElement>('[data-idea]') ?? [])];
		const index = cards.findIndex((card) => {
			const box = card.getBoundingClientRect();
			return event.clientY < box.top + box.height / 2;
		});
		drop = { column: column.id, index: index < 0 ? cards.length : index };
	}
	function dropIdea(event: DragEvent) {
		event.preventDefault();
		const target = drop;
		const id = dragged;
		dragEnd();
		if (!target || !id) return;
		const ideasIn = (list: readonly BoardColumn[]) =>
			list.find((column) => column.id === target.column)?.ideas ?? [];
		const index = wholeColumnIndex(ideasIn(columns), ideasIn(all), target.index);
		const move = moveIdea(all, id, target.column, index);
		if (move) void run(() => placeIdeas(workspaceId, move.groupId, move.itemIds));
	}
	function dragEnd() {
		dragged = '';
		drop = undefined;
	}
</script>

{#snippet nameInput(current: { name: string })}
	<Input
		bind:ref={nameField}
		bind:value={current.name}
		maxlength={100}
		aria-label={m.postmovo_ideas_group_name()}
		placeholder={m.postmovo_ideas_group_name()}
		onkeydown={nameKeydown}
		onblur={finishNaming}
	/>
{/snippet}

<div data-slot="board">
	{#each columns as column, position (column.id)}
		{@const over = drop?.column === column.id ? drop.index : -1}
		<section data-slot="board-column" data-over={over >= 0 || undefined} aria-label={column.name}>
			<header data-slot="board-head">
				{#if naming && naming.id === column.id}
					{@render nameInput(naming)}
				{:else}
					<h2 class="truncate">{column.name}</h2>
					<span class="me-auto tabular-nums">{column.ideas.length}</span>
					<Button
						size="icon-sm"
						variant="ghost"
						aria-label={m.postmovo_ideas_new_in({ group: column.name })}
						title={m.postmovo_ideas_new()}
						onclick={() => onnew(column.id)}><ThemeIcon role="add" class="size-4" /></Button
					>
					{#if column.id !== unassigned}
						<MoreMenu
							actions={groupActions(column, position)}
							label={m.common_actions_for({ name: column.name })}
						/>
					{/if}
				{/if}
			</header>
			<ul
				data-slot="board-cards"
				data-drop-end={(over > 0 && over === column.ideas.length) || undefined}
				ondragover={(event) => dragOver(event, column)}
				ondrop={dropIdea}
			>
				{#each column.ideas as item, index (item.id)}
					<IdeaCard
						{item}
						tags={tagsOf(item)}
						draggable={!filtered}
						dragging={dragged === item.id}
						dropBefore={over === index}
						onopen={() => onopen(item)}
						ondragstart={(event) => dragStart(event, item.id)}
						ondragend={dragEnd}
					/>
				{:else}
					<li class="p-1 text-muted-foreground">
						{#if filtered}{m.stock_media_empty()}
						{:else if noIdeas && column.id === unassigned}{m.postmovo_ideas_empty_hint()}
						{:else}{m.postmovo_ideas_drop_here()}{/if}
					</li>
				{/each}
			</ul>
		</section>
	{/each}
	<div class="w-60 shrink-0">
		{#if naming && naming.id === newGroup}
			{@render nameInput(naming)}
		{:else}
			<Button variant="outline" onclick={() => void startNaming(newGroup, '')}>
				<ThemeIcon role="add" class="size-4" />{m.postmovo_ideas_new_group()}
			</Button>
		{/if}
	</div>
</div>

<DestructiveConfirmDialog
	bind:open={deleteOpen}
	title={m.postmovo_ideas_delete_group_title({ group: deleting?.name ?? '' })}
	description={m.postmovo_ideas_delete_group_description()}
	confirmLabel={m.common_delete()}
	onConfirm={confirmDelete}
/>
