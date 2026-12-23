<script lang="ts">
	import type { Snippet } from 'svelte';
	import { resolve } from '$app/paths';
	import Logo from '#lib/components/Logo.svelte';
	import PostmovoWordmark from '@openpost/ui/components/postmovo-wordmark.svelte';
	import { Skeleton } from '@openpost/ui/components/skeleton';
	import { cn } from '#lib/utils.ts';

	interface Props {
		title: string;
		description?: string;
		icon?: Snippet;
		/** Shown above the heading, such as the app a sign-in was started from. */
		lead?: Snippet;
		children?: Snippet;
		maxWidth?: 'md' | 'lg';
		/** Where the column stands in the height left under the brand. */
		align?: 'start' | 'center';
		logoHref?: string | null;
		loading?: boolean;
		loadingLabel?: string;
		class?: string;
	}

	let {
		title,
		description,
		icon,
		lead,
		children,
		maxWidth = 'md',
		align = 'start',
		logoHref = null,
		loading = false,
		loadingLabel = 'Loading',
		class: className
	}: Props = $props();

	const widthClass = $derived(maxWidth === 'lg' ? 'max-w-lg' : 'max-w-[25rem]');
</script>

<!-- PostMovo fork: Buffer-style entry pages. The brand sits at the top start,
and the page is one centred column without a card. Grid tracks size to their
content, so keep the single track shrinkable for long localized strings. -->
<main
	data-slot="standalone-shell"
	class="flex w-full flex-col"
	style="min-height: 100dvh; padding-top: env(safe-area-inset-top); padding-bottom: max(2.5rem, calc(env(safe-area-inset-bottom) + 1.5rem));"
>
	<header class="flex items-center px-5 py-4 sm:px-7 sm:py-5">
		{#if logoHref}
			<a
				href={resolve(logoHref as '/')}
				class="inline-flex min-h-11 items-center gap-2 rounded-md focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:outline-none"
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
	</header>

	<div
		class={cn(
			'grid grid-cols-[minmax(0,1fr)] justify-items-center px-5 pt-6 sm:pt-10',
			align === 'center' && 'flex-1 content-center pb-[8vh]'
		)}
	>
		<div class={cn('flex w-full flex-col', widthClass, className)}>
			{@render lead?.()}
			{#if icon}
				<div
					class="mx-auto mb-5 flex size-14 items-center justify-center rounded-full bg-primary/10 text-primary"
					aria-hidden="true"
				>
					{@render icon()}
				</div>
			{/if}
			<!-- Error pages focus the heading programmatically; it is not a control. -->
			<h1 class="text-center text-2xl/tight font-bold tracking-tight focus:outline-none">
				{title}
			</h1>
			{#if description}
				<p class="mx-auto mt-2 max-w-[48ch] text-center text-sm/relaxed text-muted-foreground">
					{description}
				</p>
			{/if}

			{#if loading || children}
				<div class="mt-6">
					{#if loading}
						<div
							data-slot="standalone-loading"
							class="space-y-3"
							role="status"
							aria-live="polite"
							aria-busy="true"
						>
							<Skeleton class="h-14 w-full rounded-md" />
							<Skeleton class="h-4 w-4/5" />
							<Skeleton class="h-10 w-full rounded-md" />
							<span class="sr-only">{loadingLabel}</span>
						</div>
					{:else}
						{@render children?.()}
					{/if}
				</div>
			{/if}
		</div>
	</div>
</main>
