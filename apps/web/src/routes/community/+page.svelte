<script lang="ts">
	import { appBranding } from '#lib/app-branding.svelte.ts';
	import { m } from '#lib/paraglide/messages.js';
	import CommunityPage from '#lib/postmovo/community/community-page.svelte';
</script>

<svelte:head>
	<title>{m.postmovo_nav_community()} — {appBranding.profile.display_name}</title>
</svelte:head>

<CommunityPage />
