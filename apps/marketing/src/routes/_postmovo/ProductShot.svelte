<script lang="ts">
	import Check from '@lucide/svelte/icons/check';
	import Clock from '@lucide/svelte/icons/clock';
	import PlatformTile from './PlatformTile.svelte';

	// Illustration of the Publish page with sample channels and posts.
	const sidebar = [
		{ initials: 'LG', color: '#0E9F8E', platform: 'youtube', name: 'Littlejoy Games', count: 4 },
		{ initials: 'LK', color: '#F59E0B', platform: 'youtube', name: 'Littlejoy Kids', count: 2 },
		{ initials: 'DV', color: '#6366F1', platform: 'youtube', name: 'Dev Diaries', count: 1 },
		{ initials: 'LJ', color: '#E0A100', platform: 'tiktok', name: 'littlejoy_games', count: 3 },
		{ initials: 'LJ', color: '#E0A100', platform: 'instagram', name: 'littlejoygames', count: 2 },
		{ initials: 'LJ', color: '#2563EB', platform: 'facebook', name: 'Littlejoy Games', count: 1 }
	];
	const posts = [
		{
			time: '9:00 AM',
			thumb: 'linear-gradient(135deg,#FFB86B,#FF6B6B)',
			title: 'Level 40 is finally beatable — here’s how',
			meta: 'Short · Public',
			status: 'published'
		},
		{
			time: '12:30 PM',
			thumb: 'linear-gradient(135deg,#7CC4FF,#4F7BFF)',
			title: 'Devlog #12: new animals, new music',
			meta: 'Video · Public',
			status: 'scheduled'
		},
		{
			time: '6:00 PM',
			thumb: 'linear-gradient(135deg,#9BE7C4,#38B48B)',
			title: 'Which bird would you sort first?',
			meta: 'Short · Unlisted until 6 PM',
			status: 'queued'
		}
	] as const;
</script>

<figure class="pm-shot" aria-label="The PostMovo queue for a YouTube channel, with sample posts">
	<div class="pm-shot-bar" aria-hidden="true">
		<i></i><i></i><i></i><span>app.postmovo.com</span>
	</div>
	<div class="pm-shot-body" aria-hidden="true">
		<aside>
			<div class="pm-shot-label">Channels</div>
			{#each sidebar as channel, index (index)}
				<div class="pm-shot-channel" data-active={index === 0 ? '' : undefined}>
					<span class="pm-shot-avatar">
						<span style:background={channel.color}>{channel.initials}</span>
						<PlatformTile platform={channel.platform} size={14} />
					</span>
					{channel.name}<span class="pm-shot-count">{channel.count}</span>
				</div>
			{/each}
		</aside>
		<div class="pm-shot-main">
			<div class="pm-shot-head">
				<b>Littlejoy Games</b>
				<PlatformTile platform="youtube" size={18} />
				<span class="pm-shot-seg"><span data-on>Queue</span><span>Calendar</span></span>
			</div>
			<div class="pm-shot-day">Today · Thursday, Dec 18</div>
			{#each posts as post (post.time)}
				<div class="pm-shot-post">
					<span class="pm-shot-time">{post.time}</span>
					<div class="pm-shot-text">
						<span class="pm-shot-thumb" style:background={post.thumb}></span>
						<div>
							<b>{post.title}</b>
							<small><PlatformTile platform="youtube" size={14} />{post.meta}</small>
						</div>
					</div>
					{#if post.status === 'published'}
						<span class="pm-chip pm-chip--ok"><Check />Published</span>
					{:else if post.status === 'scheduled'}
						<span class="pm-chip pm-chip--scheduled"><Clock />Scheduled</span>
					{:else}
						<span class="pm-chip"><Clock />Queued</span>
					{/if}
				</div>
			{/each}
		</div>
	</div>
</figure>

<style>
	.pm-shot {
		margin: 52px auto 0;
		max-width: 1040px;
		border: 1px solid var(--pm-line);
		border-radius: 16px;
		background: var(--pm-card);
		box-shadow:
			0 30px 80px -24px color-mix(in oklab, var(--pm-brand) 35%, transparent),
			0 4px 14px rgb(20 40 90 / 0.06);
		overflow: hidden;
		text-align: start;
		font-size: 13.5px;
	}
	.pm-shot-bar {
		height: 38px;
		border-bottom: 1px solid var(--pm-line);
		display: flex;
		align-items: center;
		gap: 7px;
		padding: 0 14px;
		background: var(--pm-section);
	}
	.pm-shot-bar i {
		width: 10px;
		height: 10px;
		border-radius: 50%;
		background: var(--pm-line);
	}
	.pm-shot-bar span {
		margin-inline-start: 14px;
		font-size: 12px;
		color: var(--pm-muted);
		background: var(--pm-bg);
		border-radius: 6px;
		padding: 2px 10px;
	}
	.pm-shot-body {
		display: grid;
		grid-template-columns: 220px 1fr;
		min-height: 400px;
	}
	aside {
		border-inline-end: 1px solid var(--pm-line);
		padding: 16px 12px;
		background: var(--pm-section);
	}
	.pm-shot-label {
		font-size: 11.5px;
		color: var(--pm-muted);
		font-weight: 600;
		text-transform: uppercase;
		letter-spacing: 0.04em;
		padding: 6px 8px;
	}
	.pm-shot-channel {
		display: flex;
		align-items: center;
		gap: 9px;
		padding: 7px 8px;
		border-radius: 8px;
	}
	.pm-shot-channel[data-active] {
		background: color-mix(in oklab, var(--pm-fg) 7%, transparent);
		font-weight: 600;
	}
	.pm-shot-count {
		margin-inline-start: auto;
		color: var(--pm-muted);
		font-size: 12px;
		font-weight: 400;
	}
	.pm-shot-avatar {
		position: relative;
		width: 26px;
		height: 26px;
		flex: none;
	}
	.pm-shot-avatar > span:first-child {
		width: 26px;
		height: 26px;
		border-radius: 50%;
		display: grid;
		place-items: center;
		font-size: 10px;
		font-weight: 700;
		color: #fff;
	}
	.pm-shot-avatar :global(.pm-tile) {
		position: absolute;
		inset-inline-end: -3px;
		bottom: -3px;
		outline: 2px solid var(--pm-section);
	}
	.pm-shot-main {
		padding: 20px 24px;
	}
	.pm-shot-head {
		display: flex;
		align-items: center;
		gap: 10px;
		font-size: 17px;
	}
	.pm-shot-seg {
		display: inline-flex;
		border: 1px solid var(--pm-line);
		border-radius: 9px;
		padding: 3px;
		gap: 2px;
		font-size: 12.5px;
		margin-inline-start: auto;
	}
	.pm-shot-seg span {
		padding: 3px 10px;
		border-radius: 6px;
	}
	.pm-shot-seg span[data-on] {
		background: var(--pm-soft);
		color: var(--pm-soft-ink);
		font-weight: 600;
	}
	.pm-shot-day {
		color: var(--pm-muted);
		font-size: 13px;
		margin-top: 14px;
		font-weight: 600;
	}
	.pm-shot-post {
		display: grid;
		grid-template-columns: 70px 1fr auto;
		gap: 14px;
		align-items: center;
		border: 1px solid var(--pm-line);
		border-radius: 12px;
		padding: 12px 14px;
		margin-top: 12px;
	}
	.pm-shot-time {
		font-weight: 600;
		font-size: 13px;
	}
	.pm-shot-text {
		display: flex;
		gap: 12px;
		align-items: center;
		min-width: 0;
	}
	.pm-shot-text > div {
		min-width: 0;
	}
	.pm-shot-thumb {
		width: 46px;
		height: 46px;
		border-radius: 8px;
		flex: none;
	}
	.pm-shot-text b {
		display: block;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.pm-shot-text small {
		color: var(--pm-muted);
		font-size: 12px;
		display: flex;
		gap: 6px;
		align-items: center;
	}
	@media (max-width: 760px) {
		.pm-shot {
			margin-top: 36px;
		}
		.pm-shot-body {
			grid-template-columns: 1fr;
			min-height: 0;
		}
		aside {
			display: none;
		}
		.pm-shot-main {
			padding: 14px;
		}
		.pm-shot-post {
			grid-template-columns: 1fr;
			gap: 8px;
		}
		.pm-shot-post .pm-chip {
			justify-self: start;
		}
		.pm-shot-time {
			color: var(--pm-muted);
			font-size: 12px;
		}
	}
</style>
