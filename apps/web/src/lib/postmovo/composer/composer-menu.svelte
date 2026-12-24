<script lang="ts">
	// What can be done with the post as a whole, in the "…" of the title bar:
	// its history, a copy, an AI assistant that works on it, and deleting it.
	import { apiTokensQueryOptions } from '@openpost/query-catalog';
	import { createQuery } from '@tanstack/svelte-query';
	import { m } from '#lib/paraglide/messages.js';
	import { developerQueryAPI } from '#lib/query/developer.ts';
	import { aiConnections } from '../integrations/connections.ts';
	import type { MoreAction } from '../kit/actions.ts';
	import MoreMenu from '../kit/more-menu.svelte';
	import { assistantLink, assistants, connectedAssistants } from './composer-tools.ts';

	let {
		publicationId,
		text,
		copying = false,
		onHistory,
		onCopy,
		onDelete
	}: {
		/** Empty until the post has been saved once. */
		publicationId: string;
		text: string;
		copying?: boolean;
		onHistory?: () => void;
		onCopy?: () => void;
		onDelete?: () => void;
	} = $props();

	const tokens = createQuery(() => apiTokensQueryOptions(developerQueryAPI));
	const connected = $derived(connectedAssistants(aiConnections(tokens.data ?? [])));
	const prompt = $derived(
		publicationId
			? m.postmovo_tools_prompt_saved({ id: publicationId })
			: text.trim()
				? m.postmovo_tools_prompt_text({ text: text.trim() })
				: m.postmovo_tools_prompt_empty()
	);
	const actions = $derived<MoreAction[]>([
		...(onHistory
			? [
					{
						id: 'history',
						label: m.common_version_history(),
						icon: 'history' as const,
						run: onHistory
					}
				]
			: []),
		...(onCopy
			? [
					{
						id: 'copy',
						label: m.publication_copy_as_draft(),
						icon: 'copy' as const,
						run: onCopy,
						reason: copying ? m.publication_copying() : undefined
					}
				]
			: []),
		...assistants
			.filter(({ id }) => connected.has(id))
			.map((assistant) => ({
				id: assistant.id,
				label: m.postmovo_tools_work_in({ tool: assistant.name }),
				icon: 'assistant' as const,
				run: () => window.open(assistantLink(assistant, prompt), '_blank', 'noreferrer')
			})),
		...(onDelete
			? [
					{
						id: 'delete',
						label: m.common_delete(),
						icon: 'delete' as const,
						run: onDelete,
						destructive: true
					}
				]
			: [])
	]);
</script>

<MoreMenu {actions} label={m.compose_post_settings()} />
