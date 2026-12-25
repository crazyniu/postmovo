<script lang="ts">
	// PostMovo fork: the composer's Ideas button writes with AI. It shows only
	// where the server can write, so a customer never opens a setup notice.
	import { createQuery } from '@tanstack/svelte-query';
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import { publicationBuilderConfigQuery } from '#lib/query/publication-builds.ts';

	let { disabled, onclick }: { disabled: boolean; onclick: () => void } = $props();

	const config = createQuery(() => publicationBuilderConfigQuery());
</script>

{#if config.data?.available}
	<Button type="button" variant="outline" size="sm" {disabled} {onclick}>
		<ThemeIcon role="sparkles" class="size-3.5" />
		{m.common_ideas()}
	</Button>
{/if}
