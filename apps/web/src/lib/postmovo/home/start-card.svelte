<script lang="ts">
	// The first steps: hand PostMovo to an AI agent and ask it for something.
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { m } from '#lib/paraglide/messages.js';
	import SetupPrompt from '../assistants/setup-prompt.svelte';
	import CopyLine from '../kit/copy-line.svelte';
	import PlatformTile from '../platform-tile.svelte';
	import HomeCard from './home-card.svelte';
	import Step from './step.svelte';

	let {
		connected,
		canEdit
	}: {
		/** How many assistants are signed in to this account. */
		connected: number;
		canEdit: boolean;
	} = $props();

	const wishes = $derived([
		m.postmovo_integrations_prompt_week(),
		...(canEdit ? [m.postmovo_integrations_prompt_write()] : []),
		m.postmovo_integrations_prompt_failed()
	]);

	const terminal = ['> Set up PostMovo for me', '✓ Signed in', '✓ Ready to post'];
	const request =
		'{\n  "title": "We just launched",\n  "scheduled_at": "09:00",\n  "media": [ … ]\n}';
	const planned = [
		{ platform: 'youtube', at: '09:00' },
		{ platform: 'tiktok', at: '12:30' },
		{ platform: 'pinterest', at: '18:00' }
	];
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
		<Step number={2} title={m.postmovo_home_try_title()}>
			{#each wishes as wish (wish)}
				<CopyLine value={wish} label={m.postmovo_home_try_title()} />
			{/each}
		</Step>
	</ol>
</HomeCard>
