<script lang="ts">
	// PostMovo fork: Buffer's Home.
	import HomePage from '#lib/postmovo/home/home-page.svelte';
	import { appBranding } from '#lib/app-branding.svelte.ts';
	import { m } from '#lib/paraglide/messages.js';
</script>

<svelte:head>
	<title>{m.preview_home()} - {appBranding.profile.display_name}</title>
</svelte:head>

<HomePage />
