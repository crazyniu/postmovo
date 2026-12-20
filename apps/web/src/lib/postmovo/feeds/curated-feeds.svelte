<script lang="ts">
	// PostMovo fork: suggested feeds by topic, added in one click.
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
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
	<h2 id="curated-feeds-title" class="text-sm font-semibold">{m.postmovo_feeds_suggested()}</h2>
	<div class="flex flex-wrap gap-1.5" role="group" aria-label={m.postmovo_feeds_suggested()}>
		{#each topics as option (option)}
			<button
				type="button"
				aria-pressed={topic === option}
				class={[
					'min-h-8 rounded-full border px-3 text-sm transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none [@media(pointer:coarse)]:min-h-11',
					topic === option
						? 'border-primary bg-primary/10 font-medium text-primary'
						: 'text-muted-foreground hover:text-foreground'
				]}
				onclick={() => (topic = option)}>{topicLabels.get(option)?.()}</button
			>
		{/each}
	</div>
	<ul class="divide-y rounded-lg border">
		{#each feeds as feed (feed.url)}
			{@const isFollowed = followed.has(feedKey(feed.url))}
			<li class="flex min-h-14 items-center gap-3 px-3 py-2">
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
