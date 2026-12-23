<script lang="ts">
	// PostMovo fork: the plans panel as Buffer's "Change your plan" dialog.
	import * as Dialog from '@openpost/ui/components/dialog';
	import { m } from '#lib/paraglide/messages.js';
	import { planDialog } from './plan-dialog-state.svelte.ts';
	import PlansPanel from './plans-panel.svelte';
</script>

<Dialog.Root bind:open={planDialog.open}>
	<Dialog.Content
		class="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-5xl"
		data-testid="plan-dialog"
	>
		<Dialog.Header>
			<Dialog.Title class="text-xl">{m.postmovo_plan_dialog_title()}</Dialog.Title>
		</Dialog.Header>
		<PlansPanel onNavigate={() => (planDialog.open = false)} />
	</Dialog.Content>
</Dialog.Root>
