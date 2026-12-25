<script lang="ts">
	import * as AlertDialog from '@openpost/ui/components/alert-dialog';
	import { m } from '#lib/paraglide/messages.js';
	import type { UnsavedChangesContext } from '#lib/unsaved-changes.svelte.ts';

	interface Props {
		changes: UnsavedChangesContext;
	}

	let { changes }: Props = $props();
	const request = $derived(changes.request);
</script>

<AlertDialog.Root
	open={Boolean(request)}
	onOpenChange={(open) => {
		if (!open) changes.answer(false);
	}}
>
	<AlertDialog.Content data-testid="unsaved-changes-dialog">
		<AlertDialog.Header>
			<AlertDialog.Title>
				{request?.blocking
					? m.unsaved_changes_wait_title()
					: (request?.labels?.title ?? m.unsaved_changes_title())}
			</AlertDialog.Title>
			<AlertDialog.Description>{request?.message}</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			{#if request?.blocking}
				<AlertDialog.Action onclick={() => changes.answer(false)}
					>{m.common_done()}</AlertDialog.Action
				>
			{:else}
				<AlertDialog.Cancel>
					{request?.labels?.keep ?? m.common_keep_editing()}
				</AlertDialog.Cancel>
				<AlertDialog.Action variant="destructive" onclick={() => changes.answer(true)}>
					{request?.labels?.discard ?? m.unsaved_changes_discard()}
				</AlertDialog.Action>
			{/if}
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
