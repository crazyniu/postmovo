<script lang="ts">
	// PostMovo set up by hand in a coding agent: one command, or a few lines for
	// its config file.
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import { copyText } from '../kit/copy.ts';
	import Segmented from '../segmented.svelte';
	import { manualAgents, manualInstall, type ManualAgentID } from './guide.ts';

	let { server }: { server: string } = $props();

	let agent = $state<ManualAgentID>('claude-code');
	const lines = $derived(manualInstall(agent, server));
	const hints = {
		'claude-code': m.postmovo_home_manual_claude_code,
		codex: m.postmovo_home_manual_codex,
		cursor: m.postmovo_home_manual_cursor,
		'vs-code': m.postmovo_home_manual_vs_code
	} satisfies Record<ManualAgentID, () => string>;
</script>

<div class="grid gap-2">
	<div data-slot="code-box">
		<div data-slot="code-box-head">
			<Segmented
				value={agent}
				options={manualAgents.map(({ id, name }) => ({ value: id, label: name }))}
				label={m.postmovo_home_agent_label()}
				onchange={(next) => (agent = next)}
				optionTestid="home-manual"
			/>
			<Button
				variant="ghost"
				size="icon-sm"
				aria-label={m.common_copy()}
				title={m.common_copy()}
				onclick={() => void copyText(lines)}
			>
				<ThemeIcon role="copy" class="size-4" />
			</Button>
		</div>
		<pre class="font-mono" dir="ltr" data-testid="home-manual-lines"><code>{lines}</code></pre>
	</div>
	<p class="text-muted-foreground">{hints[agent]()}</p>
</div>
