<script lang="ts">
	import { m } from '#lib/paraglide/messages.js';
	import CreateRoute from '#lib/postmovo/create/create-route.svelte';
	import FeedsPage from '#lib/postmovo/feeds/feeds-page.svelte';
</script>

<CreateRoute title={m.postmovo_nav_feeds()}>
	{#snippet children(workspaceId)}
		<FeedsPage {workspaceId} />
	{/snippet}
</CreateRoute>
