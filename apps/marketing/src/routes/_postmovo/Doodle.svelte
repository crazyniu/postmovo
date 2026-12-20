<script lang="ts">
	// Hand-drawn strokes that decorate headings and heroes. Purely decorative.
	let {
		kind,
		class: className = '',
		color = 'currentColor'
	}: {
		kind:
			| 'underline'
			| 'double'
			| 'scribble'
			| 'squiggle'
			| 'sparkle'
			| 'loop'
			| 'arrow'
			| 'curl'
			| 'circle'
			| 'heart';
		class?: string;
		color?: string;
	} = $props();

	function viewBoxFor(name: typeof kind): string {
		switch (name) {
			case 'underline':
			case 'double':
				return '0 0 300 24';
			case 'scribble':
				return '0 0 300 80';
			case 'squiggle':
				return '0 0 160 160';
			case 'curl':
				return '0 0 140 100';
			case 'circle':
				return '0 0 120 70';
			default:
				return '0 0 100 100';
		}
	}
</script>

<svg
	class="pm-doodle {className}"
	aria-hidden="true"
	fill="none"
	stroke={color}
	stroke-width="3"
	stroke-linecap="round"
	stroke-linejoin="round"
	viewBox={viewBoxFor(kind)}
>
	{#if kind === 'underline'}
		<path d="M4 16 C 70 6, 170 4, 296 12" />
	{:else if kind === 'double'}
		<path d="M6 9 C 80 3, 190 2, 294 7" />
		<path d="M40 19 C 110 14, 200 13, 262 17" />
	{:else if kind === 'scribble'}
		<path d="M4 8 C 90 2, 200 2, 296 6" />
		<path d="M296 6 C 220 14, 120 20, 60 24 C 150 26, 240 28, 270 34 C 200 44, 130 58, 100 76" />
	{:else if kind === 'curl'}
		<path d="M30 6 C 6 20, 8 60, 40 66 C 70 72, 70 30, 46 34 C 24 38, 40 84, 96 78 L 132 74" />
		<path d="M116 62 L 134 74 L 118 88" />
	{:else if kind === 'squiggle'}
		<path
			d="M4 40 C 40 10, 90 20, 70 60 C 55 92, 18 80, 30 58 C 44 32, 98 46, 110 80 C 120 110, 150 110, 156 96"
		/>
	{:else if kind === 'sparkle'}
		<path
			d="M50 6 C 54 36, 64 46, 94 50 C 64 54, 54 64, 50 94 C 46 64, 36 54, 6 50 C 36 46, 46 36, 50 6 Z"
		/>
	{:else if kind === 'loop'}
		<path d="M6 70 C 30 40, 70 20, 60 50 C 52 74, 26 60, 44 40 C 60 22, 86 30, 94 14" />
	{:else if kind === 'arrow'}
		<path d="M8 80 C 30 30, 60 20, 88 26" />
		<path d="M72 14 L 90 26 L 74 40" />
	{:else if kind === 'circle'}
		<path d="M64 6 C 20 4, 4 24, 10 42 C 18 64, 90 68, 110 44 C 124 26, 96 4, 52 10" />
	{:else}
		<path
			d="M50 86 C 18 64, 6 44, 14 28 C 22 12, 44 14, 50 32 C 56 14, 78 12, 86 28 C 94 44, 82 64, 50 86 Z"
		/>
	{/if}
</svg>

<style>
	.pm-doodle {
		display: block;
		pointer-events: none;
	}
</style>
