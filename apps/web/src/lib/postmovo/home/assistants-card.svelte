<script lang="ts">
	// The AI assistants PostMovo works with: a guide for each, and a prompt that
	// lets the assistant explain its own setup.
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { copyText } from '../kit/copy.ts';
	import AgentMark from './agent-mark.svelte';
	import { agentGuideURL, assistantPrompt, chatAgents } from './guide.ts';
	import HomeCard from './home-card.svelte';

	let {
		server,
		connected
	}: {
		/** PostMovo's address for an assistant. */
		server: string;
		/** How many are signed in to this account. */
		connected: number;
	} = $props();
</script>

{#snippet count()}
	<a
		href={resolveAppPath('/settings?tab=integrations')}
		class="text-muted-foreground hover:text-foreground"
		data-testid="home-assistants-connected"
		>{m.postmovo_home_channels_count({ count: connected })}</a
	>
{/snippet}

<HomeCard
	icon="communications"
	name={m.postmovo_home_assistants()}
	action={connected > 0 ? count : undefined}
	testId="home-assistants"
>
	<ul class="grid gap-1">
		{#each chatAgents as agent (agent.id)}
			<li class="flex items-center gap-2">
				<a
					href={agentGuideURL(agent.id)}
					target="_blank"
					rel="noreferrer"
					class="flex min-w-0 flex-1 items-center gap-2 font-medium hover:underline"
				>
					<span data-slot="agent-tile"><AgentMark agent={agent.id} class="size-4.5" /></span>
					<span class="truncate">{agent.name}</span>
				</a>
				<Button
					variant="ghost"
					size="icon-sm"
					aria-label={m.postmovo_home_copy_setup_prompt({ agent: agent.name })}
					title={m.postmovo_home_copy_setup_prompt({ agent: agent.name })}
					data-testid="home-assistant-copy-{agent.id}"
					onclick={() => void copyText(assistantPrompt(agent, server))}
				>
					<ThemeIcon role="copy" class="size-4" />
				</Button>
			</li>
		{/each}
	</ul>
</HomeCard>
