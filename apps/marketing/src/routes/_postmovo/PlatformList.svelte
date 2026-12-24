<script lang="ts">
	import ChannelTile from './ChannelTile.svelte';
	import { reveal } from './motion';
	import { assistantChannels, channelName, docsLinks } from './site';

	// Every network an assistant can publish to, as a grid of links to its channel page, and what
	// holds for YouTube.
	const open = assistantChannels.filter((channel) => channel.live).length;
</script>

<ul class="pm-plist" use:reveal>
	{#each assistantChannels as channel (channel.slug)}
		<li>
			<a href="/channels/{channel.slug}">
				<ChannelTile platform={channel.slug} size={26} />
				<span>{channelName(channel)}</span>
				{#if channel.live}<i class="pm-plist-live" aria-hidden="true"></i><span class="sr-only"
						>(available now)</span
					>{/if}
			</a>
		</li>
	{/each}
</ul>
<p class="pm-plist-note" use:reveal={{ delay: 100 }}>
	<i class="pm-plist-live" aria-hidden="true"></i>{open} of them are open today; the others open as each
	network approves our app.
</p>
<p class="pm-plist-youtube" use:reveal={{ delay: 160 }}>
	<ChannelTile platform="youtube" size={26} />
	<span
		>On YouTube, your AI only prepares drafts. You approve every upload in PostMovo, and your
		YouTube comments, numbers and channel details stay there. <a href={docsLinks.youtube}
			>How approval works</a
		></span
	>
</p>

<style>
	.pm-plist {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(6, 1fr);
		gap: 8px;
	}
	.pm-plist a {
		display: flex;
		align-items: center;
		gap: 10px;
		min-height: 44px;
		padding: 8px 12px 8px 8px;
		border-radius: 10px;
		background: var(--pm-card);
		border: 1px solid var(--pm-line);
		color: var(--pm-fg);
		text-decoration: none;
		font-size: 14px;
		transition:
			border-color 0.15s,
			background-color 0.15s;
	}
	.pm-plist a :global(.pm-tile) {
		transition: transform 0.3s var(--pm-spring);
	}
	.pm-plist a:hover {
		border-color: var(--pm-line-strong);
	}
	@media (hover: hover) {
		.pm-plist a:hover {
			background: #1f1f1f;
		}
		.pm-plist a:hover :global(.pm-tile) {
			transform: scale(1.12) rotate(-4deg);
		}
	}
	.pm-plist span:not(.sr-only) {
		flex: 1;
		min-width: 0;
	}
	.pm-plist-live {
		display: inline-block;
		width: 7px;
		height: 7px;
		flex: none;
		border-radius: 50%;
		background: var(--pm-ok);
	}
	.pm-plist-note {
		margin-top: 16px;
		font-size: 13.5px;
		color: var(--pm-muted);
	}
	.pm-plist-note .pm-plist-live {
		margin-inline-end: 8px;
		translate: 0 -1px;
	}
	.pm-plist-youtube {
		display: flex;
		align-items: center;
		gap: 14px;
		width: fit-content;
		max-width: 760px;
		margin: 22px auto 0;
		padding: 14px 20px;
		border: 1px solid var(--pm-line);
		border-radius: var(--pm-radius);
		font-size: 15px;
		line-height: 1.5;
	}
	.pm-plist-youtube a {
		text-decoration: underline;
		text-underline-offset: 3px;
	}
	@media (max-width: 1000px) {
		.pm-plist {
			grid-template-columns: repeat(4, 1fr);
		}
	}
	@media (max-width: 640px) {
		.pm-plist {
			grid-template-columns: repeat(2, 1fr);
		}
	}
</style>
