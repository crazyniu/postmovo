<script lang="ts">
	import { m } from '#lib/paraglide/messages.js';
	import CreateRoute from '#lib/postmovo/create/create-route.svelte';
	import TemplatesPage from '#lib/postmovo/templates/templates-page.svelte';
</script>

<CreateRoute title={m.common_templates()}>
	{#snippet children(workspaceId)}
		<TemplatesPage {workspaceId} />
	{/snippet}
</CreateRoute>
