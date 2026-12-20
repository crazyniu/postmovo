<script lang="ts">
	import ChannelTile from './ChannelTile.svelte';

	// Insights with sample numbers. Drawn in HTML and SVG.
	let { platform = 'youtube' }: { platform?: string } = $props();
	const stats = [
		{ label: 'Views', value: '48.2K', change: '+18%' },
		{ label: 'Engagement', value: '6.4%', change: '+1.2 pt' },
		{ label: 'Followers', value: '+912', change: '+9%' }
	];
	const line = 'M0 92 C 30 80, 50 96, 80 70 S 130 40, 160 58 S 210 30, 240 22 S 290 36, 320 12';
</script>

<div class="pm-ana pm-window" aria-hidden="true">
	<div class="pm-ana-head">
		<b><ChannelTile {platform} size={18} />Insights</b><span>Last 30 days</span>
	</div>
	<div class="pm-ana-stats">
		{#each stats as stat (stat.label)}
			<div>
				<span>{stat.label}</span><b>{stat.value}</b><em>{stat.change}</em>
			</div>
		{/each}
	</div>
	<div class="pm-ana-chart">
		<svg viewBox="0 0 320 110" preserveAspectRatio="none">
			<defs>
				<linearGradient id="pm-ana-fill" x1="0" x2="0" y1="0" y2="1">
					<stop offset="0" stop-color="#612bd3" stop-opacity="0.45" />
					<stop offset="1" stop-color="#612bd3" stop-opacity="0" />
				</linearGradient>
			</defs>
			<path d="{line} L 320 110 L 0 110 Z" fill="url(#pm-ana-fill)" />
			<path d={line} fill="none" stroke="#c084fc" stroke-width="2.5" />
			<path
				d="M0 100 C 40 96, 70 98, 110 88 S 170 84, 210 70 S 280 74, 320 60"
				fill="none"
				stroke="#d65cfb"
				stroke-width="2"
				stroke-dasharray="4 5"
			/>
			<circle cx="240" cy="22" r="5" fill="#fff" />
		</svg>
		<div class="pm-ana-tip"><span>Best post</span><b>12.8K views</b></div>
	</div>
</div>

<style>
	.pm-ana {
		background: #111;
		padding: 16px;
		display: grid;
		gap: 14px;
		text-align: start;
	}
	.pm-ana-head {
		display: flex;
		justify-content: space-between;
		align-items: center;
	}
	.pm-ana-head b {
		display: flex;
		align-items: center;
		gap: 8px;
		font-size: 14px;
	}
	.pm-ana-head span {
		font-size: 11.5px;
		color: #d8b4fe;
		background: rgb(97 43 211 / 0.28);
		border-radius: 999px;
		padding: 3px 10px;
	}
	.pm-ana-stats {
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		gap: 8px;
	}
	.pm-ana-stats div {
		background: #1c1c1c;
		border-radius: 10px;
		padding: 10px;
		display: grid;
		gap: 2px;
	}
	.pm-ana-stats span {
		font-size: 11px;
		color: var(--pm-muted);
	}
	.pm-ana-stats b {
		font-size: 20px;
		letter-spacing: -0.02em;
	}
	.pm-ana-stats em {
		font-style: normal;
		font-size: 11px;
		color: #c084fc;
		font-weight: 700;
	}
	.pm-ana-chart {
		position: relative;
		background: #1c1c1c;
		border-radius: 10px;
		padding: 12px 10px 6px;
	}
	.pm-ana-chart svg {
		width: 100%;
		height: 120px;
		display: block;
	}
	.pm-ana-tip {
		position: absolute;
		top: 8px;
		inset-inline-end: 28%;
		background: #fff;
		color: #111;
		border-radius: 8px;
		padding: 5px 9px;
		display: grid;
		font-size: 10px;
		line-height: 1.3;
	}
	.pm-ana-tip b {
		font-size: 14px;
	}
</style>
