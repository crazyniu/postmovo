<!--
	Says what is wrong with a field when its form is sent, in the shared tooltip
	instead of the browser's own bubble. Mount it once, inside the tooltip provider;
	forms keep writing `required`, `type="email"` and the like.
-->
<script lang="ts">
	import * as Tooltip from '@openpost/ui/components/tooltip';
	import { on } from 'svelte/events';
	import { m } from '#lib/paraglide/messages.js';

	type Field = HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement;

	let place = $state.raw<Field | null>(null);
	let text = $state('');
	let open = $state(false);
	/** One send reports all its wrong fields at once; only the first is shown. */
	let reported = false;
	const marked = new Set<Field>();

	const isField = (target: EventTarget | null): target is Field =>
		target instanceof HTMLInputElement ||
		target instanceof HTMLTextAreaElement ||
		target instanceof HTMLSelectElement;

	function wording(field: Field): string {
		if (field.validity.valueMissing) return m.common_this_field_is_required();
		if (field.validity.typeMismatch && field.type === 'email')
			return m.settings_invite_email_invalid();
		if (field.validity.typeMismatch && field.type === 'url') return m.postmovo_field_url();
		return field.validationMessage;
	}

	function report(event: Event) {
		const field = event.target;
		if (!isField(field)) return;
		event.preventDefault();
		if (!field.hasAttribute('aria-invalid')) {
			field.setAttribute('aria-invalid', 'true');
			marked.add(field);
		}
		if (reported) return;
		reported = true;
		setTimeout(() => (reported = false));
		field.focus();
		text = wording(field);
		place = field;
		open = true;
	}

	function settle(event: Event) {
		const field = event.target;
		if (!isField(field)) return;
		if (field === place) open = false;
		if (!marked.has(field) || !field.validity.valid) return;
		field.removeAttribute('aria-invalid');
		marked.delete(field);
	}

	const hide = () => (open = false);

	$effect(() => {
		const stop = [
			on(document, 'invalid', report, { capture: true }),
			on(document, 'input', settle, { capture: true }),
			on(document, 'change', settle, { capture: true }),
			on(document, 'focusout', hide),
			on(document, 'pointerdown', hide, { capture: true }),
			on(document, 'scroll', hide, { capture: true, passive: true })
		];
		return () => {
			for (const off of stop) off();
		};
	});
</script>

<!-- It waits in the page before any drawer opens, so it has to stand above them. -->
<Tooltip.Root bind:open={() => open, (next) => !next && hide()}>
	<Tooltip.Content
		customAnchor={place}
		side="bottom"
		align="start"
		role="alert"
		class="pointer-events-none z-60"
	>
		{text}
	</Tooltip.Content>
</Tooltip.Root>
