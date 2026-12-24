<script lang="ts">
	// How an AI assistant is connected: PostMovo's address for it, and a guide
	// for each of the known ones.
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import AgentMark from '../home/agent-mark.svelte';
	import { agentGuideURL, chatAgents, manualInstall } from '../home/guide.ts';
	import CopyLine from '../kit/copy-line.svelte';
	import { copyText } from '../kit/copy.ts';
	import SettingRow from '../kit/setting-row.svelte';
	import SettingSection from '../kit/setting-section.svelte';
	import { createMcpAddress } from '../service-addresses.svelte.ts';

	const address = createMcpAddress();
	const server = $derived(address.current);

	const prompt = (agent: { id: string; name: string }) =>
		m.postmovo_home_agent_prompt({ agent: agent.name, guide: agentGuideURL(agent.id), server });
</script>

<SettingSection
	title={m.postmovo_api_integrations_connect()}
	description={m.postmovo_settings_assistant_body()}
	testId="connect-assistant"
>
	<SettingRow
		label={m.accounts_mastodon_server_address()}
		description={m.postmovo_settings_server_address_hint()}
	>
		{#snippet below()}
			<CopyLine value={server} label={m.accounts_mastodon_server_address()} testId="mcp-address" />
		{/snippet}
	</SettingRow>
	{#each chatAgents as agent (agent.id)}
		<SettingRow label={agent.name}>
			{#snippet lead()}<AgentMark agent={agent.id} class="size-5" />{/snippet}
			<Button
				variant="outline"
				aria-label={m.postmovo_home_copy_setup_prompt({ agent: agent.name })}
				onclick={() => void copyText(prompt(agent))}
				><ThemeIcon role="copy" class="size-4" />{m.postmovo_settings_copy_prompt()}</Button
			>
			<Button
				variant="outline"
				href={agentGuideURL(agent.id)}
				target="_blank"
				rel="noreferrer"
				aria-label={`${m.postmovo_integrations_setup_guide()}: ${agent.name}`}
				>{m.postmovo_integrations_setup_guide()}<ThemeIcon
					role="external-link"
					class="size-4"
				/></Button
			>
		</SettingRow>
	{/each}
	<SettingRow label="Claude Code" description={m.postmovo_integrations_code_step_sign_in()}>
		{#snippet lead()}<AgentMark agent="claude" class="size-5" />{/snippet}
		{#snippet below()}
			<CopyLine value={manualInstall('claude-code', server)} label="Claude Code" />
		{/snippet}
	</SettingRow>
</SettingSection>
