<script lang="ts">
	import '../_postmovo/not-found.css';
	import { currentLocale, localize, named } from '../_postmovo/i18n';
	import Marked from '../_postmovo/Marked.svelte';
	import { errorRecoveryTexts, marketingErrorRecovery } from '../_error-recovery';

	let { status }: { status: number } = $props();
	const texts = $derived(named(errorRecoveryTexts, currentLocale()) ?? errorRecoveryTexts.en);
	const notFound = $derived(status === 404);
</script>

<section class="pm-site pm-page pm-nf" aria-labelledby="error-recovery-title">
	<div class="pm-nf-body">
		{#if notFound}
			<img
				class="pm-nf-art"
				src={marketingErrorRecovery.illustration}
				alt="404"
				width="672"
				height="352"
			/>
		{/if}
		<h1 id="error-recovery-title">
			<Marked text={notFound ? texts.title : 'This page [did not load]'} />
		</h1>
		<p class="pm-nf-text">{notFound ? texts.description : 'Try again, or return home.'}</p>
		<div class="pm-nf-actions">
			<a class="pm-btn pm-btn--primary pm-btn--lg" href={localize(marketingErrorRecovery.homeHref)}
				>{texts.home}</a
			>
			<a class="pm-btn pm-btn--lg" href={marketingErrorRecovery.helpHref}>{texts.help}</a>
		</div>
	</div>
</section>
