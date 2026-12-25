<script lang="ts" module>
	/** What the server gives an authenticator app to begin with. */
	export interface AuthenticatorSetup {
		challenge_id: string;
		manual_entry_key: string;
		qr_code_data_url: string;
	}
	/** A set of recovery codes that counts only once the person says it is saved. */
	export interface RecoverySet {
		for: 'setup' | 'replace';
		challenge_id: string;
		codes: readonly string[];
	}
</script>

<script lang="ts">
	// Sets up an authenticator app: the key, a first code, then the recovery
	// codes. A new set of recovery codes is shown here too.
	import { Button } from '@openpost/ui/components/button';
	import { Checkbox } from '@openpost/ui/components/checkbox';
	import * as Dialog from '@openpost/ui/components/dialog';
	import { Input } from '@openpost/ui/components/input';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { client } from '#lib/api/client.ts';
	import FormField from '#lib/components/form-field.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { showToast } from '#lib/toast.ts';
	import { getOptionalUnsavedChanges } from '#lib/unsaved-changes.svelte.ts';
	import CopyLine from '../kit/copy-line.svelte';
	import { copyText } from '../kit/copy.ts';
	import { answered, type Security } from './security.svelte.ts';

	let {
		security,
		setup = $bindable(),
		recovery = $bindable(),
		ondone
	}: {
		security: Security;
		setup?: AuthenticatorSetup;
		recovery?: RecoverySet;
		/** The recovery codes count from now on. */
		ondone: () => void;
	} = $props();

	const uid = $props.id();
	const open = $derived(setup !== undefined || recovery !== undefined);
	let code = $state('');
	let saved = $state(false);
	let busy = $state(false);
	let failure = $state('');

	const unsavedChanges = getOptionalUnsavedChanges();
	$effect(() => {
		unsavedChanges?.set(
			'recovery-codes',
			recovery !== undefined,
			m.settings_recovery_codes_unsaved_changes()
		);
		return () => unsavedChanges?.clear('recovery-codes');
	});

	function leave() {
		setup = undefined;
		recovery = undefined;
		code = '';
		saved = false;
		failure = '';
	}
	function discard() {
		if (recovery)
			showToast(
				recovery.for === 'setup'
					? m.settings_recovery_codes_setup_discarded()
					: m.settings_recovery_codes_regeneration_discarded(),
				'success'
			);
		leave();
	}

	async function run(work: () => Promise<void>) {
		if (busy) return;
		busy = true;
		failure = '';
		try {
			await work();
		} catch (cause) {
			failure = toUserMessage(cause, m.settings_action_failed());
		} finally {
			busy = false;
		}
	}

	function check(event: SubmitEvent) {
		event.preventDefault();
		if (!setup || code.length !== 6) return;
		const { challenge_id } = setup;
		void run(async () => {
			const samePerson = security.begin();
			const answer = answered(
				await client.POST('/auth/security/totp/confirm', { body: { challenge_id, code } })
			);
			if (!samePerson()) return;
			recovery = {
				for: 'setup',
				challenge_id: answer.challenge_id,
				codes: answer.recovery_codes ?? []
			};
			setup = undefined;
		});
	}

	function activate() {
		if (!recovery || !saved) return;
		const { challenge_id, for: purpose } = recovery;
		const body = { challenge_id, recovery_codes_saved: true };
		void run(async () => {
			const samePerson = security.begin();
			const status = answered(
				purpose === 'setup'
					? await client.POST('/auth/security/totp/enable', { body })
					: await client.POST('/auth/security/totp/recovery-codes/activate', { body })
			);
			if (!samePerson()) return;
			security.update(status);
			showToast(
				purpose === 'setup'
					? m.settings_authenticator_enabled_notice()
					: m.settings_recovery_codes_replaced(),
				'success'
			);
			leave();
			ondone();
		});
	}

	const file = $derived(
		[
			m.settings_recovery_codes_file_title(),
			m.settings_recovery_codes_file_warning(),
			'',
			...(recovery?.codes ?? []),
			''
		].join('\n')
	);
	function download() {
		const url = URL.createObjectURL(new Blob([file], { type: 'text/plain;charset=utf-8' }));
		const anchor = document.createElement('a');
		anchor.href = url;
		anchor.download = 'postmovo-recovery-codes.txt';
		anchor.click();
		setTimeout(() => URL.revokeObjectURL(url), 0);
		showToast(m.settings_recovery_codes_downloaded(), 'success');
	}
</script>

<!-- A click beside the dialog must not lose codes that are shown only once. -->
<Dialog.Root bind:open={() => open, (next) => next || discard()}>
	<Dialog.Content
		class="sm:max-w-md"
		aria-busy={busy}
		escapeKeydownBehavior={busy || recovery ? 'ignore' : 'close'}
		interactOutsideBehavior="ignore"
		data-feedback-redact
		data-testid="authenticator-dialog"
	>
		{#if recovery}
			<Dialog.Header>
				<Dialog.Title>
					{recovery.for === 'setup'
						? m.settings_recovery_codes_setup_title()
						: m.settings_recovery_codes_regenerate_title()}
				</Dialog.Title>
				<Dialog.Description>
					{m.settings_recovery_codes_once_body()}
					{#if recovery.for === 'replace'}{m.settings_recovery_codes_old_active_until_replace()}{/if}
				</Dialog.Description>
			</Dialog.Header>
			<ol
				dir="ltr"
				class="grid grid-cols-2 gap-x-4 gap-y-1 rounded-lg border bg-background p-3 font-mono text-sm"
				aria-label={m.settings_recovery_codes_list_label()}
				data-testid="recovery-code-list"
			>
				{#each recovery.codes as entry (entry)}<li class="break-all">{entry}</li>{/each}
			</ol>
			<div class="flex flex-wrap gap-2">
				<Button type="button" variant="outline" onclick={() => void copyText(file)}>
					<ThemeIcon role="copy" class="size-4" />{m.settings_copy_recovery_codes()}
				</Button>
				<Button type="button" variant="outline" onclick={download}>
					<ThemeIcon role="download" class="size-4" />{m.common_download()}
				</Button>
			</div>
			<InlineNotice tone="warning" message={m.settings_recovery_codes_warning()} />
			<label class="flex items-start gap-2.5 text-sm">
				<Checkbox class="mt-0.5" checked={saved} onCheckedChange={(on) => (saved = on === true)} />
				{m.settings_recovery_codes_saved_acknowledgement()}
			</label>
			{#if failure}<InlineNotice tone="error" message={failure} />{/if}
			<Dialog.Footer>
				<Button variant="outline" disabled={busy} onclick={discard}
					>{m.settings_discard_recovery_codes()}</Button
				>
				<Button disabled={busy || !saved} onclick={activate}
					>{recovery.for === 'setup'
						? m.settings_enable_authenticator()
						: m.settings_replace_recovery_codes()}</Button
				>
			</Dialog.Footer>
		{:else if setup}
			<Dialog.Header>
				<Dialog.Title>{m.settings_totp_setup_scan_title()}</Dialog.Title>
				<Dialog.Description>{m.settings_totp_setup_scan_body()}</Dialog.Description>
			</Dialog.Header>
			<form class="grid gap-4" novalidate onsubmit={check}>
				<img
					src={setup.qr_code_data_url}
					alt={m.settings_totp_setup_qr_alt()}
					class="size-44 justify-self-center rounded-lg border bg-white p-2"
					data-testid="totp-setup-qr-code"
				/>
				<div class="grid gap-1.5 text-sm">
					<p class="text-muted-foreground">{m.settings_totp_setup_manual_body()}</p>
					<CopyLine value={setup.manual_entry_key} label={m.settings_manual_key()} />
				</div>
				<FormField id={`${uid}-code`} label={m.settings_totp_code()}>
					{#snippet children({ id, describedBy })}
						<Input
							{id}
							inputmode="numeric"
							autocomplete="one-time-code"
							maxlength={6}
							placeholder="123456"
							aria-describedby={describedBy}
							bind:value={code}
						/>
					{/snippet}
				</FormField>
				{#if failure}<InlineNotice tone="error" message={failure} />{/if}
				<Dialog.Footer>
					<Button type="button" variant="outline" disabled={busy} onclick={leave}
						>{m.common_cancel()}</Button
					>
					<Button type="submit" disabled={busy || !/^\d{6}$/.test(code)}
						>{m.compose_ai_continue()}</Button
					>
				</Dialog.Footer>
			</form>
		{/if}
	</Dialog.Content>
</Dialog.Root>
