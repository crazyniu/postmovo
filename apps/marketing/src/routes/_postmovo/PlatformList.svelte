<script lang="ts">
	import ChannelTile from './ChannelTile.svelte';
	import { channelList, channelName } from './site';

	// Every network a customer can connect, as a grid of links to its channel page.
	const live = channelList.filter((channel) => channel.live).map(channelName);
</script>

<ul class="pm-plist">
	{#each channelList as channel (channel.slug)}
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
<p class="pm-plist-note">
	<i class="pm-plist-live" aria-hidden="true"></i>{live.join(', ').replace(/, ([^,]*)$/, ' and $1')}
	are open today; the others open as each network approves our app.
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
		transition: border-color 0.15s;
	}
	.pm-plist a:hover {
		border-color: var(--pm-line-strong);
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
