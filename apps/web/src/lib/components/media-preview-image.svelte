<script lang="ts">
	import { getAuthenticatedMediaURL } from '#lib/media-url.ts';

	let {
		mediaId,
		alt,
		class: className = '',
		onMissing
	}: {
		mediaId: string;
		alt: string;
		class?: string;
		onMissing?: () => void;
	} = $props();
	let originalAttemptedFor = $state('');

	const imageURL = $derived(getAuthenticatedMediaURL(`/media/${mediaId}/thumb/md`));
	const originalURL = $derived(getAuthenticatedMediaURL(`/media/${mediaId}`));

	function useOriginal(event: Event) {
		const image = event.currentTarget;
		if (!(image instanceof HTMLImageElement)) return;
		if (originalAttemptedFor !== mediaId && image.src.includes('/thumb/')) {
			originalAttemptedFor = mediaId;
			image.src = originalURL;
			return;
		}
		onMissing?.();
	}
</script>

<img src={imageURL} {alt} class={className} onerror={useOriginal} />
