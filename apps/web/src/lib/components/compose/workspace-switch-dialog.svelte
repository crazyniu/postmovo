<script lang="ts">
	import type { ComposerWorkspaceSwitchState } from '#lib/composer/session.ts';
	import { Spinner } from '@openpost/ui/components/spinner';
	import * as AlertDialog from '@openpost/ui/components/alert-dialog';
	import { m } from '#lib/paraglide/messages.js';

	interface Props {
		/** The pending switch; the dialog is open while one exists. */
		state: ComposerWorkspaceSwitchState | null;
		editMode: boolean;
		onStay: () => void;
		onDiscard: () => void;
		onSave: () => void | Promise<void>;
	}

	// Asks whether to save, discard, or keep editing before the Workspace changes.
	let { state, editMode, onStay, onDiscard, onSave }: Props = $props();
</script>

<!-- While it saves, the question stays: it says so when that failed. -->
<AlertDialog.Root
	bind:open={() => state !== null, (open) => !open && state && !state.intent && onStay()}
>
	<AlertDialog.Content
		class="data-[size=default]:sm:max-w-lg"
		data-testid="composer-workspace-switch-dialog"
	>
		<AlertDialog.Header>
			<AlertDialog.Title>{m.compose_workspace_switch_title()}</AlertDialog.Title>
			<AlertDialog.Description>
				{m.compose_workspace_switch_body({
					workspace: state?.toWorkspaceName ?? ''
				})}
			</AlertDialog.Description>
		</AlertDialog.Header>
		{#if state?.error}
			<p class="text-sm text-destructive" role="alert">{state.error}</p>
		{/if}
		<AlertDialog.Footer class="gap-2 sm:justify-between">
			<AlertDialog.Cancel variant="ghost" disabled={Boolean(state?.intent)}>
				{m.compose_workspace_switch_stay()}
			</AlertDialog.Cancel>
			<div class="flex flex-col-reverse gap-2 sm:flex-row">
				<AlertDialog.Action
					variant="destructive"
					onclick={onDiscard}
					disabled={Boolean(state?.intent)}
				>
					{m.compose_workspace_switch_discard()}
				</AlertDialog.Action>
				<AlertDialog.Action
					onclick={onSave}
					disabled={Boolean(state?.intent)}
					aria-busy={state?.intent === 'save'}
				>
					{#if state?.intent === 'save'}
						<Spinner />
					{/if}
					{editMode ? m.common_save_changes() : m.common_save_draft()}
				</AlertDialog.Action>
			</div>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>
