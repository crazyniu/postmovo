<script lang="ts" module>
	import type { HTMLInputAttributes } from 'svelte/elements';

	/** One credential the provider needs. `value` is a getter and setter over the owner's state. */
	export interface CredentialField {
		id: string;
		label: string;
		value: string;
		kind?: 'text' | 'password' | 'textarea';
		placeholder?: string;
		autocomplete?: HTMLInputAttributes['autocomplete'];
		help?: string;
	}
</script>

<script lang="ts">
	import type { Snippet } from 'svelte';
	import * as Dialog from '@openpost/ui/components/dialog';
	import { Button } from '@openpost/ui/components/button';
	import { Input } from '@openpost/ui/components/input';
	import { Textarea } from '@openpost/ui/components/textarea';
	import FormField from '#lib/components/form-field.svelte';
	import PasswordInput from '#lib/components/password-input.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { m } from '#lib/paraglide/messages.js';

	/**
	 * The connect dialog for providers that take typed credentials (Bluesky,
	 * dev/null, Discord webhooks, Mastodon and Pixelfed servers). Every field is
	 * required and checked under the field before the owner's submit runs.
	 */
	interface Props {
		open?: boolean;
		title: string;
		description?: string;
		/** The page the description sends people to; the description becomes the link. */
		descriptionHref?: string;
		fields: CredentialField[];
		loading: boolean;
		error: string;
		loadingLabel?: string;
		wide?: boolean;
		/** What is kept of a secret typed here: itself, or only the sign-in it opens. */
		keeps?: 'key' | 'session';
		/** Quieter when `intro` offers the main way to connect. */
		submitVariant?: 'default' | 'outline';
		/** Content above the fields, such as an alternative way to connect. */
		intro?: Snippet;
		/** Extra footer actions between Cancel and Connect. */
		actions?: Snippet;
		onSubmit: () => void;
		onErrorDismiss: () => void;
	}

	let {
		open = $bindable(false),
		title,
		description,
		descriptionHref,
		fields,
		loading,
		error,
		loadingLabel = m.common_connecting(),
		wide = false,
		keeps = 'key',
		submitVariant = 'default',
		intro,
		actions,
		onSubmit,
		onErrorDismiss
	}: Props = $props();

	let touched = $state(false);
	$effect(() => {
		if (!open) touched = false;
	});

	function missing(field: CredentialField) {
		return field.value.trim() ? '' : m.accounts_field_required();
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Content class={wide ? 'sm:max-w-lg' : 'sm:max-w-md'}>
		<Dialog.Header>
			<Dialog.Title>{title}</Dialog.Title>
			{#if description}
				<Dialog.Description>
					{#if descriptionHref}
						<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- an outside page -->
						<a href={descriptionHref} target="_blank" rel="noreferrer">{description}</a>
					{:else}{description}{/if}
				</Dialog.Description>
			{/if}
		</Dialog.Header>
		<form
			data-feedback-redact
			class="space-y-4"
			novalidate
			onsubmit={(event) => {
				event.preventDefault();
				touched = true;
				if (fields.some((field) => missing(field))) return;
				onSubmit();
			}}
		>
			{@render intro?.()}
			{#each fields as field (field.id)}
				<FormField
					id={field.id}
					label={field.label}
					description={field.help}
					error={missing(field)}
					{touched}
				>
					{#snippet children({ id, describedBy, invalid })}
						{#if field.kind === 'textarea'}
							<Textarea
								{id}
								aria-describedby={describedBy}
								aria-invalid={invalid}
								bind:value={field.value}
								placeholder={field.placeholder}
								rows={6}
								spellcheck={false}
								autocomplete="off"
							/>
						{:else if field.kind === 'password'}
							<PasswordInput
								{id}
								aria-describedby={describedBy}
								aria-invalid={invalid}
								bind:value={field.value}
								placeholder={field.placeholder}
								autocomplete={field.autocomplete ?? 'off'}
								autocapitalize="none"
								spellcheck="false"
							/>
						{:else}
							<Input
								{id}
								type="text"
								aria-describedby={describedBy}
								aria-invalid={invalid}
								bind:value={field.value}
								placeholder={field.placeholder}
								autocomplete={field.autocomplete ?? 'off'}
								autocapitalize="none"
								spellcheck="false"
							/>
						{/if}
					{/snippet}
				</FormField>
			{/each}
			{#if fields.some((field) => field.kind === 'password' || field.kind === 'textarea')}
				<p class="text-sm text-muted-foreground">
					{keeps === 'key' ? m.postmovo_connect_key_kept() : m.postmovo_connect_password_kept()}
				</p>
			{/if}
			{#if error}
				<InlineNotice
					tone="error"
					message={error}
					dismissLabel={m.common_dismiss()}
					onDismiss={() => onErrorDismiss()}
				/>
			{/if}
			<Dialog.Footer>
				<Dialog.Close>
					{#snippet child({ props })}
						<Button {...props} variant="outline" type="button">{m.common_cancel()}</Button>
					{/snippet}
				</Dialog.Close>
				{@render actions?.()}
				<Button type="submit" variant={submitVariant} disabled={loading}>
					{loading ? loadingLabel : m.common_connect()}
				</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
