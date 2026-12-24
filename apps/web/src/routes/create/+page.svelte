<script lang="ts">
	import { m } from '#lib/paraglide/messages.js';
	import CreateRoute from '#lib/postmovo/create/create-route.svelte';
	import CreatePage from '#lib/postmovo/create/create-page.svelte';
</script>

<CreateRoute title={m.common_ideas()}>
	{#snippet children(workspaceId)}
		<CreatePage {workspaceId} />
	{/snippet}
</CreateRoute>
