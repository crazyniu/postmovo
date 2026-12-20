<script lang="ts">
	import { formatDate } from './site';

	// Author and date under a post title. Every post is by the PostMovo team for now.
	let { date, size = 'md' }: { date: string; size?: 'sm' | 'md' } = $props();
</script>

<span class="pm-byline" class:pm-byline--sm={size === 'sm'}>
	<span class="pm-byline-avatar" aria-hidden="true"
		><img src="/assets/brand/logo-dark.svg" alt="" width="16" height="16" /></span
	>
	<span>PostMovo team</span>
	<i aria-hidden="true"></i>
	<time datetime={date}>{formatDate(date)}</time>
</span>

<style>
	.pm-byline {
		display: inline-flex;
		align-items: center;
		gap: 10px;
		font-size: 16px;
		color: var(--pm-fg);
	}
	.pm-byline--sm {
		font-size: 13.5px;
		gap: 8px;
	}
	.pm-byline-avatar {
		display: grid;
		place-items: center;
		width: 26px;
		height: 26px;
		border-radius: 50%;
		background: #2a2a2a;
		flex: none;
	}
	.pm-byline--sm .pm-byline-avatar {
		width: 22px;
		height: 22px;
	}
	.pm-byline-avatar img {
		width: 62%;
		height: 62%;
	}
	.pm-byline i {
		width: 1px;
		height: 14px;
		background: rgb(255 255 255 / 0.25);
		margin-inline: 4px;
	}
</style>
