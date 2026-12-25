<script lang="ts">
	import { Button } from '@openpost/ui/components/button';
	import * as Drawer from '@openpost/ui/components/drawer';
	import { Input } from '@openpost/ui/components/input';
	import * as Tooltip from '@openpost/ui/components/tooltip';
	import '../../routes/layout.css';
	import FieldHints from './field-hints.svelte';

	let open = $state(false);
</script>

<Tooltip.Provider>
	<FieldHints />
	<Button onclick={() => (open = true)}>Open</Button>
	<Drawer.Root bind:open>
		<Drawer.Content>
			<Drawer.Header title="Form" />
			<form class="contents" onsubmit={(event) => event.preventDefault()}>
				<Drawer.Body><Input aria-label="Name" required /></Drawer.Body>
				<Drawer.Footer><Button type="submit">Send</Button></Drawer.Footer>
			</form>
		</Drawer.Content>
	</Drawer.Root>
</Tooltip.Provider>
