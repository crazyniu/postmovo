<script lang="ts">
	import { play } from './motion';

	// The name built from square blocks, "post" in violet and "movo" in the logo's coral. It is
	// decoration behind the footer: dim enough to read text over, and hidden from assistive tech.
	// Rows run from the top of the "t" down to the foot of the "p"; # is a block.
	const glyphs = {
		p: ['', '', '####.', '#...#', '#...#', '#...#', '####.', '#....', '#....'],
		o: ['', '', '.###.', '#...#', '#...#', '#...#', '.###.'],
		s: ['', '', '.####', '#....', '.###.', '....#', '####.'],
		t: ['.#..', '.#..', '####', '.#..', '.#..', '.#..', '..##'],
		m: ['', '', '######.', '#..#..#', '#..#..#', '#..#..#', '#..#..#'],
		v: ['', '', '#...#', '#...#', '#...#', '.#.#.', '..#..']
	};
	const word = ['p', 'o', 's', 't', 'm', 'o', 'v', 'o'] as const;
	const rows = 9;
	// Blocks fill most of their cell, so the gaps between them stay visible.
	const block = 0.88;

	let columns = 0;
	const letters = word.map((letter, index) => {
		const glyph: string[] = glyphs[letter];
		const x = columns;
		columns += Math.max(...glyph.map((row) => row.length)) + 1;
		return {
			second: index >= 'post'.length,
			blocks: glyph.flatMap((row, y) =>
				[...row].flatMap((cell, column) => (cell === '#' ? [{ x: x + column, y }] : []))
			)
		};
	});
	const width = columns - 1;
</script>

<svg class="pm-blocks" viewBox="0 0 {width} {rows}" aria-hidden="true" focusable="false" use:play>
	{#each letters as letter, index (index)}
		<g class:second={letter.second} style:--i={index}>
			{#each letter.blocks as { x, y } (`${x}-${y}`)}
				<rect {x} {y} width={block} height={block} rx="0.1" />
			{/each}
		</g>
	{/each}
</svg>

<style>
	.pm-blocks {
		display: block;
		width: 100%;
		height: auto;
	}
	g {
		fill: var(--pm-pink);
	}
	/* The coral of the PostMovo paper-plane tile. */
	.second {
		fill: #f74f30;
	}
	.pm-blocks:global([data-armed]:not([data-seen])) g {
		opacity: 0;
	}
	.pm-blocks:global([data-seen]) g {
		animation: pm-blocks-in 0.6s ease-out calc(var(--i) * 70ms) backwards;
	}
	@keyframes pm-blocks-in {
		from {
			opacity: 0;
			translate: 0 1px;
		}
	}
</style>
