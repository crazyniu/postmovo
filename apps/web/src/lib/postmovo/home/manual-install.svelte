<script lang="ts">
	// PostMovo set up by hand in a coding agent: one command, or a few lines for
	// its config file.
	import { m } from '#lib/paraglide/messages.js';
	import CodeTabs from '../kit/code-tabs.svelte';
	import { manualAgents, manualInstall, type ManualAgentID } from './guide.ts';

	let { server }: { server: string } = $props();

	let agent = $state<ManualAgentID>('claude-code');
	const hints = {
		'claude-code': m.postmovo_home_manual_claude_code,
		codex: m.postmovo_home_manual_codex,
		cursor: m.postmovo_home_manual_cursor,
		'vs-code': m.postmovo_home_manual_vs_code
	} satisfies Record<ManualAgentID, () => string>;
</script>

<div class="grid gap-2">
	<CodeTabs
		bind:value={agent}
		options={manualAgents.map(({ id, name }) => ({ value: id, label: name }))}
		label={m.postmovo_home_agent_label()}
		lines={manualInstall(agent, server)}
		testId="home-manual"
	/>
	<p class="text-muted-foreground">{hints[agent]()}</p>
</div>
