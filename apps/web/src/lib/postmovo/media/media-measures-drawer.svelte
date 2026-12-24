<script lang="ts">
	// Leaves only files between two sizes or two days. Nothing changes before
	// Apply. Mounted while open, so it starts from what is set now.
	import { untrack } from 'svelte';
	import { Button } from '@openpost/ui/components/button';
	import * as Drawer from '@openpost/ui/components/drawer';
	import { Input } from '@openpost/ui/components/input';
	import FormField from '#lib/components/form-field.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import FormSection from '../kit/form-section.svelte';
	import {
		defaultAdvancedFilters,
		measuresOf,
		type MediaMeasures
	} from './media-library.svelte.ts';

	let {
		open = $bindable(false),
		value,
		onapply
	}: {
		open?: boolean;
		value: MediaMeasures;
		onapply: (measures: MediaMeasures) => void;
	} = $props();

	const uid = $props.id();
	const draft = $state(untrack(() => measuresOf(value)));
	const sizeWrong = $derived(
		(draft.maxWidth > 0 && draft.minWidth > draft.maxWidth) ||
			(draft.maxHeight > 0 && draft.minHeight > draft.maxHeight)
	);
	const dateWrong = $derived(
		Boolean(draft.dateFrom && draft.dateTo && draft.dateFrom > draft.dateTo)
	);
	const sizes = [
		{ key: 'minWidth', label: m.media_min_width() },
		{ key: 'maxWidth', label: m.media_max_width() },
		{ key: 'minHeight', label: m.media_min_height() },
		{ key: 'maxHeight', label: m.media_max_height() }
	] as const;
	const days = [
		{ key: 'dateFrom', label: m.common_from() },
		{ key: 'dateTo', label: m.media_to() }
	] as const;

	function apply(event: SubmitEvent) {
		event.preventDefault();
		if (sizeWrong || dateWrong) return;
		// An emptied number field means no limit.
		onapply({
			...draft,
			minWidth: draft.minWidth || 0,
			minHeight: draft.minHeight || 0,
			maxWidth: draft.maxWidth || 0,
			maxHeight: draft.maxHeight || 0
		});
		open = false;
	}
</script>

<Drawer.Root bind:open>
	<Drawer.Content data-testid="media-measures">
		<Drawer.Header title={m.media_dimensions_date()} />
		<form class="contents" novalidate onsubmit={apply}>
			<Drawer.Body>
				<FormSection label={m.common_dimensions()}>
					<div class="grid grid-cols-2 gap-3">
						{#each sizes as { key, label } (key)}
							<FormField id="{uid}-{key}" {label}>
								{#snippet children({ id })}
									<Input
										{id}
										type="number"
										min="0"
										bind:value={draft[key]}
										aria-invalid={sizeWrong || undefined}
									/>
								{/snippet}
							</FormField>
						{/each}
					</div>
					{#if sizeWrong}
						<InlineNotice tone="error" message={m.media_dimensions_range_invalid()} />
					{/if}
				</FormSection>
				<FormSection label={m.media_created()}>
					<div class="grid grid-cols-2 gap-3">
						{#each days as { key, label } (key)}
							<FormField id="{uid}-{key}" {label}>
								{#snippet children({ id })}
									<Input
										{id}
										type="date"
										bind:value={draft[key]}
										aria-invalid={dateWrong || undefined}
									/>
								{/snippet}
							</FormField>
						{/each}
					</div>
					{#if dateWrong}
						<InlineNotice tone="error" message={m.media_date_range_invalid()} />
					{/if}
				</FormSection>
			</Drawer.Body>
			<Drawer.Footer>
				<Button
					type="button"
					variant="outline"
					onclick={() => Object.assign(draft, measuresOf(defaultAdvancedFilters()))}
					>{m.common_reset()}</Button
				>
				<Button type="submit" variant="focal" disabled={sizeWrong || dateWrong}
					>{m.common_apply_filters()}</Button
				>
			</Drawer.Footer>
		</form>
	</Drawer.Content>
</Drawer.Root>
