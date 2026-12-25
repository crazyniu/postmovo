<script lang="ts">
	// What to ask an assistant once it is connected.
	import { m } from '#lib/paraglide/messages.js';
	import CopyLine from '../kit/copy-line.svelte';
	import HomeCard from './home-card.svelte';

	let { canEdit }: { canEdit: boolean } = $props();

	const wishes = $derived([
		m.postmovo_integrations_prompt_week(),
		...(canEdit ? [m.postmovo_integrations_prompt_write()] : []),
		m.postmovo_integrations_prompt_failed()
	]);
</script>

<HomeCard icon="sparkles" name={m.postmovo_home_try_title()} testId="home-try">
	<div class="grid gap-2">
		{#each wishes as wish (wish)}
			<CopyLine value={wish} label={m.postmovo_home_try_title()} />
		{/each}
	</div>
</HomeCard>
