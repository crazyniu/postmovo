<script lang="ts">
	// PostMovo fork: the composer's Ideas button writes with AI. It shows only
	// where the server can write, so a customer never opens a setup notice.
	import { createQuery } from '@tanstack/svelte-query';
	import { Button } from '@openpost/ui/components/button';
	import { ProtectedIcon, ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import { publicationBuilderConfigQuery } from '#lib/query/publication-builds.ts';

	interface Props {
		building: boolean;
		disabled: boolean;
		onclick: () => void | Promise<void>;
	}

	let { building, disabled, onclick }: Props = $props();

	const config = createQuery(() => publicationBuilderConfigQuery());
	const label = $derived(building ? m.compose_ai_building() : m.common_ideas());
</script>

{#if config.data?.available}
	<Button
		type="button"
		variant="secondary"
		size="sm"
		class="ms-auto min-h-11 md:min-h-8"
		disabled={disabled || building}
		onclick={() => void onclick()}
		aria-label={label}
		aria-busy={building}
	>
		{#if building}<ProtectedIcon
				icon="loading"
				class="size-3.5 animate-spin motion-reduce:animate-none"
			/>{:else}<ThemeIcon role="sparkles" class="size-3.5" />{/if}
		{label}
	</Button>
{/if}
