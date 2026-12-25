<script lang="ts">
	// PostMovo fork: the Posts page's details drawer over Insights, for a post
	// Insights knows by its id. The reader keeps their place in the report.
	import { createQuery } from '@tanstack/svelte-query';
	import {
		publicationDetailQueryOptions,
		workspaceAccountsQueryOptions
	} from '@openpost/query-catalog';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { publicationStatusLabel } from '#lib/publication-status.ts';
	import { queryAPI } from '#lib/query/api.ts';
	import { showToast } from '#lib/toast.ts';
	import { timeLocale } from '../preferences/personal.svelte.ts';
	import { offNetworkStatus } from '../publish/network-deletion.ts';
	import PostDrawer from '../publish/post-drawer.svelte';
	import { postDate, postTone, type PostRow } from '../publish/post-views.ts';
	import type { Publication } from '../publish/queue.ts';

	let {
		workspaceId,
		timeZone,
		canRefresh
	}: { workspaceId: string; timeZone: string; canRefresh: boolean } = $props();

	let shown = $state(false);
	let postId = $state('');
	/** The list it was opened from, for the way to the next post. */
	let listed = $state.raw<readonly string[]>([]);

	export function open(id: string, ids: readonly string[]) {
		postId = id;
		// A post on several channels is listed once for each.
		listed = [...new Set(ids)];
		shown = true;
	}

	const detail = createQuery(() => ({
		...publicationDetailQueryOptions(queryAPI, workspaceId, postId),
		enabled: shown && postId !== ''
	}));
	const accountsQuery = createQuery(() => ({
		...workspaceAccountsQueryOptions(queryAPI, workspaceId),
		enabled: shown
	}));
	const accountByID = $derived(
		new Map((accountsQuery.data ?? []).map((account) => [account.id, account]))
	);
	const row = $derived.by((): PostRow<Publication> | null => {
		const publication = detail.data;
		if (!publication) return null;
		const sent = (publication.renditions ?? []).filter((item) => item.status === 'published');
		const gone = publication.status === 'published' ? offNetworkStatus(sent) : '';
		return {
			publication,
			channels: [],
			status: gone || publicationStatusLabel(publication.status),
			tone: gone ? 'secondary' : postTone(publication.status),
			at: postDate(publication),
			error: '',
			warning: ''
		};
	});
	$effect(() => {
		if (!shown || !detail.isError || detail.data) return;
		showToast(toUserMessage(detail.error, m.load_failed_publication()), 'error');
		shown = false;
	});

	function step(offset: number) {
		const id = listed[listed.indexOf(postId) + offset];
		return id ? () => (postId = id) : undefined;
	}
	function formatDateTime(at: string | undefined) {
		if (!at) return '';
		return new Date(at).toLocaleString(timeLocale(), {
			month: 'short',
			day: 'numeric',
			hour: 'numeric',
			minute: '2-digit',
			timeZone
		});
	}
</script>

<PostDrawer
	bind:open={shown}
	{row}
	{workspaceId}
	{accountByID}
	{formatDateTime}
	{canRefresh}
	previous={step(-1)}
	next={step(1)}
/>
