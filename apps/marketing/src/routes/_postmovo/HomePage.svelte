<script lang="ts">
	import ArrowRight from '@lucide/svelte/icons/arrow-right';
	import Check from '@lucide/svelte/icons/check';
	import Clock from '@lucide/svelte/icons/clock';
	import Eye from '@lucide/svelte/icons/eye';
	import Film from '@lucide/svelte/icons/film';
	import Github from '@lucide/svelte/icons/github';
	import Image from '@lucide/svelte/icons/image';
	import Sparkles from '@lucide/svelte/icons/sparkles';
	import TriangleAlert from '@lucide/svelte/icons/triangle-alert';
	import Faq from './Faq.svelte';
	import PlatformTile from './PlatformTile.svelte';
	import ProductShot from './ProductShot.svelte';
	import {
		channels,
		pricePerChannel,
		signupUrl,
		sourceUrl,
		trialChannels,
		trialDays
	} from './site';

	const accounts = [
		{
			initials: 'LG',
			color: '#0E9F8E',
			platform: 'youtube',
			name: 'Littlejoy Games',
			handle: 'YouTube channel · @littlejoygames',
			ok: true
		},
		{
			initials: 'LK',
			color: '#F59E0B',
			platform: 'youtube',
			name: 'Littlejoy Kids',
			handle: 'YouTube channel · @littlejoykids',
			ok: true
		},
		{
			initials: 'DV',
			color: '#6366F1',
			platform: 'youtube',
			name: 'Dev Diaries',
			handle: 'YouTube channel · @devdiaries',
			ok: false
		},
		{
			initials: 'LJ',
			color: '#E0A100',
			platform: 'tiktok',
			name: 'littlejoy_games',
			handle: 'TikTok account',
			ok: true
		},
		{
			initials: 'LJ',
			color: '#2563EB',
			platform: 'facebook',
			name: 'Littlejoy Games',
			handle: 'Facebook Page',
			ok: true
		}
	];
	const timeline = [
		{
			time: 'Mon 9:00',
			platform: 'youtube',
			title: 'Level 40 walkthrough',
			channel: 'Littlejoy Games',
			status: 'published'
		},
		{
			time: 'Mon 9:00',
			platform: 'tiktok',
			title: 'Level 40 in 30 seconds',
			channel: 'littlejoy_games',
			status: 'published'
		},
		{
			time: 'Mon 9:05',
			platform: 'instagram',
			title: 'Level 40 reel',
			channel: 'littlejoygames',
			status: 'failed'
		},
		{
			time: 'Tue 12:30',
			platform: 'youtube',
			title: 'Devlog #12',
			channel: 'Littlejoy Games',
			status: 'scheduled'
		}
	] as const;
	const bars = [35, 48, 40, 62, 55, 70, 66, 82, 74, 90, 86, 100];
	const steps = [
		{
			title: 'Connect your channels',
			text: 'Sign in to each network on its own page. We never see your passwords.'
		},
		{
			title: 'Write and schedule',
			text: 'Upload once, adjust each channel’s version, then pick a time or add it to the queue.'
		},
		{
			title: 'Track the results',
			text: 'Every post shows its status and live link. Fix and retry anything that failed.'
		}
	];
	const faqs = [
		{
			question: 'What counts as a channel?',
			answer:
				'One YouTube channel, TikTok account, Instagram account, Facebook Page and so on. Three YouTube channels are three channels, even under one Google account.'
		},
		{
			question: 'Do I need my own developer apps or API keys for each network?',
			answer:
				'No. You sign in to each network through PostMovo. Our apps are reviewed by the networks, so there is nothing to set up.'
		},
		{
			question: 'Which networks can I post to today?',
			answer:
				'The pricing page lists every network and whether you can connect it yet. Each network has to approve our app first, and we open them as approvals arrive. You can ask for one we don’t support.'
		},
		{
			question: 'Will PostMovo post anything without me?',
			answer:
				'Only what you scheduled. Your AI assistant can draft and schedule through MCP, but it uses your channels and permissions, and you can see every post it made.'
		},
		{
			question: 'What happens when my trial ends?',
			answer:
				'Choose how many channels to keep and pay for those. If you don’t, your scheduled posts pause; nothing is deleted.'
		},
		{
			question: 'Can I cancel any time?',
			answer: 'Yes, from Settings. You keep access until the end of the period you paid for.'
		}
	];
	const curl = [
		['c', '# Schedule a video to two channels\n'],
		['', 'curl https://app.postmovo.com/api/v1/publications \\\n  -H '],
		['s', '"Authorization: Bearer $POSTMOVO_KEY"'],
		['', ' \\\n  -d '],
		[
			's',
			`'{"text": "Devlog #12", "media": ["med_8f2…"],\n       "accounts": ["acc_yt_…", "acc_tt_…"],\n       "scheduled_at": "2026-12-22T12:30:00Z"}'`
		]
	] as const;
</script>

<div class="pm-site">
	<section class="pm-hero">
		<div class="pm-wrap">
			<span class="pm-eyebrow"
				><Sparkles aria-hidden="true" />Now with MCP for Claude, ChatGPT and Cursor</span
			>
			<h1>Every channel, <em>one queue.</em></h1>
			<p class="pm-hero-lead">
				Schedule videos and posts to YouTube, TikTok, Instagram, Facebook and more. Give each
				channel its own caption, then see exactly what went out and when.
			</p>
			<div class="pm-hero-ctas">
				<a class="pm-btn pm-btn--primary pm-btn--lg" href={signupUrl}
					>Start your free trial<ArrowRight aria-hidden="true" /></a
				>
				<a class="pm-btn pm-btn--lg" href="/pricing">See pricing</a>
			</div>
			<p class="pm-hero-fine">
				{trialDays} days free · up to {trialChannels} channels · cancel any time
			</p>
			<ProductShot />
		</div>
	</section>

	<section id="channels" class="pm-logos" aria-labelledby="pm-channels-title">
		<div class="pm-wrap">
			<h2 id="pm-channels-title">Post to the channels your audience uses</h2>
			<ul>
				{#each channels as channel (channel.slug)}
					<li><PlatformTile platform={channel.slug} />{channel.name}</li>
				{/each}
			</ul>
		</div>
	</section>

	<section id="features" class="pm-section" aria-labelledby="pm-features-title">
		<div class="pm-wrap">
			<div class="pm-section-head">
				<span class="pm-kicker">Features</span>
				<h2 id="pm-features-title">Everything you need to post everywhere, nothing you don’t.</h2>
			</div>

			<div class="pm-feat">
				<div>
					<span class="pm-kicker">Many accounts</span>
					<h3>Three YouTube channels? Two TikToks? No mix-ups.</h3>
					<p>
						Connect as many accounts per network as you run. Every one shows its real name, picture
						and network, so a post never goes to the wrong place.
					</p>
					<ul class="pm-checks">
						<li><Check aria-hidden="true" />Each channel gets its own queue and posting times</li>
						<li><Check aria-hidden="true" />See every account’s real name, picture and network</li>
						<li><Check aria-hidden="true" />Expired access is flagged before a post fails</li>
					</ul>
				</div>
				<div class="pm-panel" aria-hidden="true">
					<div class="pm-panel-label">Your channels</div>
					{#each accounts as account (account.handle)}
						<div class="pm-acct">
							<span class="pm-avatar">
								<span style:background={account.color}>{account.initials}</span>
								<PlatformTile platform={account.platform} size={15} />
							</span>
							<div class="pm-acct-who"><b>{account.name}</b><small>{account.handle}</small></div>
							{#if account.ok}
								<span class="pm-chip pm-chip--ok">Connected</span>
							{:else}
								<span class="pm-chip pm-chip--error"><TriangleAlert />Reconnect</span>
							{/if}
						</div>
					{/each}
				</div>
			</div>

			<div class="pm-feat pm-feat--reverse">
				<div>
					<span class="pm-kicker">Write once, adjust per channel</span>
					<h3>One post, the right version for every channel.</h3>
					<p>
						Start with one idea and one video. Then give YouTube a title and tags, TikTok a short
						hook and Instagram its hashtags, each checked against that network’s limits.
					</p>
					<ul class="pm-checks">
						<li><Check aria-hidden="true" />Titles, captions, privacy and covers per channel</li>
						<li><Check aria-hidden="true" />Live previews that look like the real post</li>
						<li>
							<Check aria-hidden="true" />Different media or times for each channel when you need
							them
						</li>
					</ul>
				</div>
				<div class="pm-panel" aria-hidden="true">
					<div class="pm-tabs">
						<span>All</span>
						<span data-on><PlatformTile platform="youtube" size={16} />Littlejoy Games</span>
						<span><PlatformTile platform="tiktok" size={16} />littlejoy_games</span>
						<span><PlatformTile platform="instagram" size={16} />littlejoygames</span>
					</div>
					<div class="pm-field">
						<small>Title <span>41 / 100</span></small>Level 40 is finally beatable — here’s how
					</div>
					<div class="pm-field">
						<small>Description</small>The trick is to sort the blue birds first. Full walkthrough of
						the hardest level so far…
					</div>
					<div class="pm-opts">
						<span><Eye />Public</span><span><Film />Short</span><span><Image />Custom cover</span
						><span><Clock />Thu 9:00 AM</span>
					</div>
				</div>
			</div>

			<div class="pm-feat">
				<div>
					<span class="pm-kicker">Calendar and queue</span>
					<h3>Know what went out, what’s next and what needs you.</h3>
					<p>
						Plan on a calendar, fill posting slots from a queue, and follow every post to its
						result: published with a link, waiting, or failed with the reason and a retry.
					</p>
					<ul class="pm-checks">
						<li><Check aria-hidden="true" />Day, week and month calendar, or a simple list</li>
						<li><Check aria-hidden="true" />Pause a channel’s queue without losing posts</li>
						<li><Check aria-hidden="true" />Email alerts when something needs your attention</li>
					</ul>
				</div>
				<div class="pm-panel pm-timeline" aria-hidden="true">
					{#each timeline as item (item.title)}
						<div class="pm-tl-row">
							<span class="pm-tl-time">{item.time}</span>
							<div class="pm-tl-text">
								<PlatformTile platform={item.platform} />
								<div><b>{item.title}</b><small>{item.channel}</small></div>
							</div>
							{#if item.status === 'published'}
								<span class="pm-chip pm-chip--ok"><Check />Published</span>
							{:else if item.status === 'failed'}
								<span class="pm-chip pm-chip--error"><TriangleAlert />Failed · video too long</span>
							{:else}
								<span class="pm-chip pm-chip--scheduled"><Clock />Scheduled</span>
							{/if}
						</div>
					{/each}
				</div>
			</div>

			<div class="pm-feat pm-feat--reverse">
				<div>
					<span class="pm-kicker">API and MCP</span>
					<h3>Let your AI assistant and your code do the posting.</h3>
					<p>
						Connect PostMovo to Claude, ChatGPT or Cursor and ask it to draft and schedule posts. Or
						call the REST API and get webhooks when posts publish. Same channels, same rules, same
						results.
					</p>
					<ul class="pm-checks">
						<li><Check aria-hidden="true" />MCP server with sign-in, no keys to paste</li>
						<li><Check aria-hidden="true" />REST API, SDK and n8n node</li>
						<li><Check aria-hidden="true" />Signed webhooks for published and failed posts</li>
					</ul>
				</div>
				<div>
					<div class="pm-ais" aria-label="Works with">
						<span>Claude</span><span>ChatGPT</span><span>Cursor</span><span>VS Code</span><span
							>n8n</span
						>
					</div>
					<pre class="pm-code"><code
							>{#each curl as [kind, text], index (index)}{#if kind === 'c'}<span class="c"
										>{text}</span
									>{:else if kind === 's'}<span class="s">{text}</span
									>{:else}{text}{/if}{/each}</code
						></pre>
				</div>
			</div>

			<div class="pm-feat">
				<div>
					<span class="pm-kicker">Insights</span>
					<h3>See what worked, and share it.</h3>
					<p>
						Views, likes and followers for every channel in one place. Find your best posts and
						export a clean report as PDF or a spreadsheet.
					</p>
					<ul class="pm-checks">
						<li><Check aria-hidden="true" />All channels together or one at a time</li>
						<li><Check aria-hidden="true" />Best time to post, from your own results</li>
						<li><Check aria-hidden="true" />Reports with your logo</li>
					</ul>
				</div>
				<div class="pm-panel" aria-hidden="true">
					<div class="pm-kpis">
						<div><small>Views</small><b>184.2K</b><em>+23%</em></div>
						<div><small>Engagement</small><b>9.4K</b><em>+11%</em></div>
						<div><small>Followers</small><b>+1,208</b><em>+6%</em></div>
					</div>
					<div class="pm-bars">
						{#each bars as height, index (index)}<i style:height="{height}%"></i>{/each}
					</div>
				</div>
			</div>
		</div>
	</section>

	<section class="pm-section pm-section--alt" aria-labelledby="pm-steps-title">
		<div class="pm-wrap">
			<div class="pm-section-head"><h2 id="pm-steps-title">Up and running in minutes</h2></div>
			<ol class="pm-steps">
				{#each steps as step, index (step.title)}
					<li>
						<span class="pm-step-num">{index + 1}</span>
						<h3>{step.title}</h3>
						<p>{step.text}</p>
					</li>
				{/each}
			</ol>
		</div>
	</section>

	<section class="pm-section" aria-labelledby="pm-pricing-title">
		<div class="pm-wrap">
			<div class="pm-section-head">
				<span class="pm-kicker">Pricing</span>
				<h2 id="pm-pricing-title">Pay per channel. That’s it.</h2>
				<p>Every feature on every plan. No per-post fees, no seat fees.</p>
			</div>
			<div class="pm-price-card">
				<div class="pm-price-top">
					<div>
						<b>PostMovo</b>
						<div class="pm-price"><b>${pricePerChannel}</b><span>per channel / month</span></div>
					</div>
					<a class="pm-btn pm-btn--primary pm-btn--lg" href={signupUrl}>Start free trial</a>
				</div>
				<ul class="pm-checks pm-checks--ok pm-incl">
					<li><Check aria-hidden="true" />Unlimited scheduled posts</li>
					<li><Check aria-hidden="true" />Calendar, queue and drafts</li>
					<li><Check aria-hidden="true" />Per-channel captions and media</li>
					<li><Check aria-hidden="true" />Insights and reports</li>
					<li><Check aria-hidden="true" />REST API, MCP and webhooks</li>
					<li><Check aria-hidden="true" />Team members and approvals</li>
				</ul>
				<a class="pm-link pm-price-more" href="/pricing">Compare details on the pricing page →</a>
			</div>
		</div>
	</section>

	<section class="pm-section pm-section--alt pm-oss-section">
		<div class="pm-wrap">
			<div class="pm-oss">
				<span class="pm-oss-icon"><Github aria-hidden="true" /></span>
				<div>
					<h2>Open source, so you can check our work.</h2>
					<p>
						PostMovo’s code is public under the AGPL. Read how your posts are handled, or run your
						own copy.
					</p>
				</div>
				<a class="pm-btn" href={sourceUrl}><Github aria-hidden="true" />View the source</a>
			</div>
		</div>
	</section>

	<section class="pm-section" aria-labelledby="pm-faq-title">
		<div class="pm-wrap">
			<div class="pm-section-head"><h2 id="pm-faq-title">Questions</h2></div>
			<Faq items={faqs} open={2} />
		</div>
	</section>

	<div class="pm-wrap">
		<div class="pm-cta">
			<h2>Your next post, on every channel.</h2>
			<p>Try PostMovo free for {trialDays} days.</p>
			<a class="pm-btn pm-btn--lg" href={signupUrl}
				>Start free trial<ArrowRight aria-hidden="true" /></a
			>
		</div>
	</div>
</div>

<style>
	.pm-hero {
		padding: 72px 0 40px;
		text-align: center;
		background: radial-gradient(
			1000px 420px at 50% -80px,
			color-mix(in oklab, var(--pm-brand) 13%, var(--pm-bg)) 0%,
			transparent 70%
		);
	}
	.pm-hero h1 {
		font-size: 62px;
		line-height: 1.04;
		font-weight: 700;
		max-width: 860px;
		margin: 22px auto 0;
	}
	.pm-hero h1 em {
		font-style: normal;
		color: var(--pm-brand);
	}
	.pm-hero-lead {
		font-size: 19px;
		color: var(--pm-muted);
		max-width: 660px;
		margin: 22px auto 0;
	}
	.pm-hero-ctas {
		display: flex;
		gap: 12px;
		justify-content: center;
		margin-top: 32px;
		flex-wrap: wrap;
	}
	.pm-hero-fine {
		font-size: 13.5px;
		color: var(--pm-muted);
		margin: 14px 0 0;
	}
	.pm-logos {
		padding: 48px 0 16px;
		text-align: center;
		scroll-margin-top: 72px;
	}
	.pm-logos h2 {
		font-size: 14px;
		font-weight: 500;
		color: var(--pm-muted);
		letter-spacing: 0;
		margin-bottom: 18px;
	}
	.pm-logos ul {
		list-style: none;
		padding: 0;
		margin: 0;
		display: flex;
		justify-content: center;
		gap: 14px 24px;
		flex-wrap: wrap;
	}
	.pm-logos li {
		display: flex;
		align-items: center;
		gap: 8px;
		font-weight: 600;
	}
	#features {
		scroll-margin-top: 40px;
	}
	.pm-feat {
		display: grid;
		grid-template-columns: 1fr 1.1fr;
		gap: 56px;
		align-items: center;
		margin-bottom: 88px;
	}
	.pm-feat:last-child {
		margin-bottom: 0;
	}
	.pm-feat > * {
		min-width: 0;
	}
	.pm-feat--reverse > :first-child {
		order: 2;
	}
	.pm-feat h3 {
		font-size: 32px;
		line-height: 1.15;
		margin-top: 12px;
	}
	.pm-feat p {
		font-size: 17px;
		color: var(--pm-muted);
		margin: 14px 0 0;
	}
	.pm-panel-label {
		font-size: 12px;
		color: var(--pm-muted);
		font-weight: 600;
		text-transform: uppercase;
		letter-spacing: 0.04em;
		margin-bottom: 6px;
	}
	.pm-acct {
		display: flex;
		align-items: center;
		gap: 12px;
		padding: 10px 4px;
		border-bottom: 1px solid var(--pm-line);
		font-size: 14px;
	}
	.pm-acct:last-child {
		border-bottom: 0;
	}
	.pm-acct-who {
		flex: 1;
		min-width: 0;
	}
	.pm-acct-who b,
	.pm-acct-who small {
		display: block;
	}
	.pm-acct-who small {
		color: var(--pm-muted);
		font-size: 12.5px;
	}
	.pm-avatar {
		position: relative;
		width: 34px;
		height: 34px;
		flex: none;
	}
	.pm-avatar > span:first-child {
		width: 34px;
		height: 34px;
		border-radius: 50%;
		display: grid;
		place-items: center;
		font-size: 11px;
		font-weight: 700;
		color: #fff;
	}
	.pm-avatar :global(.pm-tile) {
		position: absolute;
		inset-inline-end: -3px;
		bottom: -3px;
		outline: 2px solid var(--pm-card);
	}
	.pm-tabs {
		display: flex;
		gap: 4px;
		border-bottom: 1px solid var(--pm-line);
		margin-bottom: 14px;
		flex-wrap: wrap;
		font-size: 13px;
	}
	.pm-tabs span {
		display: flex;
		align-items: center;
		gap: 7px;
		padding: 8px 10px;
		color: var(--pm-muted);
		border-bottom: 2px solid transparent;
	}
	.pm-tabs span[data-on] {
		color: var(--pm-fg);
		border-bottom-color: var(--pm-brand);
		font-weight: 600;
	}
	.pm-field {
		border: 1px solid var(--pm-line);
		border-radius: 10px;
		padding: 10px 12px;
		font-size: 13.5px;
		margin-top: 10px;
	}
	.pm-field small {
		display: flex;
		justify-content: space-between;
		font-size: 11.5px;
		color: var(--pm-muted);
		margin-bottom: 3px;
		font-weight: 600;
	}
	.pm-opts {
		display: flex;
		gap: 8px;
		margin-top: 10px;
		flex-wrap: wrap;
	}
	.pm-opts span {
		font-size: 12.5px;
		border: 1px solid var(--pm-line);
		border-radius: 999px;
		padding: 4px 10px;
		display: inline-flex;
		gap: 6px;
		align-items: center;
	}
	.pm-opts :global(svg) {
		width: 14px;
		height: 14px;
	}
	.pm-timeline {
		padding: 4px 16px 16px;
	}
	.pm-tl-row {
		display: grid;
		grid-template-columns: 74px 1fr auto;
		gap: 12px;
		align-items: center;
		border: 1px solid var(--pm-line);
		border-radius: 12px;
		padding: 12px 14px;
		margin-top: 12px;
		font-size: 13.5px;
	}
	.pm-tl-time {
		font-weight: 600;
		font-size: 13px;
	}
	.pm-tl-text {
		display: flex;
		gap: 12px;
		align-items: center;
		min-width: 0;
	}
	.pm-tl-text b,
	.pm-tl-text small {
		display: block;
	}
	.pm-tl-text small {
		color: var(--pm-muted);
		font-size: 12px;
	}
	.pm-ais {
		display: flex;
		gap: 8px;
		margin-bottom: 12px;
		flex-wrap: wrap;
	}
	.pm-ais span {
		font-size: 12.5px;
		font-weight: 600;
		background: var(--pm-card);
		border: 1px solid var(--pm-line);
		border-radius: 999px;
		padding: 5px 11px;
	}
	.pm-code {
		background: #0f1726;
		color: #d6e2ff;
		border-radius: 14px;
		padding: 18px 20px;
		font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
		font-size: 13px;
		line-height: 1.7;
		overflow-x: auto;
		margin: 0;
	}
	.pm-code :global(.s) {
		color: #a7e3b8;
	}
	.pm-code :global(.c) {
		color: #8b98b4;
	}
	.pm-kpis {
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		gap: 10px;
	}
	.pm-kpis div {
		border: 1px solid var(--pm-line);
		border-radius: 10px;
		padding: 10px 12px;
	}
	.pm-kpis small {
		color: var(--pm-muted);
		font-size: 12px;
	}
	.pm-kpis b {
		display: block;
		font-size: 20px;
	}
	.pm-kpis em {
		font-style: normal;
		color: var(--pm-ok);
		font-size: 12px;
		font-weight: 600;
	}
	.pm-bars {
		display: flex;
		align-items: flex-end;
		gap: 8px;
		height: 120px;
		margin-top: 14px;
	}
	.pm-bars i {
		flex: 1;
		background: var(--pm-brand);
		opacity: 0.85;
		border-radius: 4px 4px 0 0;
	}
	.pm-steps {
		list-style: none;
		padding: 0;
		margin: 0;
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		gap: 20px;
	}
	.pm-steps li {
		background: var(--pm-card);
		border: 1px solid var(--pm-line);
		border-radius: 16px;
		padding: 26px;
	}
	.pm-step-num {
		width: 34px;
		height: 34px;
		border-radius: 10px;
		background: var(--pm-soft);
		color: var(--pm-soft-ink);
		font-weight: 700;
		display: grid;
		place-items: center;
	}
	.pm-steps h3 {
		font-size: 19px;
		margin-top: 16px;
	}
	.pm-steps p {
		color: var(--pm-muted);
		margin: 8px 0 0;
	}
	.pm-price-card {
		max-width: 760px;
		margin: 0 auto;
		border: 1px solid var(--pm-line);
		border-radius: 20px;
		background: var(--pm-card);
		padding: 34px;
		box-shadow: var(--pm-shadow);
	}
	.pm-price-top {
		display: flex;
		gap: 20px;
		align-items: flex-end;
		flex-wrap: wrap;
		justify-content: space-between;
	}
	.pm-price-top > div > b {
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
	.pm-incl {
		grid-template-columns: 1fr 1fr;
		gap: 10px 24px;
		margin-top: 24px;
	}
	.pm-price-more {
		display: inline-block;
		margin-top: 20px;
		font-size: 14px;
	}
	.pm-oss-section {
		padding: 64px 0;
	}
	.pm-oss {
		display: flex;
		gap: 28px;
		align-items: center;
		border: 1px solid var(--pm-line);
		border-radius: 20px;
		padding: 34px 38px;
		background: var(--pm-card);
	}
	.pm-oss > div {
		flex: 1;
	}
	.pm-oss-icon {
		width: 56px;
		height: 56px;
		border-radius: 14px;
		background: var(--pm-fg);
		color: var(--pm-bg);
		display: grid;
		place-items: center;
		flex: none;
	}
	.pm-oss-icon :global(svg) {
		width: 26px;
		height: 26px;
	}
	.pm-oss h2 {
		font-size: 24px;
	}
	.pm-oss p {
		margin: 6px 0 0;
		color: var(--pm-muted);
	}
	.pm-cta {
		background: linear-gradient(
			135deg,
			var(--pm-brand),
			color-mix(in oklab, var(--pm-brand) 75%, black)
		);
		color: #fff;
		border-radius: 24px;
		padding: 60px 40px;
		text-align: center;
	}
	.pm-cta h2 {
		font-size: 40px;
	}
	.pm-cta p {
		color: rgb(255 255 255 / 0.82);
		font-size: 18px;
		margin: 14px 0 0;
	}
	.pm-cta .pm-btn {
		margin-top: 28px;
		background: #fff;
		border-color: #fff;
		color: color-mix(in oklab, var(--pm-brand) 80%, black);
	}
	@media (max-width: 760px) {
		.pm-hero {
			padding: 44px 0 28px;
		}
		.pm-hero h1 {
			font-size: 40px;
		}
		.pm-hero-lead {
			font-size: 16.5px;
		}
		.pm-hero-ctas .pm-btn {
			width: 100%;
		}
		.pm-feat {
			grid-template-columns: 1fr;
			gap: 28px;
			margin-bottom: 56px;
		}
		.pm-feat--reverse > :first-child {
			order: 0;
		}
		.pm-feat h3 {
			font-size: 26px;
		}
		.pm-tl-row {
			grid-template-columns: 1fr;
			gap: 8px;
		}
		.pm-tl-row .pm-chip {
			justify-self: start;
		}
		.pm-tl-time {
			color: var(--pm-muted);
			font-size: 12px;
		}
		.pm-steps,
		.pm-incl {
			grid-template-columns: 1fr;
		}
		.pm-price-card {
			padding: 24px;
		}
		.pm-price b {
			font-size: 46px;
		}
		.pm-oss {
			flex-direction: column;
			align-items: flex-start;
			padding: 26px;
		}
		.pm-cta {
			padding: 40px 22px;
			border-radius: 18px;
		}
		.pm-cta h2 {
			font-size: 30px;
		}
	}
</style>
