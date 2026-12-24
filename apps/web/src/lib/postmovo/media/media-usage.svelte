<script lang="ts">
	// Which posts and designs use a file. A post opens on its own page.
	import { Button } from '@openpost/ui/components/button';
	import { Panel } from '@openpost/ui/components/panel';
	import { Skeleton } from '@openpost/ui/components/skeleton';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { mediaUsageQueryOptions } from '@openpost/query-catalog';
	import { createQuery } from '@tanstack/svelte-query';
	import { resolveAppPath } from '#lib/app-path.ts';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import {
		mediaUsageKindLabel,
		mediaUsageStatusLabel,
		normalizeMediaUsage,
		type MediaUsage
	} from '#lib/media-presentation.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { mediaQueryAPI } from '#lib/query/media.ts';

	let {
		workspaceId,
		mediaId,
		timeZone
	}: { workspaceId: string; mediaId: string; timeZone: string } = $props();

	const query = createQuery(() => ({
		...mediaUsageQueryOptions(mediaQueryAPI, workspaceId, mediaId),
		enabled: Boolean(workspaceId && mediaId)
	}));
	const usages = $derived((query.data?.usage ?? []).map(normalizeMediaUsage));
	const moment = $derived(
		new Intl.DateTimeFormat(getLocaleTag(), { timeZone, dateStyle: 'medium', timeStyle: 'short' })
	);
	const about = (usage: MediaUsage) =>
		[
			mediaUsageKindLabel(usage.kind),
			usage.status && mediaUsageStatusLabel(usage.status),
			usage.scheduled_at && moment.format(new Date(usage.scheduled_at))
		]
			.filter(Boolean)
			.join(' · ');
</script>

{#snippet row(usage: MediaUsage)}
	<span class="min-w-0 flex-1">
		<span class="block truncate font-medium"
			><bdi>{usage.label || usage.content || m.common_untitled_post()}</bdi></span
		>
		<span class="block text-muted-foreground first-letter:uppercase">{about(usage)}</span>
	</span>
{/snippet}

<Panel title={m.media_used_by()} data-testid="media-usage">
	{#if query.isError}
		<InlineNotice tone="error" message={toUserMessage(query.error, m.media_usage_load_failed())}>
			{#snippet actions()}
				<Button variant="outline" onclick={() => void query.refetch()}>{m.common_retry()}</Button>
			{/snippet}
		</InlineNotice>
	{:else if query.isPending}
		<Skeleton class="h-9 w-full" />
	{:else if usages.length}
		<ul data-slot="choice-list" data-plain>
			{#each usages as usage (`${usage.kind}-${usage.id}`)}
				<li>
					{#if usage.kind === 'publication'}
						<a
							data-slot="choice"
							href={resolveAppPath(`/publications/${encodeURIComponent(usage.id)}`)}
						>
							{@render row(usage)}
							<ThemeIcon role="chevron-right" class="size-4 text-muted-foreground" />
						</a>
					{:else}
						<div data-slot="choice">{@render row(usage)}</div>
					{/if}
				</li>
			{/each}
		</ul>
	{:else}
		<p class="text-muted-foreground">{m.media_usage_empty()}</p>
	{/if}
</Panel>
