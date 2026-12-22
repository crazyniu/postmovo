<script lang="ts">
	// PostMovo fork: the wide-screen side of the sign-in pages, drawn to Postiz's
	// measurements: two scrolling columns of example users, each saying which
	// problem PostMovo solves for them. The people are invented and their portraits
	// AI-generated, so the note under the headline has to stay with them. Describe
	// features only: no praise, results or numbers. Real customer reviews replace
	// these cards; never mix the two under one note.
	import { m } from '#lib/paraglide/messages.js';
	import { offeredNetworkCount } from '#lib/postmovo/channel-networks.ts';
	import agency from './examples/agency.webp';
	import cafe from './examples/cafe.webp';
	import community from './examples/community.webp';
	import consultant from './examples/consultant.webp';
	import events from './examples/events.webp';
	import founder from './examples/founder.webp';
	import musician from './examples/musician.webp';
	import shop from './examples/shop.webp';
	import shorts from './examples/shorts.webp';
	import youtuber from './examples/youtuber.webp';

	type Example = { name: string; picture: string; role: string; body: string };

	const columns: Example[][] = [
		[
			{
				name: 'Maya',
				picture: cafe,
				role: m.postmovo_auth_example_cafe_role(),
				body: m.postmovo_auth_example_cafe_body()
			},
			{
				name: 'Leo',
				picture: shorts,
				role: m.postmovo_auth_example_shorts_role(),
				body: m.postmovo_auth_example_shorts_body()
			},
			{
				name: 'Martin',
				picture: consultant,
				role: m.postmovo_auth_example_consultant_role(),
				body: m.postmovo_auth_example_consultant_body()
			},
			{
				name: 'Imani',
				picture: community,
				role: m.postmovo_auth_example_community_role(),
				body: m.postmovo_auth_example_community_body()
			},
			{
				name: 'Helen',
				picture: shop,
				role: m.postmovo_auth_example_shop_role(),
				body: m.postmovo_auth_example_shop_body()
			}
		],
		[
			{
				name: 'Yuna',
				picture: youtuber,
				role: m.postmovo_auth_example_youtuber_role(),
				body: m.postmovo_auth_example_youtuber_body()
			},
			{
				name: 'Marcus',
				picture: agency,
				role: m.postmovo_auth_example_agency_role(),
				body: m.postmovo_auth_example_agency_body()
			},
			{
				name: 'Amina',
				picture: founder,
				role: m.postmovo_auth_example_founder_role(),
				body: m.postmovo_auth_example_founder_body()
			},
			{
				name: 'Diego',
				picture: musician,
				role: m.postmovo_auth_example_musician_role(),
				body: m.postmovo_auth_example_musician_body()
			},
			{
				name: 'Ken',
				picture: events,
				role: m.postmovo_auth_example_events_role(),
				body: m.postmovo_auth_example_events_body()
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
	<p class="showcase-role mt-2 px-4 text-center text-sm">{m.postmovo_auth_examples_note()}</p>

	<div class="relative my-[30px] w-full max-w-[850px] flex-1">
		<div class="showcase-window absolute inset-0 overflow-hidden px-10">
			<div class="flex justify-center gap-3">
				{#each columns as column, columnIndex (columnIndex)}
					<div class="showcase-track min-w-0 flex-1" class:reverse={columnIndex === 1}>
						<!-- The list repeats once so the scroll can loop; only the first copy is read out. -->
						{#each [0, 1] as copy (copy)}
							<ul class="flex flex-col" aria-hidden={copy === 1 ? 'true' : undefined}>
								{#each column as example (example.name)}
									<li class="pb-3">
										<div class="flex flex-col gap-4 rounded-2xl border bg-card p-5">
											<div class="flex min-w-0 gap-3">
												<img
													src={example.picture}
													alt=""
													width="36"
													height="36"
													class="size-9 shrink-0 rounded-full object-cover"
												/>
												<div class="-mt-1 flex min-w-0 flex-col">
													<span class="truncate text-base font-bold">{example.name}</span>
													<span class="showcase-role text-[11px]/[16px]">{example.role}</span>
												</div>
											</div>
											<p class="text-xs/[18px] whitespace-pre-line">{example.body}</p>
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
