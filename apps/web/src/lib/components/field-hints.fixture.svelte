<script lang="ts">
	import { Input } from '@openpost/ui/components/input';
	import * as Tooltip from '@openpost/ui/components/tooltip';
	import FieldHints from './field-hints.svelte';

	let { onsend }: { onsend: () => void } = $props();
</script>

<Tooltip.Provider>
	<FieldHints />
	<form
		class="grid gap-4 p-10"
		onsubmit={(event) => {
			event.preventDefault();
			onsend();
		}}
	>
		<Input aria-label="Email" type="email" required />
		<Input aria-label="Name" required />
		<button type="submit">Send</button>
	</form>
</Tooltip.Provider>
