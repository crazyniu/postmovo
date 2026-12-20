<script lang="ts">
	// PostMovo fork: the product name next to the logo. The default identity writes
	// "Post" in the text colour and "Movo" in the logo's coral; organization branding
	// keeps its own name as plain text.
	import { defaultAppBranding, type AppBrandingProfile } from '@openpost/query-catalog';
	import { appBranding } from '#lib/app-branding.svelte.ts';

	interface Props {
		class?: string;
		branding?: AppBrandingProfile;
	}

	let { class: className = '', branding }: Props = $props();
	const profile = $derived(branding ?? appBranding.profile);
	const isDefault = $derived(
		!profile.logo?.url && profile.display_name === defaultAppBranding.display_name
	);
</script>

<span class="truncate {className}">
	{#if isDefault}Post<span class="brand-accent">Movo</span>{:else}{profile.display_name}{/if}
</span>

<style>
	/* The coral of the PostMovo paper-plane tile (assets/brand/postmovo-mark.png). */
	.brand-accent {
		color: #f74f30;
	}
</style>
