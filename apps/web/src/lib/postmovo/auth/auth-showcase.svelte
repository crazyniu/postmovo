<script lang="ts">
	// PostMovo fork: the wide-screen side of the sign-in pages. Postiz shows
	// customer quotes here; PostMovo has none to show, so the two scrolling
	// columns name what the product does instead.
	import { m } from '#lib/paraglide/messages.js';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';
	import NetworkMark from '#lib/postmovo/network-mark.svelte';

	type Card = {
		icon: ThemeIconRole;
		title: string;
		area: string;
		body: string;
		networks?: string[];
	};

	const columns: Card[][] = [
		[
			{
				icon: 'calendar',
				title: m.postmovo_auth_card_calendar_title(),
				area: m.postmovo_nav_publish(),
				body: m.postmovo_auth_card_calendar_body()
			},
			{
				icon: 'idea',
				title: m.postmovo_auth_card_ideas_title(),
				area: m.common_create(),
				body: m.postmovo_auth_card_ideas_body()
			},
			{
				icon: 'users',
				title: m.postmovo_publish_approvals(),
				area: m.postmovo_settings_team(),
				body: m.postmovo_auth_card_approvals_body()
			},
			{
				icon: 'assistant',
				title: m.postmovo_auth_card_assistant_title(),
				area: m.workflows_ai_group(),
				body: m.postmovo_auth_card_assistant_body()
			}
		],
		[
			{
				icon: 'communications',
				title: m.postmovo_auth_card_community_title(),
				area: m.postmovo_nav_community(),
				body: m.postmovo_auth_card_community_body()
			},
			{
				icon: 'analytics',
				title: m.postmovo_auth_card_insights_title(),
				area: m.postmovo_nav_insights(),
				body: m.postmovo_auth_card_insights_body()
			},
			{
				icon: 'link',
				title: m.postmovo_auth_card_channels_title(),
				area: m.postmovo_sidebar_channels(),
				body: m.postmovo_auth_card_channels_body(),
				networks: ['youtube', 'tiktok', 'instagram', 'facebook', 'linkedin', 'x']
			},
			{
				icon: 'file',
				title: m.common_templates(),
				area: m.common_create(),
				body: m.postmovo_auth_card_templates_body()
			}
		]
	];

	// Square brackets in the headline mark the words drawn in the accent colour.
	const title = m.postmovo_auth_showcase_title();
	const headline = title.split(/\[|\]/).map((text, index) => ({ text, accent: index % 2 === 1 }));
</script>

{#snippet card(item: Card)}
	<div class="flex flex-col gap-4 rounded-2xl border bg-card p-5 text-card-foreground">
		<div class="flex min-w-0 items-center gap-3">
			<span
				class="flex size-9 shrink-0 items-center justify-center rounded-full bg-primary/10 text-primary"
				aria-hidden="true"
			>
				<ThemeIcon role={item.icon} class="size-[1.125rem]" />
			</span>
			<div class="flex min-w-0 flex-col">
				<span class="truncate text-base font-bold">{item.title}</span>
				<span class="text-[0.6875rem] text-muted-foreground">{item.area}</span>
			</div>
		</div>
		<p class="text-xs/relaxed">{item.body}</p>
		{#if item.networks}
			<div class="flex flex-wrap gap-3 text-muted-foreground" aria-hidden="true">
				{#each item.networks as network (network)}
					<NetworkMark platform={network} class="size-4" />
				{/each}
			</div>
		{/if}
	</div>
{/snippet}

<aside
	class="hidden min-w-0 flex-1 flex-col items-center pt-[5.5rem] lg:flex"
	aria-labelledby="auth-showcase-heading"
>
	<h2
		id="auth-showcase-heading"
		class="max-w-[24ch] px-6 text-center text-4xl/[1.3] font-medium tracking-tight text-balance"
	>
		{#each headline as part, index (index)}
			{#if part.accent}<span class="text-primary">{part.text}</span>{:else}{part.text}{/if}
		{/each}
	</h2>

	<div class="relative my-8 w-full max-w-[53rem] flex-1">
		<div class="showcase-window absolute inset-0 overflow-hidden px-10">
			<div class="flex justify-center gap-3">
				{#each columns as column, columnIndex (columnIndex)}
					<div class="showcase-track flex-1" class:reverse={columnIndex === 1}>
						<!-- The list repeats once so the scroll can loop; only the first copy is read out. -->
						{#each [0, 1] as copy (copy)}
							<ul class="flex flex-col" aria-hidden={copy === 1 ? 'true' : undefined}>
								{#each column as item (item.title + item.area)}
									<li class="pb-3">{@render card(item)}</li>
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
	.showcase-window {
		mask-image: linear-gradient(
			to bottom,
			transparent,
			#000 7.5rem,
			#000 calc(100% - 7.5rem),
			transparent
		);
	}

	.showcase-track {
		animation: showcase-scroll 48s linear infinite;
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
