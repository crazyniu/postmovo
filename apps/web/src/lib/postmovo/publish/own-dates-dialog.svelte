<script lang="ts">
	// The Posts page's range with days of its own. Either end can stay open.
	// Mounted while open, so it starts from what is set now.
	import { untrack } from 'svelte';
	import { Button } from '@openpost/ui/components/button';
	import * as Dialog from '@openpost/ui/components/dialog';
	import FormField from '#lib/components/form-field.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import DateField from '../kit/date-field.svelte';
	import { ownDates } from './post-views.ts';

	let {
		open = $bindable(false),
		range,
		timeZone,
		onapply
	}: {
		open?: boolean;
		range: string;
		timeZone: string;
		onapply: (range: string) => void;
	} = $props();

	const uid = $props.id();
	const days = $state(untrack(() => ownDates(range)));
	function apply(event: SubmitEvent) {
		event.preventDefault();
		onapply(days.from || days.to ? `${days.from}..${days.to}` : '');
		open = false;
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="sm:max-w-md" data-testid="own-dates">
		<Dialog.Header><Dialog.Title>{m.postmovo_posts_own_dates()}</Dialog.Title></Dialog.Header>
		<form class="grid gap-4" onsubmit={apply}>
			<div class="grid grid-cols-2 gap-3">
				<FormField id="{uid}-from" label={m.common_from()}>
					{#snippet children({ id })}
						<DateField {id} clearable {timeZone} bind:value={days.from} max={days.to} />
					{/snippet}
				</FormField>
				<FormField id="{uid}-to" label={m.media_to()}>
					{#snippet children({ id })}
						<DateField {id} clearable {timeZone} bind:value={days.to} min={days.from} />
					{/snippet}
				</FormField>
			</div>
			<Dialog.Footer>
				<Button variant="outline" onclick={() => (open = false)}>{m.common_cancel()}</Button>
				<Button type="submit">{m.media_apply()}</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
