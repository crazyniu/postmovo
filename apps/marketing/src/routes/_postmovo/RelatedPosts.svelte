<script lang="ts">
	import PostCard from './PostCard.svelte';
	import type { PostCardData } from './content/cards';
	import { reveal } from './motion';

	// A titled row of articles: the related ones under an article, the guides on a product page.
	let { id, title, cards }: { id: string; title: string; cards: readonly PostCardData[] } =
		$props();
</script>

{#if cards.length}
	<section class="pm-related" aria-labelledby={id}>
		<div class="pm-wrap">
			<h2 {id} use:reveal>{title}</h2>
			<ul>
				{#each cards as card, index (card.href)}
					<li use:reveal={{ delay: (index % 3) * 90 }}><PostCard {card} /></li>
				{/each}
			</ul>
		</div>
	</section>
{/if}

<style>
	.pm-related {
		padding-block: 60px 70px;
	}
	.pm-related h2 {
		margin-bottom: 28px;
		font-size: clamp(28px, 3vw, 38px);
		letter-spacing: -0.02em;
	}
	.pm-related ul {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 20px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	@media (max-width: 1000px) {
		.pm-related ul {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
	@media (max-width: 640px) {
		.pm-related ul {
			grid-template-columns: minmax(0, 1fr);
		}
	}
</style>
