<script lang="ts">
	import { media } from './art';

	// The Ideas board with sample ideas.
	const columns = [
		{
			name: 'Ideas',
			cards: [
				{ text: 'Behind the scenes of the new set', tag: 'Video' },
				{ text: '5 mistakes I made in year one', tag: 'Thread' }
			]
		},
		{
			name: 'In progress',
			cards: [{ text: 'Sunrise hike vlog', tag: 'Short', image: 1 }]
		},
		{
			name: 'Ready',
			cards: [
				{ text: 'Latte art in 30 seconds', tag: 'Reel', image: 0 },
				{ text: 'Desk tour 2027', tag: 'Video' }
			]
		}
	];
</script>

<div class="pm-ideas pm-window" aria-hidden="true">
	{#each columns as column (column.name)}
		<div class="pm-ideas-col">
			<b>{column.name} <span>{column.cards.length}</span></b>
			{#each column.cards as card (card.text)}
				<div class="pm-ideas-card">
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
		padding: 14px;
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
</style>
