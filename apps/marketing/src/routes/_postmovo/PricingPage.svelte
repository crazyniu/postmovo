<script lang="ts">
	import Check from '@lucide/svelte/icons/check';
	import ChevronsRight from '@lucide/svelte/icons/chevrons-right';
	import Doodle from './Doodle.svelte';
	import Faq, { type FaqItem } from './Faq.svelte';
	import { pricePerChannel, signupUrl, trialChannels, trialDays } from './site';

	// One plan priced per channel. The columns are examples of channel counts, not tiers:
	// every column carries the same features, and any other count works the same way.
	const columns = [
		{ channels: 2, best: 'Best for a creator with a couple of accounts' },
		{ channels: 5, best: 'Best for small businesses on several networks', popular: true },
		{ channels: 10, best: 'Best for growing teams and multiple brands' },
		{ channels: 25, best: 'Best for agencies running client accounts' }
	];

	const included = [
		'Unlimited scheduled posts',
		'Calendar, queue and drafts',
		'A version of each post per channel',
		'AI agents over MCP',
		'REST API, CLI, SDK and webhooks',
		'Ideas board, tags and templates',
		'Community inbox and saved replies',
		'Insights and PDF reports',
		'Team members and approvals',
		'Media library and free stock photos'
	];

	const compare = [
		{
			group: 'Publishing',
			rows: [
				'Unlimited posts',
				'Per-channel queues and posting slots',
				'Drag-and-drop calendar',
				'Drafts and approvals',
				'Delete a sent post from its network'
			]
		},
		{
			group: 'AI and automation',
			rows: [
				'MCP server for Claude, ChatGPT, Cursor and more',
				'REST API and TypeScript SDK',
				'CLI and n8n node',
				'Webhooks'
			]
		},
		{
			group: 'Engage and measure',
			rows: [
				'Community inbox',
				'Insights per post and channel',
				'PDF and Markdown reports',
				'Posting goal and streak'
			]
		},
		{ group: 'Team', rows: ['Unlimited team members', 'Roles for who publishes and who drafts'] }
	];

	const faqs: FaqItem[] = [
		{
			question: 'Is there a free trial?',
			answer: [
				`Yes. Every account starts with a ${trialDays}-day free trial with up to ${trialChannels} channels and every feature. After that, PostMovo is $${pricePerChannel} per channel per month.`
			]
		},
		{
			question: 'What counts as a channel?',
			answer: [
				'Each account you post to: a YouTube channel, a TikTok account, a Facebook Page. Three YouTube channels count as three.'
			]
		},
		{
			question: 'Can I add or remove channels later?',
			answer: [
				'Yes. Connect or disconnect channels whenever you like, and your bill follows the number of channels you have connected.'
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
		},
		{
			question: 'Are AI agents included?',
			answer: [
				'Yes. The MCP server, CLI and API are included at no extra cost, so Claude, ChatGPT or any agent can schedule for you.'
			]
		},
		{
			question: 'Are there limits on posts?',
			answer: [
				'No monthly post limit and no per-post fees. Networks have their own daily limits, which we show before you schedule.'
			]
		},
		{
			question: 'Can several people use one account?',
			answer: [
				'Yes. Invite your team to a workspace at no extra cost. Roles control who can publish and who only drafts.'
			]
		}
	];
</script>

<div class="pm-site pm-page">
	<section class="pm-prh">
		<Doodle kind="sparkle" class="pm-prh-spark pm-prh-spark--a" color="#d65cfb" />
		<Doodle kind="sparkle" class="pm-prh-spark pm-prh-spark--b" color="#a78bfa" />
		<div class="pm-wrap">
			<h1>
				<span class="pm-prh-keep"
					>PostMovo <span class="pm-prh-ring"
						>Pricing<Doodle kind="circle" class="pm-prh-circle" color="#d65cfb" /></span
					>:</span
				>
				${pricePerChannel} per channel
			</h1>
			<p>
				Every feature is included, and so are the MCP server, CLI and API, so Claude, ChatGPT or any
				agent can schedule for you. Start with a {trialDays}-day free trial.
			</p>
		</div>
	</section>

	<section class="pm-wrap" aria-label="Price examples">
		<div class="pm-prc-grid">
			{#each columns as column (column.channels)}
				<article class="pm-prc" class:pm-prc--pop={column.popular}>
					<div class="pm-prc-head">
						<h2>{column.channels} channels</h2>
						{#if column.popular}<span class="pm-prc-badge">Popular</span>{/if}
					</div>
					<div class="pm-prc-price">
						<b>${column.channels * pricePerChannel}</b><span>/month</span>
					</div>
					<p class="pm-prc-best">{column.best}</p>
					<a
						class="pm-btn pm-prc-cta"
						class:pm-btn--primary={column.popular}
						href={signupUrl}
						aria-label="Start for $0 with {column.channels} channels"
						>Start for $0<ChevronsRight aria-hidden="true" /></a
					>
					<ul class="pm-prc-list">
						{#each included as item (item)}
							<li><Check aria-hidden="true" strokeWidth={2.4} />{item}</li>
						{/each}
					</ul>
				</article>
			{/each}
		</div>
		<p class="pm-prc-note">
			Every column is the same plan at ${pricePerChannel} per channel per month, with every feature. Connect
			1, 7 or 40 channels and you pay for exactly that many.
		</p>
	</section>

	<section class="pm-section" aria-labelledby="pm-cmp-title">
		<div class="pm-wrap">
			<h2 id="pm-cmp-title" class="pm-cmp-title">Compare and explore what each plan includes</h2>
			<p class="pm-cmp-lede">
				Spoiler: the only difference is the number of channels. Nothing is locked behind a bigger
				bill.
			</p>
			<!-- The table scrolls sideways on phones; keyboard users need to focus it to scroll. -->
			<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
			<div class="pm-cmp-scroll" role="region" aria-labelledby="pm-cmp-title" tabindex="0">
				<table class="pm-cmp">
					<thead>
						<tr>
							<th scope="col"><span class="pm-sr">Feature</span></th>
							{#each columns as column (column.channels)}
								<th scope="col" class:pm-cmp-pop={column.popular}>
									<span class="pm-cmp-plan">{column.channels} channels</span>
									<span class="pm-cmp-price">${column.channels * pricePerChannel}/month</span>
								</th>
							{/each}
						</tr>
					</thead>
					<tbody>
						<tr>
							<th scope="row">Channels</th>
							{#each columns as column (column.channels)}
								<td class:pm-cmp-pop={column.popular}>{column.channels}</td>
							{/each}
						</tr>
						<tr>
							<th scope="row">Price per channel</th>
							{#each columns as column (column.channels)}
								<td class:pm-cmp-pop={column.popular}>${pricePerChannel}</td>
							{/each}
						</tr>
						{#each compare as section (section.group)}
							<tr class="pm-cmp-group">
								<th scope="rowgroup" colspan={columns.length + 1}>{section.group}</th>
							</tr>
							{#each section.rows as row (row)}
								<tr>
									<th scope="row">{row}</th>
									{#each columns as column (column.channels)}
										<td class:pm-cmp-pop={column.popular}
											><Check aria-label="Included" strokeWidth={2.4} /></td
										>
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
		padding-inline: 0.3em;
		margin-inline: -0.3em;
	}
	.pm-prh-keep {
		white-space: nowrap;
	}
	.pm-prh-ring :global(.pm-prh-circle) {
		position: absolute;
		inset: -22% -6%;
		width: 112%;
		height: 144%;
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

	.pm-prc-grid {
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		gap: 16px;
		align-items: stretch;
	}
	.pm-prc {
		display: flex;
		flex-direction: column;
		gap: 18px;
		padding: 28px 24px 30px;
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
	.pm-prc--pop .pm-prc-best {
		color: rgb(255 255 255 / 0.82);
	}
	.pm-prc-best {
		min-height: 3.2em;
		color: var(--pm-muted);
		font-size: 15px;
		line-height: 1.5;
	}
	.pm-prc-cta {
		width: 100%;
	}
	.pm-prc-list {
		display: grid;
		gap: 12px;
		margin: 6px 0 0;
		padding: 18px 0 0;
		border-block-start: 1px solid var(--pm-line);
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
		min-width: 720px;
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
	.pm-cmp td :global(svg) {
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

	@media (max-width: 1100px) {
		.pm-prc-grid {
			grid-template-columns: repeat(2, minmax(0, 1fr));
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
		.pm-prc-grid {
			grid-template-columns: 1fr;
		}
		.pm-prc-best {
			min-height: 0;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.pm-prc-cta {
			transition: none;
		}
	}
</style>
