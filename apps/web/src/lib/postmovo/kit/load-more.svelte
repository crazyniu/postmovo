<script lang="ts">
	// The end of a list that has more: it reads on by itself once it comes into
	// view, and the button does the same by hand.
	import { Button } from '@openpost/ui/components/button';
	import { m } from '#lib/paraglide/messages.js';

	let {
		more,
		loading = false,
		onmore
	}: { more: boolean; loading?: boolean; onmore: () => void } = $props();

	function inView(node: HTMLElement) {
		const observer = new IntersectionObserver(
			(entries) => {
				if (entries.some((entry) => entry.isIntersecting) && more && !loading) onmore();
			},
			{ rootMargin: '600px' }
		);
		observer.observe(node);
		return () => observer.disconnect();
	}
</script>

{#if more}
	<div class="flex justify-center" {@attach inView}>
		<Button variant="outline" disabled={loading} onclick={onmore}>{m.common_load_more()}</Button>
	</div>
{/if}
