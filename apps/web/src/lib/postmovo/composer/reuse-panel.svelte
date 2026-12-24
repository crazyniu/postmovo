<script lang="ts">
	// Starts a post from an earlier one or from a template. It lies over the
	// whole composer until something is taken or it is left.
	import { Button } from '@openpost/ui/components/button';
	import * as CardGrid from '@openpost/ui/components/card-grid';
	import * as Toolbar from '@openpost/ui/components/toolbar';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { createQuery } from '@tanstack/svelte-query';
	import { on } from 'svelte/events';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import ListSearch from '#lib/components/list-search.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import LoadMore from '../kit/load-more.svelte';
	import PickMenu from '../kit/pick-menu.svelte';
	import PlatformTile from '../platform-tile.svelte';
	import { createPostDates } from '../publish/post-dates.ts';
	import { createPostLists } from '../publish/post-lists.svelte.ts';
	import PostPicture from '../publish/post-picture.svelte';
	import { postMatchesSearch, searchWords } from '../publish/post-search.ts';
	import { excerptText } from '../publish/post-title.ts';
	import type { Publication } from '../publish/queue.ts';
	import Segmented from '../segmented.svelte';
	import { postTemplatesQueryOptions } from '../templates/api.ts';
	import { catalogTemplates, matchesSearch } from '../templates/templates.ts';

	let {
		workspaceId,
		publicationId,
		timeZone,
		onClose,
		onPost,
		onTemplate
	}: {
		workspaceId: string;
		/** The post being written, which is not offered to itself. */
		publicationId: string;
		timeZone: string;
		onClose: () => void;
		onPost: (publication: Publication) => void;
		onTemplate: (text: string) => void;
	} = $props();

	type Source = 'posts' | 'templates';
	const step = 40;
	let source = $state<Source>('posts');
	let search = $state('');
	let order = $state<'newest' | 'oldest'>('newest');
	let wanted = $state(step);

	const lists = createPostLists(() => workspaceId);
	const dates = $derived(createPostDates(timeZone));
	const dateOf = (post: Publication) => post.scheduled_at || post.created_at;
	const found = $derived.by(() => {
		const words = searchWords(search);
		const turn = order === 'newest' ? -1 : 1;
		return lists.all
			.filter(
				(post) =>
					post.id !== publicationId &&
					(excerptText(post) || post.media?.length) &&
					postMatchesSearch(post, words)
			)
			.sort((a, b) => turn * dateOf(a).localeCompare(dateOf(b)));
	});
	const listed = $derived(found.slice(0, wanted));

	const own = createQuery(() => postTemplatesQueryOptions(workspaceId));
	const templates = $derived(
		[
			...(own.data ?? []).map(({ id, title, body }) => ({ id, title, body })),
			...catalogTemplates.map((template) => ({
				id: template.id,
				title: template.title(),
				body: template.text()
			}))
		].filter(({ title, body }) => matchesSearch(search, title, body))
	);

	const sources = $derived([
		{ value: 'posts' as const, label: m.common_posts() },
		{ value: 'templates' as const, label: m.common_templates() }
	]);
	const orders = $derived([
		{ value: 'newest' as const, label: m.common_newest() },
		{ value: 'oldest' as const, label: m.media_sort_oldest() }
	]);

	// Escape leaves this panel, not the drawer below it.
	function escapes(node: HTMLElement) {
		return on(node, 'keydown', (event) => {
			if (event.key !== 'Escape') return;
			event.preventDefault();
			event.stopPropagation();
			onClose();
		});
	}

	function more() {
		wanted += step;
		if (wanted > found.length) lists.loadMore();
	}
</script>

<div
	class="absolute inset-0 z-20 flex flex-col bg-card"
	{@attach escapes}
	role="region"
	aria-label={m.postmovo_composer_reuse()}
	data-testid="composer-reuse"
>
	<div data-slot="drawer-header">
		<div class="flex items-center gap-2">
			<!-- svelte-ignore a11y_autofocus -->
			<Button
				variant="ghost"
				size="icon-xs"
				autofocus
				aria-label={m.common_back()}
				onclick={onClose}><ThemeIcon role="chevron-left" class="size-4" /></Button
			>
			<h2 class="font-medium">{m.postmovo_composer_reuse()}</h2>
		</div>
	</div>
	<div data-slot="drawer-body">
		<Toolbar.Root>
			<Toolbar.Fill>
				<ListSearch
					label={m.postmovo_composer_reuse_search()}
					clearLabel={m.posts_clear_search()}
					bind:value={search}
					onclear={() => (search = '')}
				/>
			</Toolbar.Fill>
			<Segmented
				value={source}
				options={sources}
				label={m.postmovo_composer_reuse()}
				onchange={(next) => (source = next)}
			/>
			{#if source === 'posts'}
				<PickMenu
					value={order}
					options={orders}
					label={m.common_sort_by()}
					onpick={(next) => (order = next)}
				/>
			{/if}
		</Toolbar.Root>

		{#if source === 'templates'}
			<CardGrid.Root>
				{#each templates as template (template.id)}
					<CardGrid.Item>
						<button
							type="button"
							data-cover
							class="grid gap-1 text-start"
							onclick={() => onTemplate(template.body)}
							data-testid="composer-reuse-template"
						>
							<span class="truncate font-medium">{template.title}</span>
							<span dir="auto" class="line-clamp-4 text-muted-foreground">{template.body}</span>
						</button>
					</CardGrid.Item>
				{/each}
			</CardGrid.Root>
			{#if !templates.length}
				<p class="py-8 text-center text-muted-foreground">{m.postmovo_composer_reuse_none()}</p>
			{/if}
		{:else}
			{#if lists.failed}
				<InlineNotice tone="error" message={m.activity_failed_posts()}>
					{#snippet actions()}
						<Button variant="ghost" size="sm" onclick={() => lists.refetch()}
							>{m.common_retry()}</Button
						>
					{/snippet}
				</InlineNotice>
			{/if}
			<CardGrid.Root>
				{#each listed as post (post.id)}
					<CardGrid.Item>
						<div class="flex min-h-4 flex-wrap gap-1">
							{#each [...new Set((post.renditions ?? []).map((item) => item.platform))] as platform (platform)}
								<PlatformTile {platform} glyph={11} class="size-4 rounded-[3px]" />
							{/each}
						</div>
						<button
							type="button"
							data-cover
							class="flex min-h-16 min-w-0 items-start gap-2.5 text-start"
							onclick={() => onPost(post)}
							data-testid="composer-reuse-post"
						>
							<span dir="auto" class="line-clamp-3 min-w-0 flex-1 break-words"
								>{excerptText(post) || m.common_untitled_post()}</span
							>
							<PostPicture publication={post} size={64} />
						</button>
						<p class="mt-auto text-muted-foreground">{dates.moment(dateOf(post))}</p>
					</CardGrid.Item>
				{/each}
			</CardGrid.Root>
			{#if !listed.length && !lists.failed}
				<p class="py-8 text-center text-muted-foreground" role="status">
					{lists.pending ? m.common_loading() : m.postmovo_composer_reuse_none()}
				</p>
			{/if}
			<LoadMore
				more={wanted < found.length || lists.more}
				loading={lists.loadingMore}
				onmore={more}
			/>
		{/if}
	</div>
</div>
