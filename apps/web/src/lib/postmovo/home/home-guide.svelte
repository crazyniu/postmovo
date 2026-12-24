<script lang="ts">
	// PostMovo fork: Home's agent card. How to give an AI agent or your own app
	// access, beside the assistants it works with. Every command and address is
	// built for this instance in `guide.ts`.
	import { Badge } from '@openpost/ui/components/badge';
	import { Button } from '@openpost/ui/components/button';
	import * as Collapsible from '@openpost/ui/components/collapsible';
	import * as Select from '@openpost/ui/components/select';
	import * as Tabs from '@openpost/ui/components/tabs';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { writeClipboardText } from '#lib/clipboard.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { showToast } from '#lib/toast.ts';
	import { createApiAddress, createMcpAddress } from '../service-addresses.svelte.ts';
	import AgentMark from './agent-mark.svelte';
	import {
		agentGuideURL,
		agentsGuideURL,
		apiReferenceURL,
		callLanguages,
		chatAgents,
		docsIndexURL,
		firstCall,
		isCallLanguage,
		isManualAgent,
		manualAgents,
		manualInstall,
		type CallLanguage,
		type ManualAgentID
	} from './guide.ts';

	let {
		connectedAgents
	}: {
		/** AI assistants signed in to this account. */
		connectedAgents: number;
	} = $props();

	const mcpAddress = createMcpAddress();
	const serverURL = $derived(mcpAddress.current);
	const apiAddress = createApiAddress();
	const apiBase = $derived(apiAddress.current);
	const pastePrompt = $derived(
		m.postmovo_home_paste_prompt({ guide: agentsGuideURL, server: serverURL })
	);
	const codingPrompt = $derived(
		m.postmovo_home_coding_prompt({ docs: docsIndexURL, api: apiBase })
	);
	const tryPrompts = [
		m.postmovo_integrations_prompt_week(),
		m.postmovo_integrations_prompt_write(),
		m.postmovo_integrations_prompt_failed()
	];

	let tab = $state('agent');
	let manualOpen = $state(false);
	let manualAgent = $state<ManualAgentID>('claude-code');
	let language = $state<CallLanguage>('node');
	const manualSnippet = $derived(manualInstall(manualAgent, serverURL));
	const callSnippet = $derived(firstCall(language, apiBase));
	const manualAgentName = $derived(
		manualAgents.find((agent) => agent.id === manualAgent)?.name ?? ''
	);

	function manualHint(agent: ManualAgentID) {
		switch (agent) {
			case 'claude-code':
				return m.postmovo_home_manual_claude_code();
			case 'codex':
				return m.postmovo_home_manual_codex();
			case 'cursor':
				return m.postmovo_home_manual_cursor();
			case 'vs-code':
				return m.postmovo_home_manual_vs_code();
		}
	}

	async function copy(value: string) {
		try {
			await writeClipboardText(value);
			showToast(m.common_copied(), 'success');
		} catch {
			showToast(m.postmovo_integrations_copy_failed(), 'error');
		}
	}
</script>

{#snippet step(number: number, title: string)}
	<div class="flex items-center gap-3">
		<span
			class="grid size-6 shrink-0 place-items-center rounded-full bg-primary/10 text-xs font-semibold text-primary"
			aria-hidden="true">{number}</span
		>
		<h3 class="font-medium">{title}</h3>
	</div>
{/snippet}

<!-- One line of text that copies itself when pressed. -->
{#snippet copyChip(value: string, testid: string, mono = false)}
	<button
		type="button"
		class="flex min-h-11 w-full items-center gap-3 rounded-lg border bg-muted/40 px-3 py-2 text-start text-sm hover:bg-muted focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
		data-testid={testid}
		onclick={() => void copy(value)}
	>
		<span class={['min-w-0 flex-1 wrap-anywhere', mono && 'font-mono']}>{value}</span>
		<ThemeIcon role="copy" class="size-4 shrink-0 text-muted-foreground" />
		<span class="sr-only">{m.common_copy()}</span>
	</button>
{/snippet}

<!-- Several lines of code with their own copy button. -->
{#snippet codeBlock(value: string, testid: string)}
	<div class="relative rounded-lg border bg-muted/40" dir="ltr">
		<pre
			class="overflow-x-auto p-3 pe-12 font-mono text-sm leading-relaxed"
			data-testid={`${testid}-snippet`}><code>{value}</code></pre>
		<Button
			variant="ghost"
			size="icon-sm"
			class="absolute end-1.5 top-1.5 size-11 md:size-8"
			aria-label={m.common_copy()}
			data-testid={`${testid}-copy`}
			onclick={() => void copy(value)}
		>
			<ThemeIcon role="copy" class="size-4" />
		</Button>
	</div>
{/snippet}

<section
	id="home-agents"
	class="scroll-mt-4 rounded-xl border bg-card p-5"
	aria-labelledby="home-agents-title"
	data-testid="home-guide"
>
	<div class="flex flex-wrap items-center gap-x-3 gap-y-2">
		<ThemeIcon role="assistant" class="size-4 shrink-0 text-muted-foreground" />
		<h2 id="home-agents-title" class="min-w-0 flex-1 font-semibold">
			{m.postmovo_home_agents_title()}
		</h2>
		<Button
			variant="outline"
			size="sm"
			class="min-h-11 md:min-h-8"
			href={resolveAppPath('/settings?tab=developer')}
			data-testid="home-guide-manage-keys"
		>
			<ThemeIcon role="key" class="size-4" />{m.postmovo_home_manage_keys()}
		</Button>
	</div>

	<div class="mt-4 grid grid-cols-1 gap-x-4 gap-y-6 lg:grid-cols-3">
		<div class="min-w-0 lg:col-span-2 lg:pe-4" data-testid="home-guide-quickstart">
			<Tabs.Root value={tab} onValueChange={(next) => (tab = next)}>
				<Tabs.List>
					<Tabs.Trigger value="agent" data-testid="home-guide-tab-agent">
						{m.postmovo_home_tab_agent()}
					</Tabs.Trigger>
					<Tabs.Trigger value="app" data-testid="home-guide-tab-app">
						{m.postmovo_home_tab_app()}
					</Tabs.Trigger>
				</Tabs.List>
			</Tabs.Root>

			{#if tab === 'agent'}
				<ol class="mt-5 flex flex-col gap-6">
					<li class="flex flex-col gap-3">
						{@render step(1, m.postmovo_home_paste_title())}
						{@render copyChip(pastePrompt, 'home-guide-paste')}
						<p class="text-sm text-muted-foreground">{m.postmovo_home_paste_note()}</p>
						<Collapsible.Root bind:open={manualOpen}>
							<Collapsible.Trigger
								class="flex min-h-11 items-center gap-1 rounded-sm text-sm font-medium text-muted-foreground hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none md:min-h-8"
								data-testid="home-guide-manual"
							>
								{m.postmovo_home_install_manually()}
								<ThemeIcon
									role="chevron-down"
									class={['size-4 transition-transform', manualOpen && 'rotate-180']}
								/>
							</Collapsible.Trigger>
							<Collapsible.Content>
								<div class="mt-2 flex flex-col gap-3">
									<Select.Root
										type="single"
										value={manualAgent}
										onValueChange={(next) => {
											if (isManualAgent(next)) manualAgent = next;
										}}
									>
										<Select.Trigger
											class="w-full sm:w-56"
											aria-label={m.postmovo_home_agent_label()}
											data-testid="home-guide-manual-agent"
										>
											{manualAgentName}
										</Select.Trigger>
										<Select.Content>
											{#each manualAgents as agent (agent.id)}
												<Select.Item value={agent.id}>{agent.name}</Select.Item>
											{/each}
										</Select.Content>
									</Select.Root>
									{@render codeBlock(manualSnippet, 'home-guide-manual')}
									<p class="text-sm text-muted-foreground">{manualHint(manualAgent)}</p>
								</div>
							</Collapsible.Content>
						</Collapsible.Root>
					</li>
					<li class="flex flex-col gap-3">
						{@render step(2, m.postmovo_home_try_title())}
						<ul class="flex flex-col gap-2">
							{#each tryPrompts as prompt, index (prompt)}
								<li>{@render copyChip(prompt, `home-guide-try-${index}`)}</li>
							{/each}
						</ul>
					</li>
				</ol>
			{:else}
				<ol class="mt-5 flex flex-col gap-6">
					<li class="flex flex-col gap-3">
						{@render step(1, m.postmovo_home_key_title())}
						<div class="flex flex-wrap items-center gap-3">
							<p class="min-w-0 flex-1 basis-56 text-sm text-muted-foreground">
								{m.postmovo_home_key_body()}
							</p>
							<Button
								variant="outline"
								class="min-h-11 md:min-h-9"
								href={resolveAppPath('/settings?tab=developer')}
								data-testid="home-guide-create-key"
							>
								{m.postmovo_home_create_key()}
							</Button>
						</div>
					</li>
					<li class="flex flex-col gap-3">
						{@render step(2, m.postmovo_home_call_title())}
						<Tabs.Root
							value={language}
							onValueChange={(next) => {
								if (isCallLanguage(next)) language = next;
							}}
						>
							<Tabs.List>
								{#each callLanguages as option (option.id)}
									<Tabs.Trigger value={option.id} data-testid={`home-guide-call-${option.id}`}>
										{option.name}
									</Tabs.Trigger>
								{/each}
							</Tabs.List>
						</Tabs.Root>
						{@render codeBlock(callSnippet, 'home-guide-call')}
						<p class="text-sm text-muted-foreground">{m.postmovo_home_call_note()}</p>
					</li>
					<li class="flex flex-col gap-3">
						{@render step(3, m.postmovo_home_coding_title())}
						{@render copyChip(codingPrompt, 'home-guide-coding-prompt')}
						<p class="text-sm">
							<a
								href={apiReferenceURL}
								target="_blank"
								rel="noreferrer"
								class="inline-flex items-center gap-1 rounded-sm font-medium underline-offset-2 hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
							>
								{m.postmovo_home_api_reference()}
								<ThemeIcon role="external-link" class="size-3.5 text-muted-foreground" />
							</a>
						</p>
					</li>
				</ol>
			{/if}
		</div>

		<div
			class="min-w-0 border-t pt-5 lg:border-s lg:border-t-0 lg:ps-6 lg:pt-0"
			data-testid="home-guide-agents"
		>
			<div class="flex min-h-9 items-center gap-2">
				<h3 class="text-sm font-medium text-muted-foreground">{m.postmovo_home_works_with()}</h3>
				{#if connectedAgents > 0}
					<a
						href={resolveAppPath('/settings?tab=integrations')}
						class="ms-auto rounded-full focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
						data-testid="home-guide-agent-count"
					>
						<Badge tone="success">
							{m.postmovo_home_channels_count({ count: connectedAgents })}
						</Badge>
					</a>
				{/if}
			</div>
			<ul class="mt-2 flex flex-col">
				{#each chatAgents as agent (agent.id)}
					<li
						class="flex items-center gap-3 border-b py-1.5 last:border-b-0 md:py-2"
						data-testid={`home-guide-agent-${agent.id}`}
					>
						<span
							class="grid size-8 shrink-0 place-items-center rounded-lg border bg-background text-foreground"
						>
							<AgentMark agent={agent.id} class="size-4.5" />
						</span>
						<a
							href={agentGuideURL(agent.id)}
							target="_blank"
							rel="noreferrer"
							class="flex min-w-0 flex-1 items-center gap-1.5 rounded-sm text-sm font-medium hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
						>
							<span class="truncate">{agent.name}</span>
							<ThemeIcon role="external-link" class="size-3.5 shrink-0 text-muted-foreground" />
						</a>
						<Button
							variant="ghost"
							size="icon-sm"
							class="size-11 shrink-0 md:size-8"
							aria-label={m.postmovo_home_copy_setup_prompt({ agent: agent.name })}
							title={m.postmovo_home_copy_setup_prompt({ agent: agent.name })}
							data-testid={`home-guide-agent-copy-${agent.id}`}
							onclick={() =>
								void copy(
									m.postmovo_home_agent_prompt({
										agent: agent.name,
										guide: `${agentGuideURL(agent.id)}.md`,
										server: serverURL
									})
								)}
						>
							<ThemeIcon role="copy" class="size-4" />
						</Button>
					</li>
				{/each}
			</ul>
			<p class="mt-3 text-sm">
				<a
					href="https://postmovo.com/agents"
					target="_blank"
					rel="noreferrer"
					class="inline-flex min-h-11 items-center gap-1 rounded-sm font-medium underline-offset-2 hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none md:min-h-8"
				>
					{m.postmovo_home_all_agents()}
					<ThemeIcon role="external-link" class="size-3.5 text-muted-foreground" />
				</a>
			</p>
		</div>
	</div>
</section>
