<script lang="ts">
	import * as Field from '@openpost/ui/components/field';

	interface Props {
		id: string;
		error?: string;
		touched?: boolean;
		class?: string;
	}

	let { id, error = '', touched = false, class: className }: Props = $props();
</script>

{#if touched && error}<Field.Error {id} class={className}>{error}</Field.Error>{/if}
