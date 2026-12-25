<script lang="ts">
	import { Label } from '@openpost/ui/components/label';
	import PasswordInput from './password-input.svelte';

	type Props = {
		id: string;
		label: string;
		value?: string;
		autocomplete: 'current-password' | 'new-password';
		describedby?: string;
		required?: boolean;
	};

	let {
		id,
		label,
		value = $bindable(''),
		autocomplete,
		describedby,
		required = false
	}: Props = $props();
</script>

<div class="space-y-2">
	<Label for={id}>{label}</Label>
	<PasswordInput {id} bind:value {required} {autocomplete} aria-describedby={describedby} />
</div>
