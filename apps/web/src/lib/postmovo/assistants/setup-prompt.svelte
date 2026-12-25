<script lang="ts">
	// One text sets PostMovo up in any assistant or agent: it adds the server
	// itself, or says where to click.
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import { agentsGuideURL, agentsPageURL } from '../home/guide.ts';
	import { copyText } from '../kit/copy.ts';
	import { createMcpAddress } from '../service-addresses.svelte.ts';

	const address = createMcpAddress();
	const prompt = $derived(
		m.postmovo_home_paste_prompt({ guide: agentsGuideURL, server: address.current })
	);
</script>

<div class="grid gap-3">
	<div data-slot="copy-line">
		<code class="font-sans" data-testid="setup-prompt">{prompt}</code>
	</div>
	<Button onclick={() => void copyText(prompt)} data-testid="setup-prompt-copy">
		<ThemeIcon role="copy" class="size-4" />{m.postmovo_settings_copy_prompt()}
	</Button>
	<p class="text-muted-foreground">
		{m.postmovo_home_paste_note()}
		<a href={agentsPageURL} target="_blank" rel="noreferrer" class="text-foreground hover:underline"
			>{m.postmovo_home_all_agents()}</a
		>
	</p>
</div>
