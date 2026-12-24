<script lang="ts" generics="Row">
	// A list the workspace keeps: search and "New" in one line, the table, and
	// what deleting an entry takes away. A drawer of the page adds and edits.
	import type { Snippet } from 'svelte';
	import { Button } from '@openpost/ui/components/button';
	import { Skeleton } from '@openpost/ui/components/skeleton';
	import * as Toolbar from '@openpost/ui/components/toolbar';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import EmptyState from '#lib/components/empty-state.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import ListSearch from '#lib/components/list-search.svelte';
	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import DataTable from './data-table.svelte';
	import PageNote from './page-note.svelte';
	import type { TableColumn } from './table.ts';

	let {
		label,
		note,
		icon,
		rows,
		failed,
		loadFailed,
		onretry,
		columns,
		rowId,
		rowName,
		matches,
		newLabel,
		onnew,
		onedit,
		onremove,
		removeHint,
		removeFailed,
		emptyTitle,
		emptyHint,
		notice,
		testId
	}: {
		label: string;
		/** One line about the list, above it. */
		note: string;
		icon: ThemeIconRole;
		/** Undefined while they load. */
		rows: readonly Row[] | undefined;
		failed: unknown;
		loadFailed: string;
		onretry: () => void;
		columns: readonly TableColumn<Row>[];
		rowId: (row: Row) => string;
		rowName: (row: Row) => string;
		/** Whether a row holds what was searched for, in lower case. */
		matches: (row: Row, search: string) => boolean;
		newLabel: string;
		/** Left out for people who can only look. */
		onnew?: () => void;
		onedit?: (row: Row) => void;
		onremove?: (row: Row) => Promise<void>;
		removeHint: string;
		removeFailed: string;
		emptyTitle: string;
		emptyHint: string;
		/** Above everything, for what the plan leaves out. */
		notice?: Snippet;
		testId?: string;
	} = $props();

	let search = $state('');
	const wanted = $derived(search.trim().toLowerCase());
	const shown = $derived((rows ?? []).filter((row) => !wanted || matches(row, wanted)));

	let removing = $state.raw<Row>();
	let removeOpen = $state(false);
	async function remove(): Promise<DestructiveActionOutcome> {
		if (!removing || !onremove) return { ok: false };
		try {
			await onremove(removing);
			return { ok: true };
		} catch (cause) {
			return { ok: false, message: toUserMessage(cause, removeFailed) };
		}
	}
</script>

{@render notice?.()}
<PageNote>{note}</PageNote>
<Toolbar.Root>
	<Toolbar.Fill>
		<ListSearch
			label={m.common_search()}
			clearLabel={m.posts_clear_search()}
			bind:value={search}
			onclear={() => (search = '')}
		/>
	</Toolbar.Fill>
	{#if onnew}
		<Button variant="focal" onclick={onnew}>
			<ThemeIcon role="add" class="size-4" />{newLabel}
		</Button>
	{/if}
</Toolbar.Root>
{#if failed && !rows}
	<InlineNotice tone="error" message={toUserMessage(failed, loadFailed)}>
		{#snippet actions()}
			<Button variant="outline" onclick={onretry}>{m.common_retry()}</Button>
		{/snippet}
	</InlineNotice>
{:else if !rows}
	<Skeleton class="h-40 w-full" />
{:else if !rows.length}
	<EmptyState themeIconRole={icon} title={emptyTitle} description={emptyHint} variant="muted" />
{:else}
	<DataTable
		{label}
		rows={shown}
		{columns}
		{rowId}
		{rowName}
		onopen={onedit}
		actions={onedit && onremove
			? (row) => [
					{ id: 'edit', label: m.common_edit(), icon: 'edit', run: () => onedit(row) },
					{
						id: 'delete',
						label: m.common_delete(),
						icon: 'delete',
						destructive: true,
						run: () => {
							removing = row;
							removeOpen = true;
						}
					}
				]
			: undefined}
		empty={m.stock_media_empty()}
		{testId}
	/>
{/if}

<DestructiveConfirmDialog
	bind:open={removeOpen}
	title={m.postmovo_tags_delete_title({ name: removing ? rowName(removing) : '' })}
	description={removeHint}
	confirmLabel={m.common_delete()}
	onConfirm={remove}
/>
