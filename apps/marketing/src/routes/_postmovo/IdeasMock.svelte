<script lang="ts">
	import { media } from './art';
	import { play } from './motion';

	// The Ideas board with sample ideas. `before` is a column's count until the `moved` card,
	// which the sample drags over from Ideas, lands in In progress.
	// While the card around the sample is pointed at (`use:demo`), the `next` idea follows it, and
	// `after` is the count from then on.
	interface Column {
		name: string;
		before?: number;
		after?: number;
		cards: { text: string; tag: string; image?: number; moved?: boolean; next?: boolean }[];
	}
	const columns: Column[] = [
		{
			name: 'Ideas',
			before: 3,
			after: 1,
			cards: [
				{ text: 'Behind the scenes of the new set', tag: 'Video' },
				{ text: '5 mistakes I made in year one', tag: 'Thread', next: true }
			]
		},
		{
			name: 'In progress',
			before: 0,
			after: 2,
			cards: [{ text: 'Sunrise hike vlog', tag: 'Short', image: 1, moved: true }]
		},
		{
			name: 'Ready',
			cards: [
				{ text: 'Latte art in 30 seconds', tag: 'Reel', image: 0 },
				{ text: 'Desk tour 2027', tag: 'Video' }
			]
		}
	];

	// The way from the `next` idea to the free place under the last card of the second column. The
	// text wraps differently at every width, so it is measured.
	function route(node: HTMLElement) {
		const next = node.querySelector<HTMLElement>('[data-next]');
		const last = node.querySelector<HTMLElement>('[data-moved]');
		if (!next || !last) return;
		const measure = () => {
			node.style.setProperty('--dx', `${last.offsetLeft - next.offsetLeft}px`);
			node.style.setProperty(
				'--dy',
				`${last.offsetTop + last.offsetHeight + 8 - next.offsetTop}px`
			);
		};
		const resized = new ResizeObserver(measure);
		resized.observe(node);
		return { destroy: () => resized.disconnect() };
	}
</script>

<div class="pm-ideas pm-window" aria-hidden="true" use:play use:route>
	{#each columns as column, columnIndex (column.name)}
		<div class="pm-ideas-col" style:--c={columnIndex}>
			<b
				>{column.name}
				<span
					>{column.cards.length}{#if column.before !== undefined}<i>{column.before}</i
						>{/if}{#if column.after !== undefined}<u>{column.after}</u>{/if}</span
				></b
			>
			{#each column.cards as card, index (card.text)}
				<div
					class="pm-ideas-card"
					data-moved={card.moved ? '' : undefined}
					data-next={card.next ? '' : undefined}
					style:--i={index}
				>
					{#if card.image !== undefined}<img
							src={media[card.image]}
							alt=""
							width="120"
							height="60"
							loading="lazy"
						/>{/if}
					<p>{card.text}</p>
					<em>{card.tag}</em>
				</div>
			{/each}
		</div>
	{/each}
</div>

<style>
	.pm-ideas {
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		gap: 10px;
		/* Room for the idea that is carried over while the card is pointed at. */
		padding: 14px 14px 34px;
		background: #111;
		text-align: start;
	}
	.pm-ideas-col {
		display: grid;
		gap: 8px;
		align-content: start;
	}
	.pm-ideas-col > b {
		font-size: 12px;
		display: flex;
		gap: 6px;
		align-items: center;
	}
	.pm-ideas-col > b span {
		position: relative;
		font-size: 10.5px;
		background: rgb(97 43 211 / 0.32);
		border-radius: 999px;
		padding: 1px 7px;
		color: #d8b4fe;
	}
	.pm-ideas-card {
		background: #1c1c1c;
		border: 1px solid rgb(255 255 255 / 0.06);
		border-radius: 10px;
		padding: 8px;
		display: grid;
		gap: 6px;
		font-size: 11.5px;
	}
	.pm-ideas-card img {
		width: 100%;
		height: 56px;
		object-fit: cover;
		border-radius: 6px;
	}
	.pm-ideas-card em {
		justify-self: start;
		font-style: normal;
		font-size: 10px;
		font-weight: 700;
		color: #c6b6ff;
		background: rgb(139 92 246 / 0.18);
		border-radius: 999px;
		padding: 2px 8px;
	}
	/* The count a column shows before the card lands: a cover over the real one, only when armed. */
	.pm-ideas-col > b i {
		display: none;
		position: absolute;
		inset: 0;
		border-radius: inherit;
		padding: inherit;
		background: #2b194f;
		font-style: normal;
		text-align: center;
	}
	.pm-ideas-col > b u {
		position: absolute;
		inset: 0;
		border-radius: inherit;
		padding: inherit;
		background: #4a2a8f;
		color: #fff;
		text-align: center;
		text-decoration: none;
		opacity: 0;
		transition: opacity 0.2s;
	}
	:global([data-on]) .pm-ideas-col > b u {
		opacity: 1;
		transition-delay: 0.55s;
	}
	.pm-ideas-card[data-next] {
		transition:
			translate 0.75s var(--pm-ease),
			box-shadow 0.4s;
	}
	:global([data-on]) .pm-ideas-card[data-next] {
		position: relative;
		z-index: 2;
		translate: var(--dx, 0) var(--dy, 0);
		box-shadow: 0 16px 30px -10px rgb(0 0 0 / 0.7);
		transition-delay: 0.1s;
		animation: pm-ideas-lift 0.9s var(--pm-ease);
	}
	@keyframes pm-ideas-lift {
		25%,
		60% {
			scale: 1.05;
			rotate: 2.5deg;
		}
	}
	.pm-ideas:global([data-armed]) .pm-ideas-col > b i {
		display: block;
	}
	/* Plays once on screen: cards rise column by column, then one idea is picked up over Ideas,
	   carried into In progress and dropped, and both counts change as it lands. */
	.pm-ideas:global([data-armed]:not([data-seen])) .pm-ideas-card {
		opacity: 0;
	}
	.pm-ideas:global([data-seen]) .pm-ideas-card {
		animation: pm-rise 0.55s var(--pm-ease) calc(var(--c) * 140ms + var(--i) * 80ms) both;
	}
	.pm-ideas:global([data-seen]) .pm-ideas-card[data-moved] {
		position: relative;
		z-index: 1;
		animation: pm-ideas-carry 1.5s var(--pm-ease) 1s both;
	}
	.pm-ideas:global([data-seen]) .pm-ideas-col > b i {
		animation: pm-ideas-count 0.2s linear 2.1s both;
	}
	/* One column to the start is the card's own width plus the 10px gap. */
	@keyframes pm-ideas-carry {
		0% {
			opacity: 0;
			translate: calc(-100% - 10px) 40%;
			scale: 1;
			rotate: 0deg;
		}
		15% {
			opacity: 1;
			translate: calc(-100% - 10px) 40%;
			scale: 1.05;
			rotate: -3deg;
		}
		75% {
			translate: 0 0;
			scale: 1.05;
			rotate: -3deg;
		}
		100% {
			translate: 0 0;
			scale: 1;
			rotate: 0deg;
		}
	}
	@keyframes pm-ideas-count {
		to {
			opacity: 0;
		}
	}
</style>
