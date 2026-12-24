<script lang="ts">
	// PostMovo fork: the Feedback button of the top bar. Its box sends what is
	// written to the support mailbox; the text stays when sending fails.
	import { Heart } from '@lucide/svelte';
	import { Button } from '@openpost/ui/components/button';
	import * as Popover from '@openpost/ui/components/popover';
	import { Textarea } from '@openpost/ui/components/textarea';
	import { client } from '#lib/api/client.ts';
	import { apiProblem, toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { isSubmitShortcut } from '#lib/shortcuts.ts';
	import { showToast } from '#lib/toast.ts';

	const maxLength = 1800;

	let open = $state(false);
	let message = $state('');
	let sending = $state(false);
	let failure = $state('');
	const text = $derived(message.trim());

	async function send(event?: SubmitEvent) {
		event?.preventDefault();
		if (!text || sending) return;
		sending = true;
		failure = '';
		try {
			const result = await client.POST('/feedback', { body: { message: text } });
			if (result.error !== undefined) throw apiProblem(result);
			message = '';
			open = false;
			showToast(m.postmovo_feedback_sent(), 'success');
		} catch (error) {
			failure = toUserMessage(error, m.postmovo_feedback_failed());
		} finally {
			sending = false;
		}
	}
</script>

<Popover.Root bind:open>
	<Popover.Trigger>
		{#snippet child({ props })}
			<Button {...props} variant="outline" data-testid="top-bar-feedback">
				<Heart aria-hidden="true" />{m.review_feedback()}
			</Button>
		{/snippet}
	</Popover.Trigger>
	<Popover.Content align="end" class="w-[21.25rem] rounded-none p-2">
		<form class="grid gap-2" onsubmit={send}>
			<Textarea
				bind:value={message}
				class="min-h-24 resize-none"
				maxlength={maxLength}
				placeholder={m.postmovo_feedback_placeholder()}
				aria-label={m.review_feedback()}
				aria-invalid={failure ? true : undefined}
				onkeydown={(event) => {
					if (isSubmitShortcut(event)) void send();
				}}
			/>
			<div class="flex items-center justify-between gap-2">
				<p
					class={['min-w-0 text-xs', failure ? 'text-destructive' : 'text-muted-foreground']}
					role={failure ? 'alert' : undefined}
				>
					{failure || m.postmovo_feedback_note()}
				</p>
				<Button type="submit" size="sm" disabled={!text || sending}>{m.messages_send()}</Button>
			</div>
		</form>
	</Popover.Content>
</Popover.Root>
