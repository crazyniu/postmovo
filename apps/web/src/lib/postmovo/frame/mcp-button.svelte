<script lang="ts">
	// The MCP button of the top bar: the prompt that connects an assistant.
	// People who only approve connect none, so they do not see it.
	import { Plug } from '@lucide/svelte';
	import { Button } from '@openpost/ui/components/button';
	import * as Dialog from '@openpost/ui/components/dialog';
	import { isConfinedApprover } from '#lib/app-navigation.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import SetupPrompt from '../assistants/setup-prompt.svelte';

	let open = $state(false);
</script>

{#if !isConfinedApprover(workspaceCtx.currentWorkspace)}
	<Button variant="outline" onclick={() => (open = true)} data-testid="top-bar-mcp">
		<Plug aria-hidden="true" />MCP
	</Button>
	<Dialog.Root bind:open>
		<Dialog.Content class="sm:max-w-lg">
			<Dialog.Header>
				<Dialog.Title>{m.postmovo_home_paste_title()}</Dialog.Title>
				<Dialog.Description>{m.postmovo_settings_assistant_body()}</Dialog.Description>
			</Dialog.Header>
			<SetupPrompt />
		</Dialog.Content>
	</Dialog.Root>
{/if}
