<script lang="ts">
	import { formatPolicyEffectiveDate, legalPolicy } from '@openpost/legal-policy';
	import { pricingValues } from '../_postmovo/pricing';

	const effectiveDate = formatPolicyEffectiveDate(legalPolicy.refunds);
</script>

<header class="border-b py-14 sm:py-20">
	<div class="reading-shell">
		<p class="section-label">Legal</p>
		<h1 class="mt-4 text-4xl font-semibold tracking-tight text-balance sm:text-5xl">
			Refund Policy
		</h1>
		<p class="mt-5 text-lg leading-8 text-muted-foreground">
			How cancelling and refunds work for PostMovo subscriptions.
		</p>
	</div>
</header>

<section class="section-pad">
	<article class="reading-shell prose dark:prose-invert">
		<p><strong>Effective date:</strong> {effectiveDate}</p>
		<p><strong>Version:</strong> {legalPolicy.refunds.version}</p>
		<p>This policy is part of our <a href="/terms">Terms of Service</a>.</p>

		<h2>Try before you pay</h2>
		<p>
			Signing up, connecting channels and writing posts is free, and the first plan you choose
			starts with {pricingValues.trial} free days. Cancel before they end and you pay nothing.
		</p>

		<h2>Cancelling</h2>
		<p>
			You can cancel any time in Settings. Your plan keeps working until the end of the period you
			paid for, and it won’t renew. Cancelling doesn’t delete your posts or media.
		</p>

		<h2>Refunds</h2>
		<ul>
			<li>
				<strong>First payment.</strong> If PostMovo isn’t right for you, ask within 14 days of your first
				paid charge and we refund it in full.
			</li>
			<li>
				<strong>Mistakes.</strong> If you were charged twice, charged after cancelling, or charged the
				wrong amount, we refund the difference.
			</li>
			<li>
				<strong>Service problems.</strong> If a problem on our side stopped you from publishing for a
				significant part of a billing period, ask us and we’ll refund or credit that period fairly.
			</li>
			<li>
				Otherwise, renewals that have already started aren’t refunded for the unused part of the
				period.
			</li>
		</ul>
		<p>
			If you’re a consumer, you may have additional rights under the law where you live, and this
			policy doesn’t limit them.
		</p>

		<h2>How to ask</h2>
		<p>
			Email <a href="mailto:contact@postmovo.com">contact@postmovo.com</a> from the address you sign in
			with, and say which charge it’s about. Refunds go back to the original payment method through our
			reseller, usually within 5 to 10 business days.
		</p>
	</article>
</section>
