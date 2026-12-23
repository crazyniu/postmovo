<script lang="ts">
	// PostMovo fork: the product name next to the logo. The default identity shows the
	// drawn wordmark; organization branding keeps its own name as plain text.
	import PostmovoWordmark from '@openpost/ui/components/postmovo-wordmark.svelte';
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

{#if isDefault}
	<PostmovoWordmark class={className} />
{:else}
	<span class="truncate {className}">{profile.display_name}</span>
{/if}
