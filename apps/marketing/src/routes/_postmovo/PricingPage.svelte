<script lang="ts">
	import Check from '@lucide/svelte/icons/check';
	import Clock from '@lucide/svelte/icons/clock';
	import Info from '@lucide/svelte/icons/info';
	import Lock from '@lucide/svelte/icons/lock';
	import Minus from '@lucide/svelte/icons/minus';
	import Plus from '@lucide/svelte/icons/plus';
	import Faq from './Faq.svelte';
	import PlatformTile from './PlatformTile.svelte';
	import { channels, loginUrl, pricePerChannel, signupUrl, trialChannels, trialDays } from './site';

	let count = $state(6);
	const total = $derived(count * pricePerChannel);

	const included = [
		'Unlimited scheduled posts',
		'Calendar, queue and drafts',
		'Per-channel captions and media',
		'Ideas board and templates',
		'Insights and PDF reports',
		'Comments inbox',
		'Team members and approvals',
		'REST API, MCP and webhooks'
	];
	const faqs = [
		{
			question: 'What counts as a channel?',
			answer:
				'Each account you post to: a YouTube channel, a TikTok account, a Facebook Page. Three YouTube channels count as three.'
		},
		{
			question: 'Are there limits on posts?',
			answer:
				'No monthly post limit and no per-post fees. Networks have their own daily limits, which we show before you schedule.'
		},
		{
			question: 'Can several people use one account?',
			answer:
				'Yes. Invite your team to a workspace at no extra cost; roles control who can publish and who only drafts.'
		},
		{
			question: 'Do you offer refunds?',
			answer: 'Yes. Our refund policy explains when and how.'
		}
	];
</script>

<div class="pm-site">
	<section class="pm-phero">
		<div class="pm-wrap">
			<h1>Simple pricing.<br />Pay for the channels you use.</h1>
			<p>
				${pricePerChannel} per channel per month, every feature included. Start with a {trialDays}-day
				free trial.
			</p>
			<div class="pm-pgrid">
				<div class="pm-pcard">
					<b class="pm-pname">PostMovo</b>
					<div class="pm-price"><b>${pricePerChannel}</b><span>per channel / month</span></div>
					<p class="pm-muted">
						Every feature included. Add or remove channels whenever you like; we prorate the
						difference.
					</p>
					<div class="pm-calc">
						<span id="pm-calc-label">Channels</span>
						<div class="pm-stepper" role="group" aria-labelledby="pm-calc-label">
							<button
								type="button"
								aria-label="Fewer channels"
								disabled={count <= 1}
								onclick={() => (count = Math.max(1, count - 1))}><Minus /></button
							>
							<span class="pm-count" aria-live="polite">{count}</span>
							<button
								type="button"
								aria-label="More channels"
								disabled={count >= 99}
								onclick={() => (count = Math.min(99, count + 1))}><Plus /></button
							>
						</div>
						<div class="pm-calc-total"><b>${total} / month</b><small>billed monthly</small></div>
					</div>
					<a class="pm-btn pm-btn--primary pm-btn--lg pm-pcard-cta" href={signupUrl}
						>Start {trialDays}-day free trial</a
					>
					<ul class="pm-checks pm-checks--ok pm-incl">
						{#each included as item (item)}
							<li><Check aria-hidden="true" />{item}</li>
						{/each}
					</ul>
				</div>
				<div>
					<div class="pm-trial">
						<span class="pm-eyebrow"><Clock aria-hidden="true" />Free trial</span>
						<h2>{trialDays} days, on us</h2>
						<ul class="pm-checks">
							<li><Check aria-hidden="true" />Connect up to {trialChannels} channels</li>
							<li><Check aria-hidden="true" />Every feature, including API and MCP</li>
							<li><Check aria-hidden="true" />Your posts stay if you don’t continue</li>
						</ul>
					</div>
					<p class="pm-note">
						<Info aria-hidden="true" /><span
							><b>X</b> is included in paid plans with a monthly posting allowance that covers X’s own
							API fees. It isn’t available during the trial.</span
						>
					</p>
					<p class="pm-note">
						<Lock aria-hidden="true" /><span
							>Payments are handled by our reseller, who also takes care of sales tax and VAT.
							Cancel any time from Settings.</span
						>
					</p>
				</div>
			</div>
		</div>
	</section>

	<section class="pm-section pm-channels" aria-labelledby="pm-pchannels-title">
		<div class="pm-wrap">
			<div class="pm-section-head">
				<h2 id="pm-pchannels-title">Channels you can connect</h2>
				<p>
					Each network has to approve our app before we can post for you. We open them as approvals
					arrive.
				</p>
			</div>
			<ul class="pm-chgrid">
				{#each channels as channel (channel.slug)}
					<li>
						<PlatformTile platform={channel.slug} size={30} />
						<b>{channel.name}</b>
						{#if channel.available}
							<span class="pm-chip pm-chip--ok">Available</span>
						{:else}
							<span class="pm-chip">Coming soon{channel.note ? ` · ${channel.note}` : ''}</span>
						{/if}
					</li>
				{/each}
			</ul>
			<p class="pm-muted pm-request">
				Missing one? <a class="pm-link" href={loginUrl}>Request a channel</a> from the Connect dialog
				in the app.
			</p>
		</div>
	</section>

	<section class="pm-section pm-section--alt" aria-labelledby="pm-pfaq-title">
		<div class="pm-wrap">
			<div class="pm-section-head"><h2 id="pm-pfaq-title">Pricing questions</h2></div>
			<Faq items={faqs} open={1} />
			<p class="pm-muted pm-request">
				<a class="pm-link" href="/refunds">Read the refund policy</a>
			</p>
		</div>
	</section>
</div>

<style>
	.pm-phero {
		padding: 72px 0 24px;
		text-align: center;
	}
	.pm-phero h1 {
		font-size: 52px;
		line-height: 1.06;
	}
	.pm-phero > div > p {
		font-size: 19px;
		color: var(--pm-muted);
		max-width: 620px;
		margin: 18px auto 0;
	}
	.pm-pgrid {
		display: grid;
		grid-template-columns: 1.25fr 1fr;
		gap: 24px;
		align-items: start;
		margin-top: 40px;
		text-align: start;
	}
	.pm-pcard {
		border: 1px solid var(--pm-line);
		border-radius: 20px;
		background: var(--pm-card);
		padding: 34px;
		box-shadow: var(--pm-shadow);
	}
	.pm-pname {
		font-size: 18px;
	}
	.pm-price {
		display: flex;
		align-items: baseline;
		gap: 8px;
		margin-top: 10px;
	}
	.pm-price b {
		font-size: 58px;
		letter-spacing: -0.03em;
		line-height: 1;
	}
	.pm-price span {
		color: var(--pm-muted);
		font-size: 16px;
	}
	.pm-pcard > p {
		margin: 10px 0 0;
	}
	.pm-calc {
		display: flex;
		align-items: center;
		gap: 14px;
		border: 1px solid var(--pm-line);
		border-radius: 14px;
		padding: 14px 16px;
		margin-top: 24px;
		background: var(--pm-section);
		flex-wrap: wrap;
	}
	.pm-calc > span {
		font-weight: 600;
	}
	.pm-stepper {
		display: flex;
		align-items: center;
		border: 1px solid var(--pm-line);
		border-radius: 10px;
		background: var(--pm-card);
	}
	.pm-stepper button {
		width: 44px;
		height: 44px;
		display: grid;
		place-items: center;
		background: none;
		border: 0;
		color: var(--pm-fg);
		cursor: pointer;
		border-radius: 10px;
	}
	.pm-stepper button:disabled {
		color: var(--pm-muted);
		cursor: default;
	}
	.pm-stepper :global(svg) {
		width: 18px;
		height: 18px;
	}
	.pm-stepper .pm-count {
		min-width: 36px;
		text-align: center;
		font-size: 17px;
		font-weight: 700;
	}
	.pm-calc-total {
		margin-inline-start: auto;
		text-align: end;
	}
	.pm-calc-total b {
		display: block;
		font-size: 22px;
	}
	.pm-calc-total small {
		color: var(--pm-muted);
	}
	.pm-pcard-cta {
		width: 100%;
		margin-top: 18px;
	}
	.pm-incl {
		grid-template-columns: 1fr 1fr;
		gap: 10px 24px;
		margin-top: 24px;
		font-size: 14.5px;
	}
	.pm-trial {
		border: 1px solid color-mix(in oklab, var(--pm-brand) 25%, var(--pm-bg));
		background: color-mix(in oklab, var(--pm-brand) 5%, var(--pm-bg));
		border-radius: 20px;
		padding: 28px;
	}
	.pm-trial h2 {
		font-size: 22px;
		margin-top: 14px;
	}
	.pm-trial ul {
		margin-top: 16px;
		font-size: 14.5px;
	}
	.pm-note {
		font-size: 13px;
		color: var(--pm-muted);
		background: var(--pm-card);
		border: 1px solid var(--pm-line);
		border-radius: 12px;
		padding: 14px 16px;
		margin: 16px 0 0;
		display: flex;
		gap: 10px;
	}
	.pm-note :global(svg) {
		width: 17px;
		height: 17px;
		flex: none;
		margin-top: 1px;
	}
	.pm-note b {
		color: var(--pm-fg);
	}
	.pm-channels {
		padding-top: 40px;
	}
	.pm-channels .pm-section-head {
		margin-bottom: 28px;
	}
	.pm-channels .pm-section-head h2 {
		font-size: 32px;
	}
	.pm-chgrid {
		list-style: none;
		padding: 0;
		margin: 0;
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		gap: 12px;
	}
	.pm-chgrid li {
		display: flex;
		align-items: center;
		gap: 12px;
		border: 1px solid var(--pm-line);
		border-radius: 12px;
		padding: 12px 14px;
		background: var(--pm-card);
	}
	.pm-chgrid b {
		flex: 1;
	}
	.pm-request {
		text-align: center;
		margin: 18px 0 0;
		font-size: 14px;
	}
	@media (max-width: 760px) {
		.pm-phero {
			padding: 44px 0 16px;
		}
		.pm-phero h1 {
			font-size: 36px;
		}
		.pm-phero > div > p {
			font-size: 16.5px;
		}
		.pm-pgrid,
		.pm-chgrid,
		.pm-incl {
			grid-template-columns: 1fr;
		}
		.pm-pcard {
			padding: 22px;
		}
		.pm-price b {
			font-size: 46px;
		}
		.pm-channels .pm-section-head h2 {
			font-size: 28px;
		}
	}
</style>
