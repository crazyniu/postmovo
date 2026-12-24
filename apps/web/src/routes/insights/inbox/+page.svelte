<script lang="ts">
	import { m } from '#lib/paraglide/messages.js';
	import InboxAnalyticsPage from '#lib/postmovo/insights/inbox-analytics-page.svelte';
</script>

<svelte:head>
	<title>{m.common_analytics()} - {m.common_inbox()} - PostMovo</title>
</svelte:head>

<InboxAnalyticsPage />
