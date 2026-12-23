<script lang="ts">
	// PostMovo fork: the sign-in and sign-up frame, drawn to Postiz's sign-in page:
	// always dark, the form in a panel at the start, and on wide screens what
	// PostMovo does beside it. The `dark` class gives this subtree the dark tokens
	// whatever scheme the visitor uses; the style block then sets Postiz's own
	// neutrals, purple action, field and typeface for these pages only.
	// Props match StandaloneShell.
	import '@fontsource-variable/plus-jakarta-sans/wght.css';
	import type { Snippet } from 'svelte';
	import { resolve } from '$app/paths';
	import Logo from '#lib/components/Logo.svelte';
	import PostmovoWordmark from '@openpost/ui/components/postmovo-wordmark.svelte';
	import { Skeleton } from '@openpost/ui/components/skeleton';
	import AuthShowcase from './auth-showcase.svelte';

	interface Props {
		title: string;
		description?: string;
		icon?: Snippet;
		/** Shown above the heading, such as the app a sign-in was started from. */
		lead?: Snippet;
		children?: Snippet;
		logoHref?: string | null;
		loading?: boolean;
		loadingLabel?: string;
	}

	let {
		title,
		description,
		icon,
		lead,
		children,
		logoHref = null,
		loading = false,
		loadingLabel = 'Loading'
	}: Props = $props();
</script>

<main
	data-slot="auth-shell"
	class="auth-shell dark flex min-h-dvh w-full gap-3 bg-background p-3 text-foreground"
	style="padding-top: max(0.75rem, env(safe-area-inset-top)); padding-bottom: max(0.75rem, env(safe-area-inset-bottom));"
>
	<section
		class="flex min-w-0 flex-1 flex-col rounded-xl bg-card px-5 py-10 text-card-foreground lg:w-[37.5rem] lg:flex-none"
	>
		<div class="mx-auto flex w-full max-w-[27.5rem] flex-1 flex-col justify-center gap-5">
			{#if logoHref}
				<a
					href={resolve(logoHref as '/')}
					class="inline-flex min-h-11 items-center gap-2 self-start rounded-md focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:outline-none"
				>
					<Logo width={28} height={28} decorative />
					<PostmovoWordmark class="text-[1.0625rem] font-bold tracking-tight" />
				</a>
			{:else}
				<div class="inline-flex min-h-11 items-center gap-2">
					<Logo width={28} height={28} decorative />
					<PostmovoWordmark class="text-[1.0625rem] font-bold tracking-tight" />
				</div>
			{/if}

			<div class="flex flex-col">
				{@render lead?.()}
				{#if icon}
					<div
						class="mb-5 flex size-14 items-center justify-center rounded-full bg-foreground/10 text-foreground"
						aria-hidden="true"
					>
						{@render icon()}
					</div>
				{/if}
				<!-- Error pages focus the heading programmatically; it is not a control. -->
				<h1
					class="text-start text-[40px]/[60px] font-medium tracking-[-0.8px] [overflow-wrap:anywhere] focus:outline-none"
				>
					{title}
				</h1>
				{#if description}
					<p class="mt-3 max-w-[52ch] text-sm/relaxed text-muted-foreground">{description}</p>
				{/if}

				{#if loading || children}
					<div class="mt-8">
						{#if loading}
							<div class="space-y-3" role="status" aria-live="polite" aria-busy="true">
								<Skeleton class="h-13 w-full rounded-lg" />
								<Skeleton class="h-4 w-4/5" />
								<Skeleton class="h-11 w-full rounded-lg" />
								<span class="sr-only">{loadingLabel}</span>
							</div>
						{:else}
							{@render children?.()}
						{/if}
					</div>
				{/if}
			</div>
		</div>
	</section>

	<AuthShowcase />
</main>

<style>
	/* The strip kept for the scrollbar belongs to the page, not to this frame. */
	:global(html:has(.auth-shell)) {
		background: #0e0e0e;
		scrollbar-color: #2b2a2a #0e0e0e;
	}

	.auth-shell {
		--background: #0e0e0e;
		--foreground: #ffffff;
		--card: #1a1919;
		--card-foreground: #ffffff;
		--border: #2b2a2a;
		--muted-foreground: #9c9c9c;
		--primary: #612bd3;
		--primary-foreground: #ffffff;
		--action-primary: #612bd3;
		--action-primary-foreground: #ffffff;
		--action-primary-hover: #7236f1;
		--action-primary-active: #5423ba;
		--action-focal: #612bd3;
		--action-focal-foreground: #ffffff;
		--action-focal-hover: #7236f1;
		--action-focal-active: #5423ba;
		--field: #1a1919;
		--field-foreground: #ffffff;
		--field-border: #2b2b2b;
		--field-hover: #201f1f;
		--field-focus: #1a1919;
		--theme-control-height: 42px;
		--theme-font-sans: 'Plus Jakarta Sans Variable', 'Inter Variable', system-ui, sans-serif;
		--theme-font-display: var(--theme-font-sans);
		font-family: var(--theme-font-sans);
		font-weight: 500;
	}

	.auth-shell :global([data-slot='input']) {
		border-radius: 8px;
		padding-inline-start: 16px;
	}

	/* Each form has one submit button, and it is Postiz's 52px bar at every width. */
	.auth-shell :global(button[type='submit']) {
		height: 52px;
		border-radius: 10px;
		font-size: 16px;
		font-weight: 500;
	}
</style>
