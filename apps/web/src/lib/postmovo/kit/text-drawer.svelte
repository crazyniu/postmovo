<script lang="ts">
	// Writes a text people use again and again, under a title to find it by.
	import { untrack, type Snippet } from 'svelte';
	import { Button } from '@openpost/ui/components/button';
	import * as Drawer from '@openpost/ui/components/drawer';
	import { Input } from '@openpost/ui/components/input';
	import { Textarea } from '@openpost/ui/components/textarea';
	import FormField from '#lib/components/form-field.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';

	let {
		open = $bindable(false),
		heading,
		text,
		textLabel,
		titlePlaceholder,
		textPlaceholder,
		maxlength,
		onsave,
		saveFailed,
		children,
		testId
	}: {
		open?: boolean;
		heading: string;
		/** The text to change; a new one without it. */
		text?: { title: string; body: string };
		textLabel: string;
		titlePlaceholder: string;
		textPlaceholder: string;
		maxlength: number;
		onsave: (title: string, body: string) => Promise<void>;
		saveFailed: string;
		/** Further choices under the text. */
		children?: Snippet;
		testId?: string;
	} = $props();

	const uid = $props.id();
	let title = $state('');
	let body = $state('');
	let busy = $state(false);
	let failure = $state('');
	const ready = $derived(Boolean(title.trim() && body.trim()));

	$effect(() => {
		if (!open) return;
		untrack(() => {
			title = text?.title ?? '';
			body = text?.body ?? '';
			failure = '';
		});
	});

	async function save(event: SubmitEvent) {
		event.preventDefault();
		if (busy || !ready) return;
		busy = true;
		failure = '';
		try {
			await onsave(title.trim(), body);
			open = false;
		} catch (cause) {
			failure = toUserMessage(cause, saveFailed);
		} finally {
			busy = false;
		}
	}
</script>

<Drawer.Root bind:open {busy}>
	<Drawer.Content data-testid={testId}>
		<Drawer.Header title={heading} />
		<form class="contents" novalidate onsubmit={save}>
			<Drawer.Body>
				<FormField id={`${uid}-title`} label={m.workflows_sample_title()}>
					{#snippet children({ id })}
						<Input {id} bind:value={title} maxlength={100} placeholder={titlePlaceholder} />
					{/snippet}
				</FormField>
				<FormField id={`${uid}-text`} label={textLabel}>
					{#snippet children({ id })}
						<Textarea {id} bind:value={body} rows={8} {maxlength} placeholder={textPlaceholder} />
					{/snippet}
				</FormField>
				{@render children?.()}
				{#if failure}<InlineNotice tone="error" message={failure} />{/if}
			</Drawer.Body>
			<Drawer.Footer>
				<Button type="button" variant="outline" disabled={busy} onclick={() => (open = false)}
					>{m.common_cancel()}</Button
				>
				<Button type="submit" disabled={busy || !ready}>{m.common_save()}</Button>
			</Drawer.Footer>
		</form>
	</Drawer.Content>
</Drawer.Root>
