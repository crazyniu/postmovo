<script lang="ts">
	import { m } from '#lib/paraglide/messages.js';
	import InsightsPage from '#lib/postmovo/insights/insights-page.svelte';
</script>

<svelte:head>
	<title>{m.postmovo_nav_insights()} - PostMovo</title>
</svelte:head>

<InsightsPage />
