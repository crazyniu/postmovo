<script lang="ts">
	// The first steps: hand PostMovo to an AI agent, ask it for something, or
	// write a post by hand.
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { ui } from '#lib/stores/ui.svelte.ts';
	import CopyLine from '../kit/copy-line.svelte';
	import PlatformTile from '../platform-tile.svelte';
	import { agentsGuideURL, agentsPageURL } from './guide.ts';
	import HomeCard from './home-card.svelte';
	import ManualInstall from './manual-install.svelte';
	import Step from './step.svelte';

	let {
		server,
		canPost,
		canEdit
	}: {
		/** PostMovo's address for an agent. */
		server: string;
		/** May write posts, and there is a channel for them. */
		canPost: boolean;
		canEdit: boolean;
	} = $props();

	const uid = $props.id();
	let manual = $state(false);
	const prompt = $derived(m.postmovo_home_paste_prompt({ guide: agentsGuideURL, server }));
	const wishes = $derived([
		m.postmovo_integrations_prompt_week(),
		...(canEdit ? [m.postmovo_integrations_prompt_write()] : []),
		m.postmovo_integrations_prompt_failed()
	]);

	const terminal = ['$ claude mcp add --transport http postmovo', '> /mcp', '> …'];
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
		<span data-slot="picture-sheet"><span>POST /publications</span></span>
	</span>
{/snippet}

{#snippet keys()}
	<Button variant="ghost" size="sm" href={resolveAppPath('/api-keys')} data-testid="home-keys">
		<ThemeIcon role="key" class="size-4" />{m.postmovo_home_manage_keys()}
	</Button>
{/snippet}

<HomeCard
	icon="launch"
	name={m.postmovo_home_start_title()}
	{picture}
	action={keys}
	testId="home-start"
>
	<ol>
		<Step number={1} title={m.postmovo_home_paste_title()}>
			<CopyLine value={prompt} label={m.postmovo_home_paste_title()} testId="home-prompt" />
			<div class="flex items-start justify-between gap-3">
				<p class="text-muted-foreground">
					{m.postmovo_home_paste_note()}
					<a
						href={agentsPageURL}
						target="_blank"
						rel="noreferrer"
						class="text-foreground hover:underline">{m.postmovo_home_all_agents()}</a
					>
				</p>
				<Button
					variant="ghost"
					size="sm"
					aria-expanded={manual}
					aria-controls="{uid}-manual"
					data-testid="home-manual"
					onclick={() => (manual = !manual)}
				>
					{m.postmovo_home_install_manually()}
					<ThemeIcon role={manual ? 'chevron-up' : 'chevron-down'} class="size-4" />
				</Button>
			</div>
			<div id="{uid}-manual" hidden={!manual}>
				{#if manual}<ManualInstall {server} />{/if}
			</div>
		</Step>
		<Step number={2} title={m.postmovo_home_try_title()}>
			{#each wishes as wish (wish)}
				<CopyLine value={wish} label={m.postmovo_home_try_title()} />
			{/each}
		</Step>
		{#if canPost}
			<Step number={3} title={m.postmovo_home_write_title()}>
				<div class="flex flex-wrap gap-2">
					<Button
						variant="focal"
						href={resolveAppPath('/')}
						onclick={startPost}
						data-testid="home-new-post">{m.common_new_post()}</Button
					>
					<Button variant="outline" href={resolveAppPath('/create?tab=templates')}
						>{m.common_templates()}</Button
					>
				</div>
			</Step>
		{/if}
	</ol>
</HomeCard>
