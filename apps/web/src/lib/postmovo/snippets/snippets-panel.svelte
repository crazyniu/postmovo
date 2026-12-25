<script lang="ts">
	// Settings › Snippets: text a workspace adds to posts often. The composer
	// inserts them; one may start every new post.
	import { createQuery } from '@tanstack/svelte-query';
	import { Badge } from '@openpost/ui/components/badge';
	import { Checkbox } from '@openpost/ui/components/checkbox';
	import { m } from '#lib/paraglide/messages.js';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import ListPanel from '../kit/list-panel.svelte';
	import type { TableColumn } from '../kit/table.ts';
	import TextDrawer from '../kit/text-drawer.svelte';
	import { deleteSnippet, saveSnippet, snippetsQueryOptions, type Snippet } from './api.ts';

	const workspaceId = $derived(workspaceCtx.currentWorkspace?.id ?? '');
	const canEdit = $derived(workspaceCtx.currentWorkspace?.can_edit === true);
	const snippets = createQuery(() => snippetsQueryOptions(workspaceId));

	let drawerOpen = $state(false);
	let editing = $state.raw<Snippet>();
	let autoAdd = $state(false);
	function edit(snippet?: Snippet) {
		editing = snippet;
		autoAdd = snippet?.auto_add ?? false;
		drawerOpen = true;
	}

	const columns: TableColumn<Snippet>[] = [
		{ id: 'title', label: m.workflows_sample_title(), cell: titleCell },
		{ id: 'text', label: m.workflows_response_text(), cell: textCell, fill: true }
	];
</script>

{#snippet titleCell(snippet: Snippet)}
	<span class="flex items-center gap-2">
		<span class="max-w-60 truncate font-medium">{snippet.title}</span>
		{#if snippet.auto_add}<Badge variant="info">{m.postmovo_snippets_auto_badge()}</Badge>{/if}
	</span>
{/snippet}
{#snippet textCell(snippet: Snippet)}
	<span class="block truncate text-muted-foreground"><bdi>{snippet.body}</bdi></span>
{/snippet}

<ListPanel
	label={m.postmovo_snippets_title()}
	note={m.postmovo_snippets_intro()}
	icon="file"
	rows={snippets.data}
	failed={snippets.error}
	loadFailed={m.postmovo_snippets_load_failed()}
	onretry={() => void snippets.refetch()}
	{columns}
	rowId={(snippet) => snippet.id}
	rowName={(snippet) => snippet.title}
	matches={(snippet, search) => `${snippet.title}\n${snippet.body}`.toLowerCase().includes(search)}
	newLabel={m.postmovo_snippets_new()}
	onnew={canEdit ? () => edit() : undefined}
	onedit={canEdit ? edit : undefined}
	onremove={(snippet) => deleteSnippet(workspaceId, snippet.id)}
	removeHint={m.postmovo_snippets_delete_description()}
	removeFailed={m.postmovo_snippets_save_failed()}
	emptyTitle={m.postmovo_snippets_empty()}
	emptyHint={m.postmovo_snippets_empty_hint()}
	testId="snippets-list"
/>

<TextDrawer
	bind:open={drawerOpen}
	heading={editing ? m.postmovo_snippets_edit() : m.postmovo_snippets_new()}
	text={editing}
	textLabel={m.workflows_response_text()}
	titlePlaceholder={m.postmovo_snippets_title_placeholder()}
	textPlaceholder={m.postmovo_snippets_body_placeholder()}
	maxlength={5000}
	saveFailed={m.postmovo_snippets_save_failed()}
	onsave={(title, body) =>
		saveSnippet(workspaceId, editing?.id ?? '', { title, body, auto_add: autoAdd })}
	testId="snippet-drawer"
>
	<label class="flex items-start gap-2.5">
		<Checkbox class="mt-0.5" checked={autoAdd} onCheckedChange={(on) => (autoAdd = on === true)} />
		<span class="grid gap-0.5">
			<span>{m.postmovo_snippets_auto_label()}</span>
			<span class="text-muted-foreground">{m.postmovo_snippets_auto_hint()}</span>
		</span>
	</label>
</TextDrawer>
