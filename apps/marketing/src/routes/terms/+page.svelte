<script lang="ts">
	import { formatPolicyEffectiveDate, legalPolicy } from '@openpost/legal-policy';
	import { pricingValues } from '../_postmovo/pricing';

	const effectiveDate = formatPolicyEffectiveDate(legalPolicy.terms);
</script>

<header class="border-b py-14 sm:py-20">
	<div class="reading-shell">
		<p class="section-label">Legal</p>
		<h1 class="mt-4 text-4xl font-semibold tracking-tight text-balance sm:text-5xl">
			PostMovo Terms of Service
		</h1>
		<p class="mt-5 text-lg leading-8 text-muted-foreground">
			The agreement between you and PostMovo when you use postmovo.com, app.postmovo.com, the API or
			the MCP server.
		</p>
	</div>
</header>

<section class="section-pad">
	<article class="reading-shell prose dark:prose-invert">
		<p><strong>Effective date:</strong> {effectiveDate}</p>
		<p><strong>Version:</strong> {legalPolicy.terms.version}</p>

		<h2>1. The agreement</h2>
		<p>
			These terms apply when you create an account or use PostMovo (“PostMovo”, “we”, “us”). If you
			use PostMovo for an organisation, you confirm you may accept these terms for it. You must be
			at least 18. Our <a href="/privacy">Privacy Policy</a> explains how we handle personal data,
			and our <a href="/refunds">Refund Policy</a> is part of these terms.
		</p>

		<h2>2. The service</h2>
		<p>
			PostMovo lets you connect social media accounts, then draft, schedule, publish and track posts
			on them through the web app, the REST API and the MCP server. Which networks and features are
			available depends on each network’s approval of our app and its own rules, which can change.
			We show the status of every post, but a network may reject, delay or remove content, and we
			can’t guarantee that it publishes.
		</p>

		<h2>3. Your account</h2>
		<ul>
			<li>Give accurate account information and keep it current.</li>
			<li>Keep your password, passkeys, two-factor codes and API keys secret.</li>
			<li>Give workspace roles, API keys and AI assistant access only to people you trust.</li>
			<li>
				Tell us at <a href="mailto:contact@postmovo.com">contact@postmovo.com</a> straight away if you
				suspect someone else is using your account.
			</li>
		</ul>
		<p>
			You are responsible for what happens through your account, including through API keys and AI
			assistants you connect.
		</p>

		<h2>4. Connected social accounts</h2>
		<p>
			You allow PostMovo to act on the accounts you connect, only to do what you ask: publish and
			schedule posts, read their results and, where you use them, read comments and statistics. You
			must have the right to use each account and each piece of content. Your use stays subject to
			each network’s own terms and policies. You can disconnect an account in PostMovo at any time
			and remove our access in the network’s settings.
		</p>
		<p>
			By using PostMovo’s YouTube integration you also agree to the
			<a href="https://www.youtube.com/t/terms">YouTube Terms of Service</a>, and Google’s use of
			your data is described in the
			<a href="https://policies.google.com/privacy">Google Privacy Policy</a>.
		</p>
		<h3 id="youtube-data-exports" class="scroll-mt-24">YouTube data you export</h3>
		<p>
			If you download YouTube API data from PostMovo, for example a report or a spreadsheet, you
			must follow the
			<a
				href="https://developers.google.com/youtube/terms/developer-policies#refreshing-storing-and-displaying-api-data"
				>YouTube API Services Developer Policies</a
			>
			for that copy: delete or refresh each item within 30 days of when it was fetched from YouTube, and
			delete it within seven days of the channel owner revoking access or asking for deletion.
		</p>

		<h2>5. Your content</h2>
		<p>
			You keep all rights to the content you upload or write. You give us permission to store, copy
			and send it to the networks you choose, only to run the service for you. You are responsible
			for your content and for having the rights to publish it.
		</p>

		<h2>6. Acceptable use</h2>
		<p>Don’t use PostMovo to:</p>
		<ul>
			<li>break the law or a network’s rules, or post content you have no right to post;</li>
			<li>send spam, run fake or coordinated inauthentic accounts, or manipulate engagement;</li>
			<li>harass people, or post content that exploits or endangers anyone;</li>
			<li>get around usage limits, security controls or a network’s restrictions;</li>
			<li>overload, probe or interfere with the service or other customers’ data.</li>
		</ul>
		<p>
			We may pause publishing or suspend an account that breaks these rules or puts the service or
			our network access at risk. Where we can, we tell you first and give you a chance to fix it.
		</p>

		<h2>7. Plans and payment</h2>
		<p>
			Each plan has a fixed price for a month or a year and a number of channels, shown on the
			<a href="/pricing">pricing page</a>. Payments are processed by our reseller, which acts as the
			merchant of record and handles sales tax and VAT.
		</p>
		<p>
			You can try one plan free for {pricingValues.trial} days, and a channel can be part of a free trial
			only once. If you gave a payment method when the trial started, the plan is charged on the day the
			trial ends, unless you cancel before that. We email you before the first charge. An account that
			has the Free plan keeps it, with its limits.
		</p>
		<p>
			Subscriptions renew until you cancel. You can cancel any time in Settings and keep access
			until the end of the period you paid for. If a payment fails and is not made good within 7
			days, publishing stops. We give notice before changing prices for an existing subscription.
		</p>
		<p>
			After a plan ends you can still sign in and see your posts. We keep your media for 90 days
			after that and may then delete it.
		</p>

		<h2>8. Ending the service</h2>
		<p>
			You can delete your account at any time in Settings. We may end the service for an account
			that seriously or repeatedly breaks these terms, or if we stop offering PostMovo, with
			reasonable notice where possible. Deleting your account doesn’t remove posts already published
			on a network; delete those on the network itself.
		</p>

		<h2>9. Availability and liability</h2>
		<p>
			We work to keep PostMovo reliable and your data safe, but the service is provided “as is” and
			may sometimes be unavailable. To the extent the law allows, we are not liable for indirect or
			consequential losses, or for what networks do with your content, and our total liability is
			limited to what you paid us in the 12 months before the claim. Nothing in these terms limits
			rights you have as a consumer that the law doesn’t allow us to limit.
		</p>

		<h2>10. Changes</h2>
		<p>
			We may update these terms as the service or the law changes. For material changes we tell you
			in the app or by email before they take effect, and you may be asked to accept the new
			version. If you don’t agree, you can stop using PostMovo and delete your account.
		</p>

		<h2>11. Contact</h2>
		<p>
			Questions about these terms: <a href="mailto:contact@postmovo.com">contact@postmovo.com</a>.
		</p>
	</article>
</section>
