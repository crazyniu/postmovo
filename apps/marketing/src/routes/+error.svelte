<script lang="ts">
	import { page } from '$app/state';
	import ErrorRecovery from './_components/ErrorRecovery.svelte';
	import { marketingErrorRecovery } from './_error-recovery';
</script>

<svelte:head>
	<title
		>{page.status === 404 ? marketingErrorRecovery.label : 'Something went wrong'} · PostMovo</title
	>
	<meta name="robots" content="noindex" />
</svelte:head>

<ErrorRecovery status={page.status} />
