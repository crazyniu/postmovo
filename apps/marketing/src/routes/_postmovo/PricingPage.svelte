<script lang="ts">
	import Check from '@lucide/svelte/icons/check';
	import ChevronsRight from '@lucide/svelte/icons/chevrons-right';
	import Minus from '@lucide/svelte/icons/minus';
	import Plus from '@lucide/svelte/icons/plus';
	import Doodle from './Doodle.svelte';
	import Faq, { type FaqItem } from './Faq.svelte';
	import { currentLocale, fill, localize, messages } from './i18n';
	import { siteLocale } from './i18n/locales';
	import { reveal } from './motion';
	import {
		comparison,
		maxChannels,
		planCards,
		planMonthly,
		planTotal,
		pricingValues,
		usd,
		volumeBands,
		type BillingCycle
	} from './pricing';
	import { signupUrl } from './site';

	// Buffer's pricing layout: one channel count and one billing choice drive every card.
	let channels = $state(1);
	// It opens on monthly billing, like the plans panel in the app.
	let cycle = $state<BillingCycle>('monthly');

	// Every text comes from the page's language; every number comes from pricing.ts.
	const t = $derived(messages().pricing);
	const cards = $derived(planCards(t));
	const compare = $derived(comparison(t, siteLocale(currentLocale()).lang));
	const say = (text: string) => fill(text, pricingValues);

	// Set by the first change, so prices tick and the saving pops only in answer to the visitor.
	let touched = $state(false);
	const setChannels = (next: number) => {
		channels = Math.min(maxChannels, Math.max(1, next));
		touched = true;
	};
	const setCycle = (next: BillingCycle) => {
		cycle = next;
		touched = true;
	};
	const channelWord = (count: number) =>
		count === 1 ? t.controls.oneChannel : fill(t.controls.channels, { count });
	const cycles = $derived([
		{ value: 'monthly', label: t.controls.monthly },
		{ value: 'yearly', label: t.controls.yearly }
	] as const);

	// The bracketed part of the title is the one the underline is drawn under.
	const title = $derived.by(() => {
		const parts = /^(.*?)\[(.+?)\](.*)$/su.exec(t.hero.title);
		return parts
			? { before: parts[1] ?? '', mark: parts[2] ?? '', after: parts[3] ?? '' }
			: { before: t.hero.title, mark: '', after: '' };
	});

	const faqs: FaqItem[] = $derived(
		t.faq.items.map((item) => ({ question: item.question, answer: item.answer.map(say) }))
	);
</script>

<div class="pm-site pm-page">
	<section class="pm-prh">
		<Doodle kind="sparkle" class="pm-prh-spark pm-prh-spark--a" color="#d65cfb" />
		<Doodle kind="sparkle" class="pm-prh-spark pm-prh-spark--b" color="#a78bfa" />
		<div class="pm-wrap">
			<h1 class="pm-enter">
				{title.before}{#if title.mark}<span class="pm-prh-ring"
						>{title.mark}<Doodle kind="underline" class="pm-prh-line" color="#d65cfb" /></span
					>{/if}{title.after}
			</h1>
			<p class="pm-enter" style="--i: 1">{say(t.hero.text)}</p>
		</div>
	</section>

	<section class="pm-wrap" aria-label={t.controls.plans}>
		<div class="pm-prt pm-enter" style="--i: 2" data-touched={touched ? '' : undefined}>
			<div class="pm-prt-step" role="group" aria-label={t.controls.channelCount}>
				<button
					type="button"
					aria-label={t.controls.fewer}
					disabled={channels <= 1}
					onclick={() => setChannels(channels - 1)}><Minus aria-hidden="true" /></button
				>
				<span aria-live="polite">{channelWord(channels)}</span>
				<button
					type="button"
					aria-label={t.controls.more}
					disabled={channels >= maxChannels}
					onclick={() => setChannels(channels + 1)}><Plus aria-hidden="true" /></button
				>
			</div>
			<div class="pm-prt-cycle" role="group" aria-label={t.controls.billing}>
				{#each cycles as option (option.value)}
					<button
						type="button"
						aria-pressed={cycle === option.value}
						onclick={() => setCycle(option.value)}
					>
						{option.label}
						{#if option.value === 'yearly'}<em>{say(t.controls.save)}</em>{/if}
					</button>
				{/each}
			</div>
		</div>

		<div class="pm-prc-grid">
			{#each cards as plan, index (plan.id)}
				<article
					class="pm-prc pm-card pm-enter"
					class:pm-prc--pop={plan.recommended}
					style:--i={index + 3}
				>
					<div class="pm-prc-head">
						<h2>{plan.name}</h2>
						{#if plan.recommended}<span class="pm-prc-badge">{t.plans.recommended}</span>{/if}
					</div>
					{#if plan.id === 'free'}
						<div class="pm-prc-price"><b>{usd(0)}</b></div>
						<p class="pm-prc-sub">{say(t.plans.freeSub)}</p>
					{:else}
						{@const price = usd(planMonthly(plan.id, channels, cycle))}
						<div class="pm-prc-price">
							{#key price}<b class:pm-prc-tick={touched}>{price}</b>{/key}<span
								>{t.plans.perMonth}</span
							>
						</div>
						<p class="pm-prc-sub">
							{channelWord(channels)} ·
							{cycle === 'yearly'
								? fill(t.plans.billedYearly, { total: usd(planTotal(plan.id, channels, cycle)) })
								: t.plans.billedMonthly}
						</p>
					{/if}
					<p class="pm-prc-best">{plan.tagline}</p>
					<a
						class="pm-btn pm-prc-cta"
						class:pm-btn--primary={plan.recommended}
						href={signupUrl}
						aria-label={fill(t.plans.ctaLabel, { cta: plan.cta, plan: plan.name })}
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
		<p class="pm-prc-note">{say(t.plans.note)}</p>
	</section>

	<section class="pm-section pm-section--tight" aria-labelledby="pm-vol-title">
		<div class="pm-wrap pm-vol">
			<div class="pm-vol-copy" use:reveal>
				<h2 id="pm-vol-title">{t.volume.title}</h2>
				<p>{say(t.volume.text)}</p>
			</div>
			<table class="pm-vol-table" use:reveal={{ delay: 120 }}>
				<thead>
					<tr>
						<th scope="col">{t.volume.channels}</th>
						{#each cards as plan (plan.id)}
							{#if plan.id !== 'free'}<th scope="col">{plan.name}</th>{/if}
						{/each}
					</tr>
				</thead>
				<tbody>
					{#each volumeBands as band (band.label)}
						<tr>
							<th scope="row">{band.label}</th>
							<td>{fill(t.volume.each, { price: usd(band.essentials) })}</td>
							<td>{fill(t.volume.each, { price: usd(band.team) })}</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	</section>

	<section class="pm-section" aria-labelledby="pm-cmp-title">
		<div class="pm-wrap">
			<h2 id="pm-cmp-title" class="pm-cmp-title" use:reveal>{t.compare.title}</h2>
			<p class="pm-cmp-lede" use:reveal={{ delay: 80 }}>{t.compare.lede}</p>
			<!-- The table scrolls sideways on phones; keyboard users need to focus it to scroll. -->
			<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
			<div
				class="pm-cmp-scroll"
				role="region"
				aria-labelledby="pm-cmp-title"
				tabindex="0"
				use:reveal={{ delay: 140 }}
			>
				<table class="pm-cmp">
					<thead>
						<tr>
							<th scope="col"><span class="pm-sr">{t.compare.feature}</span></th>
							{#each cards as plan (plan.id)}
								<th scope="col" class:pm-cmp-pop={plan.recommended}>
									<span class="pm-cmp-plan">{plan.name}</span>
									<span class="pm-cmp-price"
										>{plan.id === 'free'
											? usd(0)
											: fill(t.compare.from, {
													price: usd(planMonthly(plan.id, 1, cycle))
												})}</span
									>
								</th>
							{/each}
						</tr>
					</thead>
					<tbody>
						{#each compare as section (section.group)}
							<tr class="pm-cmp-group" use:reveal={{ kind: 'fade' }}>
								<th scope="rowgroup" colspan={cards.length + 1}>{section.group}</th>
							</tr>
							{#each section.rows as row, rowIndex (row.name)}
								<tr use:reveal={{ kind: 'fade', delay: Math.min(rowIndex + 1, 6) * 45 }}>
									<th scope="row">{row.name}</th>
									{#each row.values as value, index (index)}
										<td class:pm-cmp-pop={cards[index]?.recommended}>
											{#if value === true}
												<Check aria-label={t.compare.included} strokeWidth={2.4} />
											{:else if value === false}
												<span class="pm-cmp-no" aria-label={t.compare.notIncluded}>–</span>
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
			<Faq items={faqs} id="pm-pfaq-title" title={t.faq.title} />
			<p class="pm-prc-refund" use:reveal>
				<a class="pm-link" href={localize('/refunds')}>{t.refund}</a>
			</p>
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
		text-wrap: balance;
	}
	.pm-prh p {
		max-width: 640px;
		margin: 22px auto 0;
		color: var(--pm-muted);
		font-size: 18px;
		text-wrap: pretty;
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
	/* On a full page load the underline is drawn under its words. */
	:global(html.landing) .pm-prh-ring :global(.pm-prh-line) {
		animation: pm-prh-draw 0.7s var(--pm-ease) 0.5s both;
	}
	@keyframes pm-prh-draw {
		from {
			clip-path: inset(0 100% 0 0);
		}
		to {
			clip-path: inset(0 0 0 0);
		}
	}
	.pm-prh :global(.pm-prh-spark) {
		position: absolute;
		width: 56px;
		height: 56px;
		pointer-events: none;
		animation: pm-float 7s ease-in-out infinite alternate;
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
		animation-duration: 9s;
		animation-delay: -3s;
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
		height: 54px;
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
			background 0.2s,
			color 0.2s,
			transform 0.15s var(--pm-ease);
	}
	.pm-prt button:hover:not(:disabled) {
		color: var(--pm-fg);
	}
	.pm-prt button:active:not(:disabled) {
		transform: scale(0.94);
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
		width: 44px;
		background: rgb(255 255 255 / 0.06);
		color: var(--pm-fg);
	}
	.pm-prt-step button:hover:not(:disabled) {
		background: rgb(255 255 255 / 0.12);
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
	/* Choosing yearly makes its saving pop. */
	.pm-prt[data-touched] .pm-prt-cycle button[aria-pressed='true'] em {
		animation: pm-pop 0.4s var(--pm-spring) both;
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
		position: relative;
		border-color: transparent;
		background: linear-gradient(170deg, #7c3aed 0%, #612bd3 45%, #3b0f8f 100%);
		box-shadow: 0 30px 70px -32px rgb(124 58 237 / 0.75);
	}
	/* The recommended plan's glow breathes slowly: a second shadow fading in and out. */
	.pm-prc--pop::after {
		content: '';
		position: absolute;
		inset: 0;
		border-radius: inherit;
		box-shadow: 0 34px 90px -26px rgb(167 85 247 / 0.9);
		opacity: 0;
		pointer-events: none;
		animation: pm-prc-glow 6s ease-in-out infinite alternate;
	}
	@keyframes pm-prc-glow {
		to {
			opacity: 1;
		}
	}
	@media (hover: hover) {
		.pm-prc:hover {
			border-color: var(--pm-line-strong);
		}
		.pm-prc--pop:hover {
			border-color: transparent;
			box-shadow: 0 34px 76px -30px rgb(124 58 237 / 0.9);
		}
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
		font-variant-numeric: tabular-nums;
	}
	/* A changed price slides up into place. */
	.pm-prc-tick {
		animation: pm-prc-tick 0.32s var(--pm-ease) both;
	}
	@keyframes pm-prc-tick {
		from {
			opacity: 0;
			transform: translate3d(0, 10px, 0);
		}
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
		text-wrap: balance;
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
		text-wrap: balance;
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
		text-wrap: balance;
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
	.pm-cmp tbody tr:not(.pm-cmp-group) > * {
		transition: background-color 0.15s;
	}
	@media (hover: hover) {
		.pm-cmp tbody tr:not(.pm-cmp-group):hover > :not(.pm-cmp-pop) {
			background: rgb(255 255 255 / 0.035);
		}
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
