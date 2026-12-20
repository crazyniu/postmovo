<script lang="ts">
	import { topicPath } from './site';

	// A blog topic as a small tinted label. With `link` it goes to the topic's page.
	let {
		topic,
		link = false,
		size = 'sm'
	}: {
		topic: { slug: string; name: string; color: string };
		link?: boolean;
		size?: 'sm' | 'md';
	} = $props();
</script>

{#if link}
	<a class="pm-topic" data-size={size} style:--pm-topic={topic.color} href={topicPath(topic.slug)}
		>{topic.name}</a
	>
{:else}
	<span class="pm-topic" data-size={size} style:--pm-topic={topic.color}>{topic.name}</span>
{/if}

<style>
	.pm-topic {
		display: inline-flex;
		align-items: center;
		padding: 3px 9px;
		border-radius: 6px;
		background: color-mix(in srgb, var(--pm-topic) 18%, transparent);
		color: color-mix(in srgb, var(--pm-topic) 78%, #fff);
		font-size: 13px;
		font-weight: 600;
		line-height: 1.4;
		text-decoration: none;
		white-space: nowrap;
	}
	.pm-topic[data-size='md'] {
		padding: 7px 13px;
		border-radius: 8px;
		font-size: 15px;
	}
	a.pm-topic {
		transition: background 0.15s;
	}
	a.pm-topic:hover {
		background: color-mix(in srgb, var(--pm-topic) 30%, transparent);
	}
	a.pm-topic:focus-visible {
		outline: 2px solid var(--pm-topic);
		outline-offset: 2px;
	}
</style>
