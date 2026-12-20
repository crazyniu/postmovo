<script lang="ts">
	import Check from '@lucide/svelte/icons/check';
	import ChevronsRight from '@lucide/svelte/icons/chevrons-right';
	import Minus from '@lucide/svelte/icons/minus';
	import Plus from '@lucide/svelte/icons/plus';
	import Doodle from './Doodle.svelte';
	import Faq, { type FaqItem } from './Faq.svelte';
	import {
		comparison,
		freeChannels,
		maxChannels,
		planCards,
		planMonthly,
		planTotal,
		priceFrom,
		trialDays,
		usd,
		volumeBands,
		yearlyFreeMonths,
		type BillingCycle
	} from './pricing';
	import { signupUrl } from './site';

	// Buffer's pricing layout: one channel count and one billing choice drive every card.
	let channels = $state(1);
	let cycle = $state<BillingCycle>('yearly');

	const setChannels = (next: number) => {
		channels = Math.min(maxChannels, Math.max(1, next));
	};
	const channelWord = (count: number) => (count === 1 ? '1 channel' : `${count} channels`);
	const cycles = [
		{ value: 'monthly', label: 'Monthly' },
		{ value: 'yearly', label: 'Yearly' }
	] as const;

	const faqs: FaqItem[] = [
		{
			question: 'Is PostMovo free?',
			answer: [
				`Yes. The Free plan lets you connect up to ${freeChannels} channels and schedule posts at no cost. Paid plans start at $${priceFrom} per channel a month, billed yearly.`
			]
		},
		{
			question: 'Is there a free trial?',
			answer: [
				`Yes. Every account can start a ${trialDays}-day trial of the Team plan from inside the app, once, without a card. When it ends you are back on Free: your channels stay connected, and the ones past the first ${freeChannels} are locked until you upgrade.`
			]
		},
		{
			question: 'What counts as a channel?',
			answer: [
				'Each account you post to: a YouTube channel, a TikTok account, a Facebook Page. Three YouTube channels count as three.'
			]
		},
		{
			question: 'How does the price change with more channels?',
			answer: [
				`The first ${volumeBands[0]?.label.split('–')[1] ?? '10'} channels are charged at the full rate, and every channel after that costs less. The table on this page lists the rate for each band of channels.`
			]
		},
		{
			question: 'Should I pay monthly or yearly?',
			answer: [
				`Either works. Yearly billing charges ten months for twelve, so you save ${yearlyFreeMonths} months.`
			]
		},
		{
			question: 'What is the difference between Essentials and Team?',
			answer: [
				'Essentials is for one person. Team adds unlimited team members, access levels, content approval and several workspaces.'
			]
		},
		{
			question: 'Can I add or remove channels later?',
			answer: [
				'Yes. Connect or disconnect channels whenever you like, and your bill follows the number of channels you have connected.'
			]
		},
		{
			question: 'Are AI agents included?',
			answer: [
				'Yes, on every plan, Free included. The MCP server, CLI and API have no separate charge, so Claude, ChatGPT or any agent can schedule for you.'
			]
		},
		{
			question: 'Who handles sales tax and VAT?',
			answer: [
				'Payments are handled by our reseller, who also takes care of sales tax and VAT. Cancel any time from Settings.'
			]
		},
		{
			question: 'Do you offer refunds?',
			answer: ['Yes. The refund policy below explains when and how.']
		}
	];
</script>

<div class="pm-site pm-page">
	<section class="pm-prh">
		<Doodle kind="sparkle" class="pm-prh-spark pm-prh-spark--a" color="#d65cfb" />
		<Doodle kind="sparkle" class="pm-prh-spark pm-prh-spark--b" color="#a78bfa" />
		<div class="pm-wrap">
			<h1>
				<span class="pm-prh-ring"
					>Pricing<Doodle kind="underline" class="pm-prh-line" color="#d65cfb" /></span
				>
				that follows your channels
			</h1>
			<p>
				Start free with up to {freeChannels} channels. After that you pay per connected channel, and each
				extra channel costs less.
			</p>
		</div>
	</section>

	<section class="pm-wrap" aria-label="Plans">
		<div class="pm-prt">
			<div class="pm-prt-step" role="group" aria-label="Number of channels">
				<button
					type="button"
					aria-label="Fewer channels"
					disabled={channels <= 1}
					onclick={() => setChannels(channels - 1)}><Minus aria-hidden="true" /></button
				>
				<span aria-live="polite">{channelWord(channels)}</span>
				<button
					type="button"
					aria-label="More channels"
					disabled={channels >= maxChannels}
					onclick={() => setChannels(channels + 1)}><Plus aria-hidden="true" /></button
				>
			</div>
			<div class="pm-prt-cycle" role="group" aria-label="Billing frequency">
				{#each cycles as option (option.value)}
					<button
						type="button"
						aria-pressed={cycle === option.value}
						onclick={() => (cycle = option.value)}
					>
						{option.label}
						{#if option.value === 'yearly'}<em>Save {yearlyFreeMonths} months</em>{/if}
					</button>
				{/each}
			</div>
		</div>

		<div class="pm-prc-grid">
			{#each planCards as plan (plan.id)}
				<article class="pm-prc" class:pm-prc--pop={plan.recommended}>
					<div class="pm-prc-head">
						<h2>{plan.name}</h2>
						{#if plan.recommended}<span class="pm-prc-badge">Recommended</span>{/if}
					</div>
					{#if plan.id === 'free'}
						<div class="pm-prc-price"><b>$0</b></div>
						<p class="pm-prc-sub">Up to {freeChannels} channels</p>
					{:else}
						<div class="pm-prc-price">
							<b>{usd(planMonthly(plan.id, channels, cycle))}</b><span>/month</span>
						</div>
						<p class="pm-prc-sub">
							{channelWord(channels)} ·
							{cycle === 'yearly'
								? `${usd(planTotal(plan.id, channels, cycle))} billed yearly`
								: 'billed monthly'}
						</p>
					{/if}
					<p class="pm-prc-best">{plan.tagline}</p>
					<a
						class="pm-btn pm-prc-cta"
						class:pm-btn--primary={plan.recommended}
						href={signupUrl}
						aria-label="{plan.cta} on the {plan.name} plan"
						>{plan.cta}<ChevronsRight aria-hidden="true" /></a
					>
					<div class="pm-prc-list">
						<p>{plan.listLabel}</p>
						<ul>
							{#each plan.features as item (item)}
								<li><Check aria-hidden="true" strokeWidth={2.4} />{item}</li>
							{/each}
						</ul>
					</div>
				</article>
			{/each}
		</div>
		<p class="pm-prc-note">
			Every account starts on Free. Upgrade in the app when you need more channels or want to bring
			your team.
		</p>
	</section>

	<section class="pm-section pm-section--tight" aria-labelledby="pm-vol-title">
		<div class="pm-wrap pm-vol">
			<div class="pm-vol-copy">
				<h2 id="pm-vol-title">Each extra channel costs less</h2>
				<p>
					Your first channels are charged at the full rate. Past ten, every channel you add is
					cheaper, so the average price per channel falls as you grow. Rates are per channel per
					month on monthly billing; yearly billing takes {yearlyFreeMonths} months off.
				</p>
			</div>
			<table class="pm-vol-table">
				<thead>
					<tr>
						<th scope="col">Channels</th>
						<th scope="col">Essentials</th>
						<th scope="col">Team</th>
					</tr>
				</thead>
				<tbody>
					{#each volumeBands as band (band.label)}
						<tr>
							<th scope="row">{band.label}</th>
							<td>{usd(band.essentials)} each</td>
							<td>{usd(band.team)} each</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	</section>

	<section class="pm-section" aria-labelledby="pm-cmp-title">
		<div class="pm-wrap">
			<h2 id="pm-cmp-title" class="pm-cmp-title">Compare what each plan includes</h2>
			<p class="pm-cmp-lede">
				AI agents, the API, the inbox and Insights are on every plan. Paid plans add channels,
				publishing extras and teamwork.
			</p>
			<!-- The table scrolls sideways on phones; keyboard users need to focus it to scroll. -->
			<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
			<div class="pm-cmp-scroll" role="region" aria-labelledby="pm-cmp-title" tabindex="0">
				<table class="pm-cmp">
					<thead>
						<tr>
							<th scope="col"><span class="pm-sr">Feature</span></th>
							{#each planCards as plan (plan.id)}
								<th scope="col" class:pm-cmp-pop={plan.recommended}>
									<span class="pm-cmp-plan">{plan.name}</span>
									<span class="pm-cmp-price"
										>{plan.id === 'free'
											? '$0'
											: `From ${usd(planMonthly(plan.id, 1, 'yearly'))} a channel`}</span
									>
								</th>
							{/each}
						</tr>
					</thead>
					<tbody>
						{#each comparison as section (section.group)}
							<tr class="pm-cmp-group">
								<th scope="rowgroup" colspan={planCards.length + 1}>{section.group}</th>
							</tr>
							{#each section.rows as row (row.name)}
								<tr>
									<th scope="row">{row.name}</th>
									{#each row.values as value, index (index)}
										<td class:pm-cmp-pop={planCards[index]?.recommended}>
											{#if value === true}
												<Check aria-label="Included" strokeWidth={2.4} />
											{:else if value === false}
												<span class="pm-cmp-no" aria-label="Not included">–</span>
											{:else}
												{value}
											{/if}
										</td>
									{/each}
								</tr>
							{/each}
						{/each}
					</tbody>
				</table>
			</div>
		</div>
	</section>

	<section class="pm-section pm-section--tight">
		<div class="pm-wrap">
			<Faq items={faqs} id="pm-pfaq-title" />
			<p class="pm-prc-refund"><a class="pm-link" href="/refunds">Read the refund policy</a></p>
		</div>
	</section>
</div>

<style>
	.pm-prh {
		position: relative;
		padding-block: 96px 56px;
		text-align: center;
	}
	.pm-prh h1 {
		font-size: clamp(36px, 5.6vw, 68px);
		line-height: 1.08;
		max-width: 940px;
		margin-inline: auto;
	}
	.pm-prh p {
		max-width: 640px;
		margin: 22px auto 0;
		color: var(--pm-muted);
		font-size: 18px;
	}
	.pm-prh-ring {
		position: relative;
		display: inline-block;
	}
	.pm-prh-ring :global(.pm-prh-line) {
		position: absolute;
		inset-block-end: -0.16em;
		inset-inline: -2% -2%;
		width: 104%;
		height: auto;
		pointer-events: none;
	}
	.pm-prh :global(.pm-prh-spark) {
		position: absolute;
		width: 56px;
		height: 56px;
		pointer-events: none;
	}
	.pm-prh :global(.pm-prh-spark--a) {
		inset-block-start: 86px;
		inset-inline-start: max(24px, calc(50% - 560px));
	}
	.pm-prh :global(.pm-prh-spark--b) {
		inset-block-start: 190px;
		inset-inline-end: max(24px, calc(50% - 560px));
		width: 40px;
		height: 40px;
	}

	.pm-prt {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: center;
		gap: 14px;
		margin-block-end: 32px;
	}
	.pm-prt-step,
	.pm-prt-cycle {
		display: flex;
		align-items: center;
		height: 52px;
		padding: 5px;
		border: 1px solid var(--pm-line);
		border-radius: 999px;
		background: var(--pm-card);
	}
	.pm-prt button {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 8px;
		height: 100%;
		border: 0;
		border-radius: 999px;
		background: none;
		color: var(--pm-muted);
		font: inherit;
		font-size: 15px;
		font-weight: 600;
		cursor: pointer;
		transition:
			background 0.15s,
			color 0.15s;
	}
	.pm-prt button:hover:not(:disabled) {
		color: var(--pm-fg);
	}
	.pm-prt button:focus-visible {
		outline: 2px solid var(--pm-pink);
		outline-offset: 2px;
	}
	.pm-prt button:disabled {
		opacity: 0.35;
		cursor: default;
	}
	.pm-prt-step button {
		width: 42px;
		background: rgb(255 255 255 / 0.06);
		color: var(--pm-fg);
	}
	.pm-prt-step button :global(svg) {
		width: 16px;
		height: 16px;
	}
	.pm-prt-step span {
		min-width: 124px;
		font-weight: 650;
		font-variant-numeric: tabular-nums;
		text-align: center;
	}
	.pm-prt-cycle button {
		padding-inline: 18px;
	}
	.pm-prt-cycle button[aria-pressed='true'] {
		background: #612bd3;
		color: #fff;
	}
	.pm-prt-cycle em {
		padding: 2px 8px;
		border-radius: 999px;
		background: rgb(192 132 252 / 0.18);
		color: #d8b4fe;
		font-size: 12px;
		font-style: normal;
		font-weight: 700;
	}
	.pm-prt-cycle button[aria-pressed='true'] em {
		background: rgb(255 255 255 / 0.2);
		color: #fff;
	}

	.pm-prc-grid {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 20px;
		align-items: stretch;
		max-width: 1120px;
		margin-inline: auto;
	}
	.pm-prc {
		display: flex;
		flex-direction: column;
		gap: 14px;
		padding: 30px 28px 32px;
		border: 1px solid var(--pm-line);
		border-radius: 20px;
		background: var(--pm-card);
	}
	.pm-prc--pop {
		border-color: transparent;
		background: linear-gradient(170deg, #7c3aed 0%, #612bd3 45%, #3b0f8f 100%);
		box-shadow: 0 30px 70px -32px rgb(124 58 237 / 0.75);
	}
	.pm-prc-head {
		min-height: 30px;
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 10px;
	}
	.pm-prc-head h2 {
		font-size: 20px;
		letter-spacing: -0.01em;
	}
	.pm-prc-badge {
		padding: 4px 12px;
		border-radius: 999px;
		background: #fff;
		color: #3b0f8f;
		font-size: 12.5px;
		font-weight: 700;
	}
	.pm-prc-price {
		display: flex;
		align-items: baseline;
		gap: 4px;
	}
	.pm-prc-price b {
		font-family: var(--pm-font-display);
		font-size: 48px;
		font-weight: 750;
		letter-spacing: -0.04em;
		line-height: 1;
	}
	.pm-prc-price span {
		color: var(--pm-muted);
		font-size: 15px;
	}
	.pm-prc--pop .pm-prc-price span,
	.pm-prc--pop .pm-prc-sub,
	.pm-prc--pop .pm-prc-best,
	.pm-prc--pop .pm-prc-list p {
		color: rgb(255 255 255 / 0.82);
	}
	.pm-prc-sub {
		margin-block-start: -4px;
		color: var(--pm-muted);
		font-size: 14.5px;
		font-variant-numeric: tabular-nums;
	}
	.pm-prc-best {
		min-height: 3em;
		color: var(--pm-muted);
		font-size: 15px;
		line-height: 1.5;
	}
	.pm-prc-cta {
		width: 100%;
	}
	.pm-prc-list {
		margin-block-start: 8px;
		padding-block-start: 20px;
		border-block-start: 1px solid var(--pm-line);
	}
	.pm-prc-list p {
		margin-block-end: 14px;
		color: var(--pm-muted);
		font-size: 13.5px;
		font-weight: 600;
	}
	.pm-prc-list ul {
		display: grid;
		gap: 12px;
		margin: 0;
		padding: 0;
		list-style: none;
		font-size: 14.5px;
		line-height: 1.4;
	}
	.pm-prc--pop .pm-prc-list {
		border-color: rgb(255 255 255 / 0.2);
	}
	.pm-prc-list li {
		display: flex;
		align-items: flex-start;
		gap: 10px;
	}
	.pm-prc-list :global(svg) {
		flex: none;
		width: 16px;
		height: 16px;
		margin-block-start: 1px;
		color: #c084fc;
	}
	.pm-prc--pop .pm-prc-list :global(svg) {
		color: #fff;
	}
	.pm-prc-note {
		max-width: 700px;
		margin: 28px auto 0;
		color: var(--pm-muted);
		text-align: center;
	}

	.pm-vol {
		display: grid;
		grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
		gap: 48px;
		align-items: center;
		max-width: 1120px;
	}
	.pm-vol-copy h2 {
		font-size: clamp(28px, 3.4vw, 40px);
	}
	.pm-vol-copy p {
		margin-block-start: 16px;
		color: var(--pm-muted);
		font-size: 16.5px;
		line-height: 1.6;
	}
	.pm-vol-table {
		width: 100%;
		border: 1px solid var(--pm-line);
		border-radius: 20px;
		border-collapse: separate;
		border-spacing: 0;
		background: var(--pm-card);
		font-size: 15.5px;
		font-variant-numeric: tabular-nums;
		overflow: hidden;
	}
	.pm-vol-table th,
	.pm-vol-table td {
		padding: 15px 22px;
		border-block-end: 1px solid var(--pm-line);
		text-align: start;
	}
	.pm-vol-table thead th {
		color: #c4a1ff;
		font-size: 13px;
		font-weight: 700;
		letter-spacing: 0.08em;
		text-transform: uppercase;
	}
	.pm-vol-table tbody th {
		font-weight: 600;
	}
	.pm-vol-table td {
		color: #e5e5e5;
	}
	.pm-vol-table tbody tr:last-child > * {
		border-block-end: 0;
	}

	.pm-cmp-title {
		max-width: 760px;
		margin-inline: auto;
		font-size: clamp(30px, 4vw, 48px);
		text-align: center;
	}
	.pm-cmp-lede {
		max-width: 560px;
		margin: 16px auto 40px;
		color: var(--pm-muted);
		text-align: center;
	}
	.pm-cmp-scroll {
		overflow-x: auto;
		border: 1px solid var(--pm-line);
		border-radius: 20px;
		background: #111;
	}
	.pm-cmp-scroll:focus-visible {
		outline: 2px solid var(--pm-pink);
		outline-offset: 3px;
	}
	.pm-cmp {
		width: 100%;
		min-width: 640px;
		border-collapse: collapse;
		font-size: 15px;
	}
	.pm-cmp th,
	.pm-cmp td {
		padding: 14px 18px;
		border-block-end: 1px solid var(--pm-line);
		text-align: center;
	}
	.pm-cmp tbody th {
		width: 34%;
		color: #e5e5e5;
		font-weight: 500;
		text-align: start;
	}
	.pm-cmp thead th {
		padding-block: 22px;
		vertical-align: bottom;
	}
	.pm-cmp-plan {
		display: block;
		font-family: var(--pm-font-display);
		font-size: 17px;
		font-weight: 700;
	}
	.pm-cmp-price {
		display: block;
		margin-block-start: 4px;
		color: var(--pm-muted);
		font-size: 13.5px;
		font-weight: 500;
	}
	.pm-cmp .pm-cmp-pop {
		background: rgb(97 43 211 / 0.16);
	}
	.pm-cmp thead .pm-cmp-pop {
		background: rgb(97 43 211 / 0.3);
	}
	.pm-cmp-group th {
		padding-block: 22px 10px;
		color: #c4a1ff;
		font-size: 13px;
		font-weight: 700;
		letter-spacing: 0.08em;
		text-align: start;
		text-transform: uppercase;
	}
	.pm-cmp td {
		color: #e5e5e5;
	}
	.pm-cmp-no {
		color: var(--pm-faint);
	}
	.pm-cmp td :global(svg) {
		display: inline-block;
		width: 18px;
		height: 18px;
		color: #c084fc;
		vertical-align: middle;
	}
	.pm-cmp tbody tr:last-child > * {
		border-block-end: 0;
	}
	.pm-sr {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
	}
	.pm-prc-refund {
		margin-block-start: 24px;
		text-align: center;
	}

	@media (max-width: 960px) {
		.pm-prc-grid {
			grid-template-columns: 1fr;
			max-width: 520px;
		}
		.pm-prc-best {
			min-height: 0;
		}
		.pm-vol {
			grid-template-columns: 1fr;
			gap: 28px;
		}
	}
	@media (max-width: 640px) {
		.pm-prh {
			padding-block: 64px 40px;
		}
		.pm-prh :global(.pm-prh-spark) {
			display: none;
		}
		.pm-prh p {
			font-size: 16.5px;
		}
		.pm-prt-cycle button {
			padding-inline: 14px;
		}
		.pm-vol-table th,
		.pm-vol-table td {
			padding: 14px 16px;
			white-space: nowrap;
		}
		.pm-cmp {
			min-width: 0;
			font-size: 13.5px;
			table-layout: fixed;
		}
		.pm-cmp th,
		.pm-cmp td {
			padding: 12px 8px;
		}
		/* A fixed layout takes its column widths from the first row. */
		.pm-cmp thead th:first-child {
			width: 38%;
		}
		.pm-cmp thead th {
			padding-inline: 2px;
		}
		.pm-cmp tbody th {
			padding-inline-start: 14px;
		}
		.pm-cmp-plan {
			font-size: 13px;
		}
		/* The cards above carry the prices; the narrow columns keep only the plan names. */
		.pm-cmp-price {
			display: none;
		}
		.pm-cmp-group th {
			padding-inline-start: 14px;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.pm-prc-cta,
		.pm-prt button {
			transition: none;
		}
	}
</style>
