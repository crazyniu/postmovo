<script lang="ts">
	import type { AppBrandingProfile } from '@openpost/query-catalog';
	import { appBranding } from '#lib/app-branding.svelte.ts';
	interface Props {
		class?: string;
		width?: number;
		height?: number;
		showText?: boolean;
		decorative?: boolean;
		branding?: AppBrandingProfile;
	}

	let {
		class: className = '',
		width = 100,
		height = 28,
		showText = false,
		decorative = false,
		branding
	}: Props = $props();
	const size = $derived(Math.min(width, height));
	const profile = $derived(branding ?? appBranding.profile);
	let failed = $state<string[]>([]);
	const imageURL = $derived(
		profile.logo?.url && !failed.includes(profile.logo.url) ? profile.logo.url : undefined
	);
</script>

<div class="flex max-w-full min-w-0 items-center gap-2 {className}">
	{#if imageURL}
		<img
			src={imageURL}
			alt={decorative || showText ? '' : profile.display_name}
			aria-hidden={decorative ? 'true' : undefined}
			width={size}
			height={size}
			style:height={`${size}px`}
			style:max-width={`${size}px`}
			class="min-w-0 shrink-0 object-contain"
			onerror={() => {
				if (imageURL) failed = [...failed, imageURL];
			}}
		/>
	{:else}
		<!-- PostMovo fork: the PostMovo tile replaces the OpenPost Converge mark. -->
		<img
			src="/assets/brand/postmovo-mark.png"
			alt={decorative || showText ? '' : profile.display_name}
			aria-hidden={decorative || showText ? 'true' : undefined}
			width={size}
			height={size}
			style:height={`${size}px`}
			style:max-width={`${size}px`}
			class="min-w-0 shrink-0 object-contain"
		/>
	{/if}
	{#if showText}
		<span
			class="truncate font-brand leading-none font-semibold tracking-[-0.02em] text-sidebar-foreground"
			>{profile.display_name}</span
		>
	{/if}
</div>
