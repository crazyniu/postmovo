<script lang="ts">
	import * as Dialog from '@openpost/ui/components/dialog';
	import { Button } from '@openpost/ui/components/button';
	import { m } from '#lib/paraglide/messages.js';
	import { ProtectedIcon } from '@openpost/ui/themes/icons/index';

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

<Dialog.Root bind:open>
	<Dialog.Content aria-busy={Boolean(pendingAction)} showCloseButton={false} class="sm:max-w-lg">
		<Dialog.Header>
			<Dialog.Title>{m.draft_conflict_title()}</Dialog.Title>
			<Dialog.Description>{m.draft_conflict_body()}</Dialog.Description>
		</Dialog.Header>
		<Dialog.Footer class="sm:grid sm:grid-cols-2">
			<Button
				variant="outline"
				disabled={Boolean(pendingAction)}
				onclick={() => run('reload', onReload)}
			>
				{#if pendingAction === 'reload'}<ProtectedIcon
						icon="loading"
						class="size-4 animate-spin motion-reduce:animate-none"
					/>{/if}
				{m.draft_conflict_reload()}
			</Button>
			<Button
				variant="outline"
				disabled={Boolean(pendingAction)}
				onclick={() => run('copy', onSaveCopy)}
			>
				{#if pendingAction === 'copy'}<ProtectedIcon
						icon="loading"
						class="size-4 animate-spin motion-reduce:animate-none"
					/>{/if}
				{m.draft_conflict_copy()}
			</Button>
			<Button disabled={Boolean(pendingAction)} onclick={() => run('overwrite', onOverwrite)}>
				{#if pendingAction === 'overwrite'}<ProtectedIcon
						icon="loading"
						class="size-4 animate-spin motion-reduce:animate-none"
					/>{/if}
				{m.draft_conflict_overwrite()}
			</Button>
			<Button variant="ghost" disabled={Boolean(pendingAction)} onclick={() => (open = false)}>
				{m.common_keep_editing()}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
