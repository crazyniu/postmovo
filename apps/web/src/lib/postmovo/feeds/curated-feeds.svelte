<script lang="ts">
	// Suggested feeds by topic, added in one click.
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import FormSection from '../kit/form-section.svelte';
	import PickMenu from '../kit/pick-menu.svelte';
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

<FormSection label={m.postmovo_feeds_suggested()} testId="curated-feeds">
	{#snippet aside()}
		<PickMenu
			label={m.postmovo_feeds_suggested()}
			value={topic}
			options={topics.map((value) => ({ value, label: topicLabels.get(value)?.() ?? '' }))}
			onpick={(next) => (topic = next)}
		/>
	{/snippet}
	<ul data-slot="choice-list" class="bg-card">
		{#each feeds as feed (feed.url)}
			<li>
				<div data-slot="choice">
					<span class="min-w-0 flex-1">
						<span class="block truncate font-medium">{feed.name}</span>
						<span class="block truncate text-muted-foreground" dir="ltr"
							>{new URL(feed.url).host.replace(/^www\./, '')}</span
						>
					</span>
					{#if followed.has(feedKey(feed.url))}
						<span class="inline-flex items-center gap-1 text-muted-foreground">
							<ThemeIcon role="check" class="size-4" />{m.preview_following()}
						</span>
					{:else}
						<Button
							variant="outline"
							size="sm"
							disabled={adding !== ''}
							aria-busy={adding === feed.url}
							aria-label={m.postmovo_feeds_add_named({ name: feed.name })}
							onclick={() => onadd(feed.url)}>{m.common_add()}</Button
						>
					{/if}
				</div>
			</li>
		{/each}
	</ul>
</FormSection>
