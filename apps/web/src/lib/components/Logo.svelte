<script lang="ts">
	interface Props {
		class?: string;
		width?: number;
		height?: number;
		decorative?: boolean;
	}

	let { class: className = '', width = 100, height = 28, decorative = false }: Props = $props();
	const size = $derived(Math.min(width, height));
</script>

<div class="flex max-w-full min-w-0 items-center gap-2 {className}">
	<!-- PostMovo fork: the PostMovo tile replaces the OpenPost Converge mark. -->
	<img
		src="/assets/brand/postmovo-mark.png"
		alt={decorative ? '' : 'PostMovo'}
		aria-hidden={decorative ? 'true' : undefined}
		width={size}
		height={size}
		style:height={`${size}px`}
		style:max-width={`${size}px`}
		class="min-w-0 shrink-0 object-contain"
	/>
</div>
