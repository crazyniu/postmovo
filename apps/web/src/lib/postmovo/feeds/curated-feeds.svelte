<script lang="ts">
	// PostMovo fork: suggested feeds by topic, added in one click.
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import Segmented from '../segmented.svelte';
	import { curatedFeeds, feedKey, type CuratedTopic } from './curated.ts';

	let {
		followed,
		adding,
		onadd
	}: {
		/** `feedKey`s of the feeds the workspace follows. */
		followed: ReadonlySet<string>;
		/** The address being added, if any. */
		adding: string;
		onadd: (url: string) => void;
	} = $props();

	const topicLabels = new Map<CuratedTopic, () => string>([
		['startups', m.postmovo_feeds_topic_startups],
		['marketing', m.postmovo_feeds_topic_marketing],
		['creators', m.postmovo_feeds_topic_creators],
		['tech', m.postmovo_feeds_topic_tech],
		['design', m.media_design],
		['games', m.postmovo_feeds_topic_games]
	]);
	const topics = [...curatedFeeds.keys()];
	let topic = $state<CuratedTopic>('startups');
	const feeds = $derived(curatedFeeds.get(topic) ?? []);
</script>

<section class="grid gap-3" aria-labelledby="curated-feeds-title" data-testid="curated-feeds">
	<h2 id="curated-feeds-title" class="font-semibold">{m.postmovo_feeds_suggested()}</h2>
	<div class="-mx-1 no-scrollbar overflow-x-auto px-1">
		<Segmented
			value={topic}
			options={topics.map((option) => ({
				value: option,
				label: topicLabels.get(option)?.() ?? ''
			}))}
			label={m.postmovo_feeds_suggested()}
			onchange={(next) => (topic = next)}
		/>
	</div>
	<ul class="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-3">
		{#each feeds as feed (feed.url)}
			{@const isFollowed = followed.has(feedKey(feed.url))}
			<li class="flex min-h-14 items-center gap-3 rounded-xl border bg-card px-4 py-3">
				<span class="min-w-0 flex-1">
					<span class="block truncate text-sm font-medium">{feed.name}</span>
					<span class="block truncate text-xs text-muted-foreground" dir="ltr"
						>{new URL(feed.url).host.replace(/^www\./, '')}</span
					>
				</span>
				{#if isFollowed}
					<span class="inline-flex items-center gap-1 text-sm text-muted-foreground">
						<ThemeIcon role="check" class="size-4" />{m.preview_following()}
					</span>
				{:else}
					<Button
						variant="outline"
						size="sm"
						disabled={adding !== ''}
						aria-busy={adding === feed.url}
						aria-label={m.postmovo_feeds_add_named({ name: feed.name })}
						onclick={() => onadd(feed.url)}
					>
						<ThemeIcon role="add" class="size-4" />{m.common_add()}
					</Button>
				{/if}
			</li>
		{/each}
	</ul>
</section>
