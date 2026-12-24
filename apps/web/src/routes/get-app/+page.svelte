<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { useAppOffer } from '#lib/postmovo/get-app/app-offer.svelte.ts';
	import GetAppPage from '#lib/postmovo/get-app/get-app-page.svelte';

	const offer = useAppOffer();
</script>

<GetAppPage
	phone={offer.phone}
	onbrowser={() => {
		offer.decline();
		void goto(resolveAppPath('/'));
	}}
/>
