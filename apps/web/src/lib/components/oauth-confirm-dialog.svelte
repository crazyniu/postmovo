<script lang="ts">
	import * as Dialog from '@openpost/ui/components/dialog';
	import { Button } from '@openpost/ui/components/button';
	import type { ProviderInfo } from '#lib/api/client.ts';
	import { m } from '#lib/paraglide/messages.js';
	import PlatformIcon from './platform-icon.svelte';

	// Instagram is the one network with two sign-ins to choose from.
	interface Props {
		open?: boolean;
		provider: ProviderInfo | null;
		title: string;
		onConfirm: (connectionMode?: 'oauth' | 'instagram_login') => void;
	}

	let { open = $bindable(false), provider, title, onConfirm }: Props = $props();
	// Only the ways this server can use: a method that cannot work is no choice.
	const instagramModes = $derived(
		(['instagram_login', 'oauth'] as const).filter((mode) =>
			(provider?.configured_connection_modes ?? ['oauth']).includes(mode)
		)
	);
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="sm:max-w-md">
		<Dialog.Header>
			<Dialog.Title>
				{m.accounts_oauth_confirm_title({
					platform: provider ? title : m.accounts_callback_social_account()
				})}
			</Dialog.Title>
			<Dialog.Description>
				{m.accounts_instagram_professional_required()}
			</Dialog.Description>
		</Dialog.Header>
		<div class="grid min-w-0 gap-2">
			{#each instagramModes as mode, index (mode)}
				{@const direct = mode === 'instagram_login'}
				<Button
					multiline
					variant={index === 0 ? 'default' : 'outline'}
					class="min-h-11 w-full items-start gap-3 px-3 py-2.5 text-start"
					onclick={() => onConfirm(mode)}
				>
					<PlatformIcon platform={direct ? 'instagram' : 'facebook'} class="mt-0.5 size-4" />
					<span class="min-w-0 flex-1 space-y-0.5">
						<span class="block font-medium">
							{direct ? m.accounts_instagram_direct() : m.accounts_instagram_facebook()}
						</span>
						<span class="block text-xs font-normal">
							{direct
								? m.accounts_instagram_direct_description()
								: m.accounts_instagram_facebook_description()}
						</span>
					</span>
				</Button>
			{/each}
		</div>
		<Dialog.Footer>
			<Dialog.Close>
				{#snippet child({ props })}
					<Button {...props} variant="outline">{m.common_cancel()}</Button>
				{/snippet}
			</Dialog.Close>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
