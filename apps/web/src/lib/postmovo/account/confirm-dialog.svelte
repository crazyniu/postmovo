<script lang="ts">
	// Asks who someone is before a sensitive change: the password, or what they
	// sign in with instead. Fields the change needs stand above it.
	import { untrack, type Snippet } from 'svelte';
	import { Button } from '@openpost/ui/components/button';
	import * as Dialog from '@openpost/ui/components/dialog';
	import { Input } from '@openpost/ui/components/input';
	import { ProtectedIcon } from '@openpost/ui/themes/icons/index';
	import FormField from '#lib/components/form-field.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import type { Security } from './security.svelte.ts';

	let {
		open = $bindable(false),
		security,
		title,
		description = '',
		confirmLabel,
		destructive = false,
		ready = true,
		children,
		onconfirm,
		testId
	}: {
		open?: boolean;
		security: Security;
		title: string;
		description?: string;
		confirmLabel: string;
		/** Takes something away. */
		destructive?: boolean;
		/** Whether the fields above are filled in. */
		ready?: boolean;
		children?: Snippet;
		/** Makes the change; false leaves the dialog open. A thrown error is shown. */
		onconfirm: (password: string) => Promise<boolean>;
		testId?: string;
	} = $props();

	const uid = $props.id();
	let password = $state('');
	let busy = $state(false);
	let failure = $state('');

	$effect(() => {
		void open;
		untrack(() => {
			password = '';
			failure = '';
		});
	});

	async function confirm(event: SubmitEvent) {
		event.preventDefault();
		if (busy || !ready || !security.canConfirm(password)) return;
		busy = true;
		failure = '';
		try {
			if (await onconfirm(password)) open = false;
		} catch (cause) {
			failure = toUserMessage(cause, m.settings_action_failed());
		} finally {
			busy = false;
		}
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Content
		class="sm:max-w-md"
		aria-busy={busy}
		escapeKeydownBehavior={busy ? 'ignore' : 'close'}
		interactOutsideBehavior={busy ? 'ignore' : 'close'}
		data-testid={testId}
	>
		<Dialog.Header>
			<Dialog.Title>{title}</Dialog.Title>
			{#if description}<Dialog.Description>{description}</Dialog.Description>{/if}
		</Dialog.Header>
		<form class="grid gap-4" novalidate onsubmit={confirm}>
			{@render children?.()}
			{#if security.hasPassword}
				<FormField id={`${uid}-password`} label={m.settings_current_password()}>
					{#snippet children({ id, describedBy })}
						<Input
							{id}
							type="password"
							autocomplete="current-password"
							aria-describedby={describedBy}
							bind:value={password}
						/>
					{/snippet}
				</FormField>
			{:else}
				<p class="text-sm text-muted-foreground">{m.settings_step_up_body()}</p>
			{/if}
			{#if failure}<InlineNotice tone="error" message={failure} />{/if}
			<Dialog.Footer>
				<Button type="button" variant="outline" disabled={busy} onclick={() => (open = false)}
					>{m.common_cancel()}</Button
				>
				<Button
					type="submit"
					variant={destructive ? 'destructive' : 'focal'}
					disabled={busy || !ready || !security.canConfirm(password)}
				>
					{#if busy}<ProtectedIcon
							icon="loading"
							class="size-4 animate-spin motion-reduce:animate-none"
						/>{/if}{confirmLabel}</Button
				>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
