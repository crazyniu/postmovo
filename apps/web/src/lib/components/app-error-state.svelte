<script lang="ts">
	import { tick } from 'svelte';
	import StandaloneShell from '#lib/components/standalone-shell.svelte';
	import { Button } from '@openpost/ui/components/button';
	import { m } from '#lib/paraglide/messages.js';
	import { resolveAppErrorProjection } from '#lib/app-error-presentation.ts';
	import { SUPPORT_URL } from '#lib/postmovo/support.ts';
	import { ProtectedIcon, ThemeIcon } from '@openpost/ui/themes/icons/index';

	interface Props {
		status: number;
		online: boolean;
		onBack: () => void | Promise<void>;
		onRetry: () => void | Promise<void>;
		supportURL?: string;
		homeURL?: string;
	}

	let {
		status,
		online,
		onBack,
		onRetry,
		supportURL = SUPPORT_URL,
		homeURL = '/'
	}: Props = $props();

	let root: HTMLDivElement;
	let retrying = $state(false);
	const error = $derived(resolveAppErrorProjection(status, online));
	const recovery = $derived(error.recovery);
	const presentation = $derived(error.presentation);
	const title = $derived(presentation.title);
	const description = $derived(presentation.description);
	$effect(() => {
		if (!title) return;
		void focusHeading();
	});

	async function focusHeading() {
		await tick();
		const heading = root?.querySelector<HTMLHeadingElement>('h1');
		if (!heading) return;
		heading.tabIndex = -1;
		heading.focus();
	}

	async function retry() {
		if (retrying || !online) return;
		retrying = true;
		try {
			await onRetry();
		} finally {
			retrying = false;
		}
	}
</script>

{#snippet notFoundArt()}
	<img
		src="/assets/brand/not-found.svg"
		alt="404"
		width="672"
		height="352"
		class="mx-auto mb-8 h-auto w-full max-w-[24rem] sm:mb-10"
	/>
{/snippet}

{#snippet errorIcon()}
	{#if presentation.icon === 'offline'}
		<ThemeIcon role="communications" class="size-6" />
	{:else if presentation.icon === 'forbidden'}
		<ThemeIcon role="security" class="size-6" />
	{:else}
		<ProtectedIcon icon="error" class="size-6" />
	{/if}
{/snippet}

<div bind:this={root} data-testid="app-error-page">
	<StandaloneShell
		{title}
		{description}
		lead={presentation.icon === 'not-found' ? notFoundArt : undefined}
		icon={presentation.icon === 'not-found' ? undefined : errorIcon}
		maxWidth="lg"
		align="center"
		logoHref="/"
	>
		<div class="flex flex-wrap justify-center gap-2">
			{#if recovery.canRetry}
				<Button class="min-h-11 px-5" disabled={!online || retrying} onclick={retry}>
					<ThemeIcon
						role="refresh"
						data-icon="inline-start"
						class={retrying ? 'animate-spin motion-reduce:animate-none' : ''}
					/>
					{retrying ? m.app_error_retrying() : m.common_retry()}
				</Button>
				<Button href={homeURL} variant="outline" class="min-h-11 px-5">{m.app_error_home()}</Button>
			{:else}
				<Button href={homeURL} class="min-h-11 px-5">{m.app_error_home()}</Button>
				<Button variant="outline" class="min-h-11 px-5" onclick={onBack}>{m.common_back()}</Button>
			{/if}
		</div>
		{#if recovery.showSupport}
			<div class="mt-3 flex justify-center">
				<Button href={supportURL} variant="link" class="min-h-11">{m.app_error_support()}</Button>
			</div>
		{/if}
	</StandaloneShell>
</div>
