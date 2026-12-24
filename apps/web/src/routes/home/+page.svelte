<script lang="ts">
	import HomePage from '#lib/postmovo/home/home-page.svelte';
	import { m } from '#lib/paraglide/messages.js';
</script>

<svelte:head>
	<title>{m.preview_home()} - PostMovo</title>
</svelte:head>

<HomePage />
