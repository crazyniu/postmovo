<script lang="ts">
	import BlogPage from '../_postmovo/BlogPage.svelte';

	let { data } = $props();
</script>

<BlogPage cards={data.cards} />
