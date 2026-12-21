<script lang="ts">
	import TopicPill from './TopicPill.svelte';
	import { reveal } from './motion';
	import { listedTopics } from './site';

	// The blog topics that have a page worth visiting, under articles and on the blog's own pages.
	let { headingLevel = 2 }: { headingLevel?: 2 | 3 } = $props();
</script>

<section class="pm-topics" aria-labelledby="pm-topics-title">
	<div class="pm-wrap" use:reveal>
		<div class="pm-topics-head">
			<svelte:element this={`h${headingLevel}`} id="pm-topics-title">Browse by topic</svelte:element
			>
			<a href="/blog">All posts</a>
		</div>
		<ul>
			{#each listedTopics as topic (topic.slug)}
				<li><TopicPill {topic} link size="md" /></li>
			{/each}
		</ul>
	</div>
</section>

<style>
	.pm-topics {
		padding-block: 20px 90px;
	}
	.pm-topics-head {
		display: flex;
		align-items: baseline;
		flex-wrap: wrap;
		gap: 8px 28px;
		margin-bottom: 28px;
	}
	.pm-topics-head :is(h2, h3) {
		font-size: clamp(28px, 3vw, 38px);
		letter-spacing: -0.02em;
	}
	.pm-topics-head a {
		color: var(--pm-fg);
		font-size: 17px;
		text-underline-offset: 4px;
	}
	.pm-topics ul {
		display: flex;
		flex-wrap: wrap;
		gap: 14px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
</style>
