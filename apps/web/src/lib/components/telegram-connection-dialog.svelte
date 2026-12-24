<script lang="ts">
	// PostMovo fork: two steps instead of a chat ID nobody knows. The dialog
	// watches the command and closes once the channel is connected.
	import { toUserMessage } from '#lib/errors.ts';
	import { onMount } from 'svelte';
	import { client } from '#lib/api/client.ts';
	import type { components } from '#lib/api/types.js';
	import { m } from '#lib/paraglide/messages.js';
	import * as Dialog from '@openpost/ui/components/dialog';
	import { Button } from '@openpost/ui/components/button';
	import { Input } from '@openpost/ui/components/input';
	import { ProtectedIcon } from '@openpost/ui/themes/icons/index';
	import CopyButton from '#lib/components/copy-button.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';

	let {
		workspaceID,
		onClose,
		onConnected
	}: {
		workspaceID: string;
		onClose: () => void;
		/** The channel is connected; the owner loads it, names it and closes this. */
		onConnected: () => void;
	} = $props();

	const pollEvery = 2000;
	function failureMessage(reason: string | undefined) {
		if (reason === 'bot_not_admin' || reason === 'bot_cannot_post')
			return m.accounts_telegram_failed_permission();
		if (reason === 'connected_elsewhere') return m.accounts_telegram_failed_elsewhere();
		return m.accounts_connect_failed();
	}

	let command = $state<components['schemas']['IssueTelegramConnectionCodeResponse'] | null>(null);
	let error = $state('');
	let disposed = false;
	let timer: ReturnType<typeof setTimeout> | undefined;

	const botURL = $derived(`https://t.me/${encodeURIComponent(command?.bot_username ?? '')}`);

	onMount(() => {
		void issue();
		return () => {
			disposed = true;
			clearTimeout(timer);
		};
	});

	async function issue() {
		clearTimeout(timer);
		error = '';
		command = null;
		try {
			const { data, error: failure } = await client.POST('/accounts/telegram/connection-code', {
				body: { workspace_id: workspaceID }
			});
			if (disposed) return;
			if (failure || !data) {
				error = toUserMessage(failure, m.accounts_connect_failed());
				return;
			}
			command = data;
			watch(data);
		} catch (cause) {
			if (!disposed) error = toUserMessage(cause, m.accounts_connect_failed());
		}
	}

	function watch(issued: components['schemas']['IssueTelegramConnectionCodeResponse']) {
		timer = setTimeout(() => void check(issued), pollEvery);
	}

	async function check(issued: components['schemas']['IssueTelegramConnectionCodeResponse']) {
		const { data } = await client
			.GET('/accounts/telegram/connection-code/{id}', { params: { path: { id: issued.id } } })
			.catch(() => ({ data: undefined }));
		if (disposed || command?.id !== issued.id) return;
		if (data?.state === 'connected') return onConnected();
		if (data?.state === 'failed') {
			error = failureMessage(data.reason);
			return;
		}
		if (new Date(issued.expires_at).getTime() <= Date.now()) return void issue();
		watch(issued);
	}
</script>

<Dialog.Root
	open
	onOpenChange={(open) => {
		if (!open) onClose();
	}}
>
	<Dialog.Content class="sm:max-w-md">
		<Dialog.Header>
			<Dialog.Title>{m.accounts_telegram_title()}</Dialog.Title>
		</Dialog.Header>
		{#if error}
			<InlineNotice tone="error" message={error}>
				{#snippet actions()}
					<Button variant="outline" size="sm" onclick={issue}>{m.common_retry()}</Button>
				{/snippet}
			</InlineNotice>
		{:else if command}
			<ol class="min-w-0 list-decimal space-y-5 ps-5 text-sm marker:font-medium">
				<li class="space-y-2">
					<p class="font-medium">
						{m.accounts_telegram_step_add({ bot: `@${command.bot_username}` })}
					</p>
					<div class="flex flex-wrap gap-2">
						<Button
							variant="outline"
							href={`${botURL}?startchannel&admin=post_messages+edit_messages+delete_messages`}
							target="_blank"
							rel="noopener noreferrer">{m.accounts_telegram_add_channel()}</Button
						>
						<Button
							variant="outline"
							href={`${botURL}?startgroup&admin=delete_messages`}
							target="_blank"
							rel="noopener noreferrer">{m.accounts_telegram_add_group()}</Button
						>
					</div>
				</li>
				<li class="space-y-2">
					<p class="font-medium">{m.accounts_telegram_step_post()}</p>
					<div class="flex gap-2">
						<Input
							class="min-w-0 flex-1"
							aria-label={m.accounts_telegram_command()}
							value={command.code}
							readonly
							spellcheck="false"
							onfocus={(event) => event.currentTarget.select()}
						/>
						<CopyButton
							value={command.code}
							scopeKey={command.id}
							errorMessage={m.interaction_copy_failed()}
						/>
					</div>
					<p class="text-muted-foreground">{m.accounts_telegram_delete_command()}</p>
				</li>
			</ol>
			<p class="flex items-center gap-2 text-sm text-muted-foreground" role="status">
				<ProtectedIcon icon="loading" class="size-4 animate-spin motion-reduce:animate-none" />
				{m.accounts_telegram_waiting()}
			</p>
		{:else}
			<p class="flex items-center gap-2 text-sm text-muted-foreground" role="status">
				<ProtectedIcon icon="loading" class="size-4 animate-spin motion-reduce:animate-none" />
				{m.common_loading()}
			</p>
		{/if}
	</Dialog.Content>
</Dialog.Root>
