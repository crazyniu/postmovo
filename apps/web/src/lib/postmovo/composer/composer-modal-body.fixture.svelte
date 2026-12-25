<script lang="ts">
	// Stands in for the composer, which loads the whole app.
	import { Textarea } from '@openpost/ui/components/textarea';
	import { composerModal } from './composer-modal.ts';

	const stored = 'Winter blend is back.';
	let text = $state(stored);
	composerModal()?.guardBack(() => text !== stored);
</script>

<Textarea aria-label="Text" bind:value={text} />
