<script lang="ts">
	// PostMovo fork: Home's guide. Two things get someone going: connecting
	// channels, and giving an AI agent or their own app access. Every command
	// and address is built for this instance in `guide.ts`.
	import type { Component } from 'svelte';
	import { Badge } from '@openpost/ui/components/badge';
	import { Button } from '@openpost/ui/components/button';
	import * as Collapsible from '@openpost/ui/components/collapsible';
	import * as Select from '@openpost/ui/components/select';
	import * as Tabs from '@openpost/ui/components/tabs';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';
	import type { SocialAccount } from '#lib/api/client.ts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { writeClipboardText } from '#lib/clipboard.ts';
	import { destinationAccountLabel } from '#lib/components/account-presentation.ts';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { ui } from '#lib/stores/ui.svelte.ts';
	import { showToast } from '#lib/toast.ts';
	import {
		agentGuideURL,
		agentsGuideURL,
		apiBaseURL,
		apiReferenceURL,
		callLanguages,
		chatAgents,
		docsIndexURL,
		firstCall,
		isCallLanguage,
		isManualAgent,
		manualAgents,
		manualInstall,
		mcpServerURL,
		type CallLanguage,
		type ManualAgentID
	} from './guide.ts';

	type Channel = Pick<
		SocialAccount,
		| 'id'
		| 'platform'
		| 'account_avatar_url'
		| 'account_username'
		| 'slug'
		| 'account_id'
		| 'publishing_backend'
	>;

	let {
		channels,
		canConnect,
		connectedAgents
	}: {
		channels: readonly Channel[];
		canConnect: boolean;
		/** AI assistants signed in to this account. */
		connectedAgents: number;
	} = $props();

	const shownChannels = 8;
	const origin = globalThis.location.origin;
	const serverURL = mcpServerURL(origin);
	const apiBase = apiBaseURL(origin);
	const pastePrompt = m.postmovo_home_paste_prompt({ guide: agentsGuideURL, server: serverURL });
	const codingPrompt = m.postmovo_home_coding_prompt({ docs: docsIndexURL, api: apiBase });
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
			showToast(m.common_copied());
		} catch {
			showToast(m.postmovo_integrations_copy_failed(), 'error');
		}
	}

	// The connect dialog loads on first use, as in the sidebar.
	type ConnectDialogProps = { open?: boolean; onConnected: (accountIDs: string[]) => void };
	let ConnectDialog = $state.raw<Component<ConnectDialogProps, object, 'open'>>();
	let connectOpen = $state(false);
	async function openConnect() {
		ConnectDialog ??= (await import('#lib/components/compose/composer-connect-dialog.svelte'))
			.default;
		connectOpen = true;
	}
</script>

{#snippet cardLabel(icon: ThemeIconRole, label: string)}
	<p class="flex items-center gap-2 text-sm font-medium text-muted-foreground">
		<ThemeIcon role={icon} class="size-4" />{label}
	</p>
{/snippet}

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
	class="grid grid-cols-1 items-start gap-4 lg:grid-cols-[minmax(0,2fr)_minmax(0,3fr)]"
	aria-label={m.postmovo_home_quickstart()}
	data-testid="home-guide"
>
	<div class="flex flex-col gap-4">
		<div class="rounded-xl border bg-card p-5" data-testid="home-guide-channels">
			<div class="flex items-center gap-2">
				{@render cardLabel('plugin', m.postmovo_sidebar_channels())}
				{#if channels.length > 0}
					<Badge tone="success" class="ms-auto" data-testid="home-guide-channel-count">
						{m.postmovo_home_channels_count({ count: channels.length })}
					</Badge>
				{/if}
			</div>
			<div class="mt-3 flex flex-wrap items-end gap-4">
				<div class="min-w-0 flex-1 basis-56">
					<h2 class="text-lg font-semibold">{m.postmovo_home_channels_title()}</h2>
					<p class="mt-1 text-sm text-muted-foreground">{m.postmovo_home_channels_body()}</p>
				</div>
				{#if canConnect}
					<Button
						variant={channels.length > 0 ? 'outline' : 'focal'}
						class="min-h-11 md:min-h-9"
						data-testid="home-guide-connect"
						onclick={() => void openConnect()}
					>
						{channels.length > 0 ? m.postmovo_sidebar_connect_more() : m.common_connect()}
					</Button>
				{/if}
			</div>
			{#if channels.length > 0}
				<ul class="mt-4 flex flex-wrap items-center gap-2 border-t pt-4">
					{#each channels.slice(0, shownChannels) as channel (channel.id)}
						<li>
							<a
								href={resolveAppPath(`/publications?channel=${encodeURIComponent(channel.id)}`)}
								class="block rounded-full focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
								title={destinationAccountLabel(channel)}
							>
								<SocialAccountAvatar
									name={destinationAccountLabel(channel)}
									platform={channel.platform}
									avatarUrl={channel.account_avatar_url}
									size="sm"
								/>
							</a>
						</li>
					{/each}
					{#if channels.length > shownChannels}
						<li class="text-sm text-muted-foreground">+{channels.length - shownChannels}</li>
					{/if}
				</ul>
			{/if}
		</div>

		<div class="rounded-xl border bg-card p-5" data-testid="home-guide-agents">
			<div class="flex items-center gap-2">
				{@render cardLabel('assistant', m.postmovo_home_chat_agents())}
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
						class="flex items-center gap-3 border-b py-1.5 last:border-b-0"
						data-testid={`home-guide-agent-${agent.id}`}
					>
						<span
							class="grid size-7 shrink-0 place-items-center rounded-md bg-muted text-xs font-semibold"
							aria-hidden="true">{agent.name.slice(0, 1)}</span
						>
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
		</div>
	</div>

	<div class="rounded-xl border bg-card p-5" data-testid="home-guide-quickstart">
		<div class="flex items-center gap-2">
			{@render cardLabel('launch', m.postmovo_home_quickstart())}
			<Button
				variant="outline"
				size="sm"
				class="ms-auto min-h-11 md:min-h-8"
				href={resolveAppPath('/settings?tab=developer')}
				data-testid="home-guide-manage-keys"
			>
				<ThemeIcon role="key" class="size-4" />{m.postmovo_home_manage_keys()}
			</Button>
		</div>

		<Tabs.Root value={tab} onValueChange={(next) => (tab = next)} class="mt-4">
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
					<p class="text-sm text-muted-foreground">
						{m.postmovo_home_paste_note()}
						<a
							href="https://postmovo.com/agents"
							target="_blank"
							rel="noreferrer"
							class="rounded-sm font-medium text-foreground underline-offset-2 hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
							>{m.postmovo_home_all_agents()}</a
						>
					</p>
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
</section>

{#if ConnectDialog}
	<ConnectDialog bind:open={connectOpen} onConnected={() => ui.refreshWorkspaceSetup()} />
{/if}
