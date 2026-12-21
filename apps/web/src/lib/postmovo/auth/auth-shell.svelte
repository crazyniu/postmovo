<script lang="ts">
	// PostMovo fork: the sign-in and sign-up frame, laid out like Postiz's: always
	// dark, the form in a panel at the start, and on wide screens what PostMovo
	// does beside it. The `dark` class gives this subtree the default theme's dark
	// tokens whatever scheme the visitor uses. Props match StandaloneShell.
	import type { Snippet } from 'svelte';
	import { resolve } from '$app/paths';
	import Logo from '#lib/components/Logo.svelte';
	import BrandName from '#lib/postmovo/brand-name.svelte';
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
	class="dark flex min-h-dvh w-full gap-3 bg-muted p-3 text-foreground"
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
					<BrandName class="text-[1.0625rem] font-bold tracking-tight" />
				</a>
			{:else}
				<div class="inline-flex min-h-11 items-center gap-2">
					<Logo width={28} height={28} decorative />
					<BrandName class="text-[1.0625rem] font-bold tracking-tight" />
				</div>
			{/if}

			<div class="flex flex-col">
				{@render lead?.()}
				{#if icon}
					<div
						class="mb-5 flex size-14 items-center justify-center rounded-full bg-primary/10 text-primary"
						aria-hidden="true"
					>
						{@render icon()}
					</div>
				{/if}
				<!-- Error pages focus the heading programmatically; it is not a control. -->
				<h1
					class="text-start text-[2.5rem]/[1.15] font-medium tracking-[-0.02em] [overflow-wrap:anywhere] focus:outline-none"
				>
					{title}
				</h1>
				{#if description}
					<p class="mt-3 max-w-[52ch] text-sm/relaxed text-muted-foreground">{description}</p>
				{/if}

				{#if loading || children}
					<!-- Postiz's taller fields: entry forms set the control height for their own fields. -->
					<div class="mt-8" style="--theme-control-height: 2.75rem;">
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
