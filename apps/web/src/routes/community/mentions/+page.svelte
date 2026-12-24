<script lang="ts">
	import { m } from '#lib/paraglide/messages.js';
	import InboxPage from '#lib/postmovo/community/inbox-page.svelte';
</script>

<svelte:head>
	<title>{m.common_mentions()} - PostMovo</title>
</svelte:head>

<InboxPage kind="mention" />
