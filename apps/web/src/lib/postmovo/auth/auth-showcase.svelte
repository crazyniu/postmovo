<script lang="ts">
	// PostMovo fork: the wide-screen side of the sign-in pages, drawn to Postiz's
	// measurements. Postiz fills the cards with customer quotes. PostMovo has no
	// customer quotes yet, so each card is a channel and what it does there: claim
	// only what the product does, and never add invented people, quotes or counts.
	import { m } from '#lib/paraglide/messages.js';
	import { offeredNetworkCount } from '#lib/postmovo/channel-networks.ts';
	import PlatformTile from '#lib/postmovo/platform-tile.svelte';
	import { getPlatformName } from '#lib/utils.ts';

	type Card = { platform: string; formats: string; body: string };

	const columns: Card[][] = [
		[
			{
				platform: 'instagram',
				formats: m.postmovo_auth_instagram_formats(),
				body: m.postmovo_auth_instagram_body()
			},
			{
				platform: 'tiktok',
				formats: m.postmovo_auth_tiktok_formats(),
				body: m.postmovo_auth_tiktok_body()
			},
			{
				platform: 'linkedin',
				formats: m.postmovo_auth_linkedin_formats(),
				body: m.postmovo_auth_linkedin_body()
			},
			{
				platform: 'googlebusiness',
				formats: m.postmovo_auth_googlebusiness_formats(),
				body: m.postmovo_auth_googlebusiness_body()
			},
			{
				platform: 'threads',
				formats: m.postmovo_auth_threads_formats(),
				body: m.postmovo_auth_threads_body()
			}
		],
		[
			{
				platform: 'youtube',
				formats: m.postmovo_auth_youtube_formats(),
				body: m.postmovo_auth_youtube_body()
			},
			{
				platform: 'facebook',
				formats: m.postmovo_auth_facebook_formats(),
				body: m.postmovo_auth_facebook_body()
			},
			{
				platform: 'x',
				formats: m.postmovo_auth_x_formats(),
				body: m.postmovo_auth_x_body()
			},
			{
				platform: 'pinterest',
				formats: m.postmovo_auth_pinterest_formats(),
				body: m.postmovo_auth_pinterest_body()
			},
			{
				platform: 'bluesky',
				formats: m.postmovo_auth_bluesky_formats(),
				body: m.postmovo_auth_bluesky_body()
			}
		]
	];

	// Square brackets in the headline mark the words drawn large in the accent colour.
	const title = m.postmovo_auth_showcase_title({ count: offeredNetworkCount });
	const headline = title.split(/\[|\]/).map((text, index) => ({ text, accent: index % 2 === 1 }));
</script>

<aside
	class="hidden min-w-0 flex-1 flex-col items-center pt-[88px] lg:flex"
	aria-labelledby="auth-showcase-heading"
>
	<h2
		id="auth-showcase-heading"
		class="max-w-[660px] px-4 text-center text-[36px]/[54px] font-medium text-balance"
	>
		{#each headline as part, index (index)}
			{#if part.accent}<span class="showcase-accent text-[42px]">{part.text}</span
				>{:else}{part.text}{/if}
		{/each}
	</h2>

	<div class="relative my-[30px] w-full max-w-[850px] flex-1">
		<div class="showcase-window absolute inset-0 overflow-hidden px-10">
			<div class="flex justify-center gap-3">
				{#each columns as column, columnIndex (columnIndex)}
					<div class="showcase-track min-w-0 flex-1" class:reverse={columnIndex === 1}>
						<!-- The list repeats once so the scroll can loop; only the first copy is read out. -->
						{#each [0, 1] as copy (copy)}
							<ul class="flex flex-col" aria-hidden={copy === 1 ? 'true' : undefined}>
								{#each column as card (card.platform)}
									<li class="pb-3">
										<div class="flex flex-col gap-4 rounded-2xl border bg-card p-5">
											<div class="flex min-w-0 gap-3">
												<PlatformTile
													platform={card.platform}
													glyph={20}
													class="size-9 rounded-full ring-1 ring-foreground/15"
												/>
												<div class="-mt-1 flex min-w-0 flex-col">
													<span class="truncate text-base font-bold"
														>{getPlatformName(card.platform)}</span
													>
													<span class="showcase-role text-[11px]/[16px]">{card.formats}</span>
												</div>
											</div>
											<p class="text-xs/[18px] whitespace-pre-line">{card.body}</p>
										</div>
									</li>
								{/each}
							</ul>
						{/each}
					</div>
				{/each}
			</div>
		</div>
	</div>
</aside>

<style>
	.showcase-accent {
		color: #fc69ff;
	}

	.showcase-role {
		color: #d1d1d1;
	}

	.showcase-window {
		mask-image: linear-gradient(
			to bottom,
			transparent,
			#000 120px,
			#000 calc(100% - 120px),
			transparent
		);
	}

	.showcase-track {
		animation: showcase-scroll 100s linear infinite;
	}

	.showcase-track.reverse {
		animation-direction: reverse;
	}

	.showcase-window:hover .showcase-track {
		animation-play-state: paused;
	}

	@keyframes showcase-scroll {
		from {
			transform: translateY(0);
		}
		to {
			transform: translateY(-50%);
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.showcase-track {
			animation: none;
		}
	}
</style>
