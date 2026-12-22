<script lang="ts">
	// PostMovo fork: a panel's introduction and main action, shown in the Settings
	// title bar. A panel used on its own shows them above its content instead.
	import { useSettingsHeading, type SettingsHeadingParts } from './heading-slot.svelte.ts';

	let { intro, meta, actions }: SettingsHeadingParts = $props();

	const slot = useSettingsHeading();
	$effect.pre(() => slot?.fill({ intro, meta, actions }));
</script>

{#if !slot}
	<div class="mb-6 flex flex-wrap items-center gap-3">
		<div class="min-w-0 flex-1 text-sm text-muted-foreground">
			{#if meta}{@render meta()}{:else}{intro}{/if}
		</div>
		{@render actions?.()}
	</div>
{/if}
