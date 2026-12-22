<script lang="ts">
	import PageTabs from '#lib/components/page-tabs.svelte';
	import { m } from '#lib/paraglide/messages.js';

	let { active }: { active: 'links' | 'clicks' } = $props();
</script>

<PageTabs
	{active}
	label={m.compose_ai_context_links()}
	testId="links-navigation"
	tabs={[
		{ id: 'links', href: '/analytics/links', label: m.compose_ai_context_links() },
		{ id: 'clicks', href: '/analytics/links/clicks', label: m.common_clicks() }
	]}
/>
