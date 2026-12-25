<script lang="ts">
	import * as AlertDialog from '@openpost/ui/components/alert-dialog';
	import { Spinner } from '@openpost/ui/components/spinner';
	import { m } from '#lib/paraglide/messages.js';

	interface Props {
		open?: boolean;
		onReload: () => void | Promise<void>;
		onSaveCopy: () => void | Promise<void>;
		onOverwrite: () => void | Promise<void>;
	}

	let { open = $bindable(false), onReload, onSaveCopy, onOverwrite }: Props = $props();
	let pendingAction = $state<'reload' | 'copy' | 'overwrite' | ''>('');

	async function run(
		action: 'reload' | 'copy' | 'overwrite',
		callback: () => void | Promise<void>
	) {
		if (pendingAction) return;
		pendingAction = action;
		try {
			await callback();
			open = false;
		} finally {
			pendingAction = '';
		}
	}
</script>

<AlertDialog.Root bind:open>
	<AlertDialog.Content aria-busy={Boolean(pendingAction)} class="data-[size=default]:sm:max-w-lg">
		<AlertDialog.Header>
			<AlertDialog.Title>{m.draft_conflict_title()}</AlertDialog.Title>
			<AlertDialog.Description>{m.draft_conflict_body()}</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer class="sm:grid sm:grid-cols-2">
			<AlertDialog.Action
				variant="outline"
				disabled={Boolean(pendingAction)}
				onclick={() => run('reload', onReload)}
			>
				{#if pendingAction === 'reload'}<Spinner />{/if}
				{m.draft_conflict_reload()}
			</AlertDialog.Action>
			<AlertDialog.Action
				variant="outline"
				disabled={Boolean(pendingAction)}
				onclick={() => run('copy', onSaveCopy)}
			>
				{#if pendingAction === 'copy'}<Spinner />{/if}
				{m.draft_conflict_copy()}
			</AlertDialog.Action>
			<AlertDialog.Action
				disabled={Boolean(pendingAction)}
				onclick={() => run('overwrite', onOverwrite)}
			>
				{#if pendingAction === 'overwrite'}<Spinner />{/if}
				{m.draft_conflict_overwrite()}
			</AlertDialog.Action>
			<AlertDialog.Cancel variant="ghost" disabled={Boolean(pendingAction)}>
				{m.common_keep_editing()}
			</AlertDialog.Cancel>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
