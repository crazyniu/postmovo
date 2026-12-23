<script lang="ts">
	import { appBranding } from '#lib/app-branding.svelte.ts';
	import { m } from '#lib/paraglide/messages.js';
	import InsightsPage from '#lib/postmovo/insights/insights-page.svelte';
</script>

<svelte:head>
	<title>{m.postmovo_nav_insights()} - {appBranding.profile.display_name}</title>
</svelte:head>

<InsightsPage />
