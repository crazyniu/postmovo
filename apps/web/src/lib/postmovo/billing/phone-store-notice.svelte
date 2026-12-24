<script lang="ts">
	// PostMovo fork: a plan bought in the phone app is paid in that phone's
	// store, which alone can change or end it. So the web sells nothing on top
	// and shows the way there.
	import { Button } from '@openpost/ui/components/button';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import type { PhoneStore } from './plan-standing.svelte.ts';

	let { store, class: className }: { store: PhoneStore; class?: string } = $props();
</script>

<InlineNotice
	tone="info"
	message={store.notice()}
	class={['max-sm:flex-col max-sm:items-stretch', className].filter(Boolean).join(' ')}
>
	{#snippet actions()}
		<Button
			variant="outline"
			size="sm"
			class="[@media(pointer:coarse)]:min-h-11"
			href={store.href}
			target="_blank"
			rel="noreferrer"
			data-testid="billing-phone-store">{store.manage()}</Button
		>
	{/snippet}
</InlineNotice>
