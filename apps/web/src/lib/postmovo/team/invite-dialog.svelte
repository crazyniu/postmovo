<script lang="ts">
	// Invites a person to the workspace. The server answers with a link that is
	// shown once, so the dialog stays open on it.
	import { untrack } from 'svelte';
	import { Button } from '@openpost/ui/components/button';
	import * as Dialog from '@openpost/ui/components/dialog';
	import { Input } from '@openpost/ui/components/input';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import AppSelect from '#lib/components/app-select.svelte';
	import FormField from '#lib/components/form-field.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import CopyLine from '../kit/copy-line.svelte';
	import { isTeamRole, roleDescription, roleLabel, teamRoles, type TeamRole } from './members.ts';

	let {
		open = $bindable(false),
		workspaceName,
		reviewOnly,
		link,
		oninvite
	}: {
		open?: boolean;
		workspaceName: string;
		/** Approvers here see only what they review. */
		reviewOnly: boolean;
		/** The link of an invitation just made, and what to do with it. */
		link?: { url: string; note: string };
		/** Sends the invitation; answers with what went wrong, or nothing. */
		oninvite: (email: string, role: TeamRole) => Promise<string>;
	} = $props();

	const uid = $props.id();
	let email = $state('');
	let touched = $state(false);
	let role = $state<TeamRole>('editor');
	let busy = $state(false);
	let failure = $state('');

	$effect(() => {
		if (!open) return;
		untrack(() => {
			email = '';
			touched = false;
			role = 'editor';
			failure = '';
		});
	});

	const problem = $derived(
		!email.trim()
			? m.settings_invite_email_required()
			: /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email.trim())
				? ''
				: m.settings_invite_email_invalid()
	);

	async function send(event: SubmitEvent) {
		event.preventDefault();
		touched = true;
		if (busy || problem) return;
		busy = true;
		failure = '';
		try {
			failure = await oninvite(email.trim(), role);
		} finally {
			busy = false;
		}
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="sm:max-w-md" data-testid="team-invite">
		<Dialog.Header>
			<Dialog.Title>
				{link
					? m.settings_invite_created()
					: m.postmovo_team_invite_title({ workspace: workspaceName })}
			</Dialog.Title>
			{#if link}<Dialog.Description>{link.note}</Dialog.Description>{/if}
		</Dialog.Header>
		{#if link}
			<div data-testid="team-invite-link" data-feedback-redact>
				<CopyLine value={link.url} label={m.postmovo_team_invite_link()} />
			</div>
			<Dialog.Footer>
				<Button variant="focal" onclick={() => (open = false)}>{m.common_done()}</Button>
			</Dialog.Footer>
		{:else}
			<form class="grid gap-4" novalidate onsubmit={send}>
				<FormField id={`${uid}-email`} label={m.common_email()} error={problem} {touched}>
					{#snippet children({ id, describedBy, invalid })}
						<Input
							{id}
							type="email"
							autocomplete="off"
							placeholder="name@company.com"
							aria-describedby={describedBy}
							aria-invalid={invalid}
							bind:value={email}
							onblur={() => (touched = Boolean(email.trim()))}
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
					<Button type="button" variant="outline" onclick={() => (open = false)}
						>{m.common_cancel()}</Button
					>
					<Button type="submit" variant="focal" disabled={busy || !email.trim()}>
						<ThemeIcon role="send" class="size-4" />{m.settings_send_invite()}
					</Button>
				</Dialog.Footer>
			</form>
		{/if}
	</Dialog.Content>
</Dialog.Root>
