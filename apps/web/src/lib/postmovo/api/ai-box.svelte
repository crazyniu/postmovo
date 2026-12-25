<script lang="ts">
	// The quickest way to the API: hand the job to an assistant, or connect
	// PostMovo to the editor one works in.
	import { Button } from '@openpost/ui/components/button';
	import * as Card from '@openpost/ui/components/card';
	import * as Collapsible from '@openpost/ui/components/collapsible';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import { assistantLink, assistants } from '../composer/composer-tools.ts';
	import AgentMark from '../home/agent-mark.svelte';
	import ManualInstall from '../home/manual-install.svelte';
	import { copyText } from '../kit/copy.ts';

	let { prompt, server }: { prompt: string; server: string } = $props();

	let open = $state(true);
	const places = $derived([
		...assistants.map((assistant) => ({
			id: assistant.id,
			name: assistant.name,
			href: assistantLink(assistant, prompt)
		})),
		{
			id: 'cursor',
			name: 'Cursor',
			href: `https://cursor.com/link/prompt?${new URLSearchParams({ text: prompt })}`
		}
	]);
</script>

<Collapsible.Root bind:open>
	<Card.Root
		role="region"
		data-slot="ai-box"
		aria-label={m.postmovo_api_ai_title()}
		data-testid="api-ai"
	>
		<Collapsible.Trigger>
			<ThemeIcon role="sparkles" class="size-4" />
			<span>{m.postmovo_api_ai_title()}</span>
			<ThemeIcon role={open ? 'chevron-down' : 'chevron-right'} class="size-4" />
		</Collapsible.Trigger>
		<Collapsible.Content>
			<div data-slot="ai-box-body">
				<div data-slot="ai-box-places">
					{#each places as place (place.id)}
						<Button variant="outline" href={place.href} target="_blank" rel="noreferrer">
							<AgentMark agent={place.id} />{place.name}
						</Button>
					{/each}
					<Button
						variant="outline"
						onclick={() => void copyText(prompt)}
						data-testid="api-copy-prompt"
					>
						<ThemeIcon role="copy" class="size-4" />{m.postmovo_settings_copy_prompt()}
					</Button>
				</div>
				<p>{m.postmovo_api_ai_editor()}</p>
				<ManualInstall {server} />
			</div>
		</Collapsible.Content>
	</Card.Root>
</Collapsible.Root>
