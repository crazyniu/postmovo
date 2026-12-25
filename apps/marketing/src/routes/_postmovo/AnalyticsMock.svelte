<script lang="ts">
	import ChannelTile from './ChannelTile.svelte';
	import { countUp, play } from './motion';

	// Analytics with sample numbers. Drawn in HTML and SVG.
	let { platform = 'youtube' }: { platform?: string } = $props();
	const stats = [
		{ label: 'Views', value: '48.2K', change: '+18%' },
		{ label: 'Engagement', value: '6.4%', change: '+1.2 pt' },
		{ label: 'Followers', value: '+912', change: '+9%' }
	];
	// Where the reading rests, and what the sample says there. While the card around the sample is
	// pointed at, the reading follows the pointer along the line.
	const rest = 0.75;
	const days = 30;
	const read = (x: number, y: number) => ({
		left: x * 100,
		top: (y / 110) * 100,
		label: x === rest ? 'Best post' : `Dec ${Math.round(x * (days - 1)) + 1}`,
		views: `${((110 - y) * 0.1455).toFixed(1)}K views`
	});
	let reading = $state(read(rest, 22));

	function scrub(node: HTMLElement) {
		const card = node.closest<HTMLElement>('.pm-card');
		const path = node.querySelector<SVGPathElement>('.pm-ana-line');
		const chart = node.querySelector<SVGElement>('svg');
		if (!card || !path || !chart || !matchMedia('(hover: hover)').matches) return;
		// The line always runs forward, so a point of it can be looked up by its share of the width.
		const length = path.getTotalLength();
		const points = Array.from({ length: 121 }, (_, index) =>
			path.getPointAtLength((index / 120) * length)
		);
		const heightAt = (x: number) => {
			const next = points.findIndex((point) => point.x >= x * 320);
			const to = points[Math.max(next, 1)];
			const from = points[Math.max(next, 1) - 1];
			if (!to || !from) return 22;
			const share = (x * 320 - from.x) / (to.x - from.x || 1);
			return from.y + (to.y - from.y) * Math.min(1, Math.max(0, share));
		};
		let at = rest;
		let target = rest;
		let frame = 0;
		const step = () => {
			at += (target - at) * 0.16;
			if (Math.abs(target - at) < 0.001) at = target;
			reading = read(at, heightAt(at));
			frame = at === target ? 0 : requestAnimationFrame(step);
		};
		const wake = () => {
			frame ||= requestAnimationFrame(step);
		};
		const move = (event: PointerEvent) => {
			const box = chart.getBoundingClientRect();
			target = Math.min(0.94, Math.max(0.1, (event.clientX - box.left) / box.width));
			wake();
		};
		const leave = () => {
			target = rest;
			wake();
		};
		card.addEventListener('pointermove', move);
		card.addEventListener('pointerleave', leave);
		return {
			destroy() {
				cancelAnimationFrame(frame);
				card.removeEventListener('pointermove', move);
				card.removeEventListener('pointerleave', leave);
			}
		};
	}
	const line = 'M0 92 C 30 80, 50 96, 80 70 S 130 40, 160 58 S 210 30, 240 22 S 290 36, 320 12';
</script>

<div class="pm-ana pm-window" aria-hidden="true" use:play use:scrub>
	<div class="pm-ana-head">
		<b><ChannelTile {platform} size={18} />Analytics</b><span>Last 30 days</span>
	</div>
	<div class="pm-ana-stats">
		{#each stats as stat (stat.label)}
			<div>
				<span>{stat.label}</span><b use:countUp>{stat.value}</b><em>{stat.change}</em>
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
			<path class="pm-ana-area" d="{line} L 320 110 L 0 110 Z" fill="url(#pm-ana-fill)" />
			<path
				class="pm-ana-line"
				d={line}
				pathLength="1"
				fill="none"
				stroke="#c084fc"
				stroke-width="2.5"
			/>
			<path
				class="pm-ana-prev"
				d="M0 100 C 40 96, 70 98, 110 88 S 170 84, 210 70 S 280 74, 320 60"
				fill="none"
				stroke="#d65cfb"
				stroke-width="2"
				stroke-dasharray="4 5"
			/>
		</svg>
		<!-- The same box as the drawing, so percentages of it are places on the line. -->
		<div class="pm-ana-read" style:--x="{reading.left}%" style:--y="{reading.top}%">
			<i class="pm-ana-rule"></i>
			<i class="pm-ana-dot"></i>
			<div class="pm-ana-tip"><span>{reading.label}</span><b>{reading.views}</b></div>
		</div>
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
		top: max(calc(var(--y) - 14px), 0px);
		right: calc(100% - var(--x) + 14px);
		background: #fff;
		color: #111;
		border-radius: 8px;
		padding: 5px 9px;
		display: grid;
		font-size: 10px;
		line-height: 1.3;
		white-space: nowrap;
		font-variant-numeric: tabular-nums;
	}
	.pm-ana-read {
		position: absolute;
		inset: 12px 10px 6px;
	}
	.pm-ana-rule {
		position: absolute;
		inset-block: var(--y) 0;
		left: var(--x);
		width: 1px;
		background: linear-gradient(rgb(255 255 255 / 0.5), transparent);
		opacity: 0;
		transition: opacity 0.3s;
	}
	:global([data-on]) .pm-ana-rule {
		opacity: 1;
	}
	.pm-ana-tip b {
		font-size: 14px;
	}
	/* Plays once on screen: the line draws itself (its length is 1), the area and last period's
	   line fade in behind it, then the best-post dot and its tip pop. Numbers count up. */
	.pm-ana:global([data-armed]) .pm-ana-line {
		stroke-dasharray: 1;
	}
	.pm-ana:global([data-armed]:not([data-seen])) .pm-ana-line {
		stroke-dashoffset: 1;
	}
	.pm-ana:global([data-armed]:not([data-seen])) .pm-ana-area,
	.pm-ana:global([data-armed]:not([data-seen])) .pm-ana-prev,
	.pm-ana:global([data-armed]:not([data-seen])) .pm-ana-dot,
	.pm-ana:global([data-armed]:not([data-seen])) .pm-ana-tip {
		opacity: 0;
	}
	.pm-ana:global([data-seen]) .pm-ana-line {
		animation: pm-ana-draw 1.4s var(--pm-ease) 0.2s both;
	}
	.pm-ana:global([data-seen]) .pm-ana-prev {
		animation: pm-fade 0.7s var(--pm-ease) 0.3s both;
	}
	.pm-ana:global([data-seen]) .pm-ana-area {
		animation: pm-fade 0.8s var(--pm-ease) 1.1s both;
	}
	.pm-ana-dot {
		position: absolute;
		left: calc(var(--x) - 6px);
		top: calc(var(--y) - 6px);
		width: 12px;
		height: 12px;
		border-radius: 50%;
		background: #fff;
		box-shadow: 0 0 0 5px rgb(192 132 252 / 0.3);
	}
	.pm-ana:global([data-seen]) .pm-ana-dot {
		animation: pm-pop 0.45s var(--pm-spring) 1.5s both;
	}
	.pm-ana:global([data-seen]) .pm-ana-tip {
		animation: pm-pop 0.45s var(--pm-spring) 1.65s both;
	}
	@keyframes pm-ana-draw {
		from {
			stroke-dashoffset: 1;
		}
	}
</style>
