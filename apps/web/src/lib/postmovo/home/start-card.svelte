<script lang="ts">
	// The first steps: hand PostMovo to an AI agent, or write a post by hand.
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { ui } from '#lib/stores/ui.svelte.ts';
	import SetupPrompt from '../assistants/setup-prompt.svelte';
	import PlatformTile from '../platform-tile.svelte';
	import HomeCard from './home-card.svelte';
	import Step from './step.svelte';

	let {
		connected,
		canPost
	}: {
		/** How many assistants are signed in to this account. */
		connected: number;
		/** May write posts, and there is a channel for them. */
		canPost: boolean;
	} = $props();

	const terminal = ['> Set up PostMovo for me', '✓ Signed in', '✓ Ready to post'];
	const request =
		'{\n  "title": "We just launched",\n  "scheduled_at": "09:00",\n  "media": [ … ]\n}';
	const planned = [
		{ platform: 'youtube', at: '09:00' },
		{ platform: 'tiktok', at: '12:30' },
		{ platform: 'pinterest', at: '18:00' }
	];

	function startPost(event: MouseEvent) {
		if (!ui.startNewPost()) event.preventDefault();
	}
</script>

{#snippet picture()}
	<span data-slot="picture-piece" style:--x="-17.2rem" style:--y="1.4rem" style:--turn="-9deg">
		<span data-slot="picture-sheet" data-tone="dark">
			{#each terminal as line (line)}<span>{line}</span>{/each}
		</span>
	</span>
	<span data-slot="picture-piece" style:--x="8rem" style:--y="1.7rem" style:--turn="-6deg">
		<span data-slot="picture-sheet">
			{#each planned as post (post.platform)}
				<span>
					<span class="flex w-40 items-center gap-2">
						<PlatformTile platform={post.platform} glyph={20} class="size-5 rounded-sm" />{post.at}
						<ThemeIcon role="check" class="ms-auto size-4" />
					</span>
				</span>
			{/each}
		</span>
	</span>
	<span data-slot="picture-piece" style:--x="-8.8rem" style:--y="2.1rem" style:--turn="6deg">
		<span data-slot="picture-sheet"><span>{request}</span></span>
	</span>
	<span data-slot="picture-piece" style:--x="-17.8rem" style:--y="7rem" style:--turn="3deg">
		<span data-slot="picture-sheet"><span>create_post</span></span>
	</span>
{/snippet}

{#snippet count()}
	<a
		href={resolveAppPath('/settings?tab=integrations')}
		class="text-muted-foreground hover:text-foreground"
		data-testid="home-assistants-connected"
		>{m.postmovo_home_channels_count({ count: connected })}</a
	>
{/snippet}

<HomeCard
	icon="launch"
	name={m.postmovo_home_start_title()}
	{picture}
	action={connected > 0 ? count : undefined}
	testId="home-start"
>
	<ol>
		<Step number={1} title={m.postmovo_home_paste_title()}><SetupPrompt /></Step>
		{#if canPost}
			<Step number={2} title={m.postmovo_home_write_title()}>
				<div class="flex flex-wrap gap-2">
					<Button
						variant="outline"
						href={resolveAppPath('/')}
						onclick={startPost}
						data-testid="home-new-post">{m.common_new_post()}</Button
					>
					<Button variant="outline" href={resolveAppPath('/create/templates')}
						>{m.common_templates()}</Button
					>
				</div>
			</Step>
		{/if}
	</ol>
</HomeCard>
