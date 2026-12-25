<script lang="ts">
	// The post as each chosen account will show it, one account at a time.
	import type { PreviewEditing, PreviewModel } from '@openpost/social-preview';
	import { Button } from '@openpost/ui/components/button';
	import * as Card from '@openpost/ui/components/card';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { SocialAccount } from '#lib/api/client.ts';
	import { destinationAccountLabel } from '#lib/components/account-presentation.ts';
	import ComposerPreview from '#lib/components/composer-preview.svelte';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { socialAccountName } from '#lib/utils.ts';

	interface Props {
		accounts: readonly SocialAccount[];
		shown: SocialAccount | null;
		model?: PreviewModel;
		editor?: PreviewEditing;
		/** When the post goes out, in a few words. */
		status: string;
		usage?: { count: number; limit: number };
		onShow: (account: SocialAccount) => void;
	}

	let { accounts, shown, model, editor, status, usage, onShow }: Props = $props();

	const id = $props.id();
	const number = $derived(new Intl.NumberFormat(getLocaleTag()));
	const tabs = $state<Record<string, HTMLButtonElement | undefined>>({});

	const place = $derived(accounts.findIndex((account) => account.id === shown?.id));

	function move(event: KeyboardEvent, index: number) {
		const step = event.key === 'ArrowRight' ? 1 : event.key === 'ArrowLeft' ? -1 : 0;
		if (!step) return;
		event.preventDefault();
		const forward = getComputedStyle(document.documentElement).direction === 'rtl' ? -step : step;
		const next = accounts[(index + forward + accounts.length) % accounts.length];
		if (!next) return;
		onShow(next);
		tabs[next.id]?.focus();
	}
</script>

{#snippet step(
	label: string,
	icon: 'chevron-left' | 'chevron-right',
	to: SocialAccount | undefined
)}
	<!-- At either end the button keeps the focus, so the keyboard can turn back. -->
	{#if accounts.length > 1}
		<Button
			variant="outline"
			size="icon-sm"
			class={['rounded-full', !to && 'opacity-40']}
			aria-label={label}
			title={label}
			aria-disabled={!to}
			onclick={() => to && onShow(to)}><ThemeIcon role={icon} class="size-4" /></Button
		>
	{/if}
{/snippet}

<aside data-slot="split-preview" aria-label={m.compose_preview()} data-testid="composer-preview">
	{#if shown && model}
		<div data-slot="preview-tabs" role="tablist" aria-label={m.compose_preview()}>
			{#each accounts as account, index (account.id)}
				<button
					bind:this={tabs[account.id]}
					type="button"
					role="tab"
					id="{id}-{account.id}"
					data-slot="preview-tab"
					aria-selected={account.id === shown.id}
					aria-controls="{id}-stage"
					aria-label={destinationAccountLabel(account)}
					title={destinationAccountLabel(account)}
					tabindex={account.id === shown.id ? 0 : -1}
					onclick={() => onShow(account)}
					onkeydown={(event) => move(event, index)}
				>
					<SocialAccountAvatar
						name={socialAccountName(account)}
						platform={account.platform}
						avatarUrl={account.account_avatar_url}
					/>
				</button>
			{/each}
		</div>
		<div data-slot="preview-turn">
			{@render step(m.postmovo_preview_previous(), 'chevron-left', accounts[place - 1])}
			<div
				data-slot="preview-stage"
				role="tabpanel"
				id="{id}-stage"
				aria-labelledby="{id}-{shown.id}"
			>
				<Card.Root data-slot="preview-card">
					{#key shown.id}<ComposerPreview {model} {editor} />{/key}
					<p data-slot="preview-status">
						<span class="min-w-0 truncate">{status}</span>
						{#if usage}
							<span
								class={[
									'tabular-nums',
									usage.count > usage.limit ? 'text-destructive' : 'text-muted-foreground'
								]}>{number.format(usage.count)}/{number.format(usage.limit)}</span
							>
						{/if}
					</p>
				</Card.Root>
			</div>
			{@render step(m.postmovo_preview_next(), 'chevron-right', accounts[place + 1])}
		</div>
	{:else}
		<div data-slot="preview-stage">
			<div class="grid justify-items-center gap-1.5 text-center">
				<ThemeIcon role="eye" class="size-5" />
				<p class="font-medium">{m.postmovo_preview_empty_title()}</p>
				<p class="text-muted-foreground">{m.postmovo_preview_empty_body()}</p>
			</div>
		</div>
	{/if}
</aside>
