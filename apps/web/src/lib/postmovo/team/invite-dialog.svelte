<script lang="ts">
	// Invites people to the workspace. The server answers each with a link that
	// is shown once, so the dialog stays open on them.
	import { untrack } from 'svelte';
	import { Button } from '@openpost/ui/components/button';
	import * as Dialog from '@openpost/ui/components/dialog';
	import { Textarea } from '@openpost/ui/components/textarea';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import AppSelect from '#lib/components/app-select.svelte';
	import FormField from '#lib/components/form-field.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import CopyLine from '../kit/copy-line.svelte';
	import { addressProblem, inviteLimit, typedAddresses, type InviteResult } from './invitations.ts';
	import { isTeamRole, roleDescription, roleLabel, teamRoles, type TeamRole } from './members.ts';

	let {
		open = $bindable(false),
		workspaceName,
		reviewOnly,
		results = $bindable([]),
		oninvite
	}: {
		open?: boolean;
		workspaceName: string;
		/** Approvers here see only what they review. */
		reviewOnly: boolean;
		/** What became of the invitations just made; none shows the form. */
		results?: InviteResult[];
		oninvite: (addresses: string[], role: TeamRole) => Promise<InviteResult[]>;
	} = $props();

	const uid = $props.id();
	let text = $state('');
	let touched = $state(false);
	let role = $state<TeamRole>('editor');
	let busy = $state(false);
	let failure = $state('');

	$effect(() => {
		if (!open) return;
		untrack(() => {
			text = '';
			touched = false;
			role = 'editor';
			failure = '';
		});
	});

	const addresses = $derived(typedAddresses(text));
	const problem = $derived(addressProblem(addresses));
	const refused = $derived(results.filter((result) => result.failure));

	async function send(event: SubmitEvent) {
		event.preventDefault();
		touched = true;
		if (busy || problem) return;
		busy = true;
		failure = '';
		try {
			const sent = await oninvite(addresses, role);
			// One address that failed is corrected where it was typed.
			if (sent.length === 1 && sent[0]?.failure) failure = sent[0].failure;
			else results = sent;
		} finally {
			busy = false;
		}
	}
	function correct() {
		text = refused.map((result) => result.email).join('\n');
		results = [];
	}
</script>

<Dialog.Root bind:open {busy}>
	<Dialog.Content class="sm:max-w-md" data-testid="team-invite">
		<Dialog.Header>
			<Dialog.Title>
				{results.length === 1
					? m.settings_invite_created()
					: results.length
						? m.postmovo_team_invite_results({
								sent: results.length - refused.length,
								total: results.length
							})
						: m.postmovo_team_invite_title({ workspace: workspaceName })}
			</Dialog.Title>
			{#if results.length === 1 && results[0]?.link}
				<Dialog.Description>{results[0].link.note}</Dialog.Description>
			{/if}
		</Dialog.Header>
		{#if results.length}
			<ul class="grid max-h-96 gap-4 overflow-y-auto" data-testid="team-invite-results">
				{#each results as result (result.email)}
					<li class="grid min-w-0 gap-1.5">
						{#if results.length > 1}<span class="truncate font-medium">{result.email}</span>{/if}
						{#if result.failure}
							<InlineNotice tone="error" message={result.failure} />
						{:else if result.link}
							{#if results.length > 1}
								<span class="text-muted-foreground">{result.link.note}</span>
							{/if}
							<div data-testid="team-invite-link" data-feedback-redact>
								<CopyLine value={result.link.url} label={m.postmovo_team_invite_link()} />
							</div>
						{/if}
					</li>
				{/each}
			</ul>
			<Dialog.Footer>
				{#if refused.length}
					<Button variant="outline" onclick={correct}>{m.postmovo_team_invite_correct()}</Button>
				{/if}
				<Button onclick={() => (open = false)}>{m.common_done()}</Button>
			</Dialog.Footer>
		{:else}
			<form class="grid gap-4" novalidate onsubmit={send}>
				<FormField
					id={`${uid}-email`}
					label={m.common_email()}
					description={m.postmovo_team_invite_hint({ count: inviteLimit })}
					error={problem}
					{touched}
				>
					{#snippet children({ id, describedBy, invalid })}
						<Textarea
							{id}
							rows={2}
							inputmode="email"
							autocomplete="off"
							spellcheck={false}
							placeholder="name@company.com"
							aria-describedby={describedBy}
							aria-invalid={invalid}
							bind:value={text}
							onblur={() => (touched = Boolean(text.trim()))}
							data-testid="team-invite-email"
						/>
					{/snippet}
				</FormField>
				<FormField
					id={`${uid}-role`}
					label={m.settings_role()}
					description={roleDescription(role, reviewOnly)}
				>
					{#snippet children({ id, describedBy })}
						<AppSelect
							{id}
							value={role}
							options={teamRoles.map((value) => ({ value, label: roleLabel(value) }))}
							ariaLabel={m.settings_role()}
							ariaDescribedBy={describedBy}
							onValueChange={(next) => {
								if (isTeamRole(next)) role = next;
							}}
						/>
					{/snippet}
				</FormField>
				{#if failure}<InlineNotice tone="error" message={failure} />{/if}
				<Dialog.Footer>
					<Button type="button" variant="outline" disabled={busy} onclick={() => (open = false)}
						>{m.common_cancel()}</Button
					>
					<Button type="submit" disabled={busy || !text.trim()}>
						<ThemeIcon role="send" class="size-4" />{m.settings_send_invite()}
					</Button>
				</Dialog.Footer>
			</form>
		{/if}
	</Dialog.Content>
</Dialog.Root>
