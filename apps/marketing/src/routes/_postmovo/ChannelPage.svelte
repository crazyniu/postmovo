<script lang="ts">
	import ChevronsRight from '@lucide/svelte/icons/chevrons-right';
	import FileText from '@lucide/svelte/icons/file-text';
	import Lightbulb from '@lucide/svelte/icons/lightbulb';
	import MessageCircle from '@lucide/svelte/icons/message-circle';
	import Share2 from '@lucide/svelte/icons/share-2';
	import Star from '@lucide/svelte/icons/star';
	import Users from '@lucide/svelte/icons/users';
	import WandSparkles from '@lucide/svelte/icons/wand-sparkles';
	import AnalyticsMock from './AnalyticsMock.svelte';
	import CalendarMock from './CalendarMock.svelte';
	import ChannelTile from './ChannelTile.svelte';
	import ChatMock from './ChatMock.svelte';
	import CtaBand from './CtaBand.svelte';
	import Doodle from './Doodle.svelte';
	import Faq, { type FaqItem } from './Faq.svelte';
	import InboxMock from './InboxMock.svelte';
	import TeamMock from './TeamMock.svelte';
	import { avatars, media } from './art';
	import {
		channelList,
		channelName,
		pricePerChannel,
		signupUrl,
		trialDays,
		type PostmovoChannel
	} from './site';

	let { channel }: { channel: PostmovoChannel } = $props();
	const name = $derived(channelName(channel));
	const formats = $derived(channel.formats.toLowerCase());
	const crossTargets = $derived(
		channelList.filter((other) => other.slug !== channel.slug).slice(0, 4)
	);
	const crossNames = $derived(crossTargets.map((target) => channelName(target)).join(', '));

	// Four outline icons in different tints, like a sketchbook rather than app tiles.
	const cards = $derived([
		{
			icon: Lightbulb,
			tint: '#d65cfb',
			title: `Schedule ${name} posts in bulk`,
			text: `Queue a full month of ${formats} in minutes. Give ${name} its own posting slots and PostMovo keeps the channel active without reminders or last-minute scrambles.`
		},
		{
			icon: FileText,
			tint: '#a78bfa',
			title: `AI-powered ${name} content planner`,
			text: `Ask Claude, ChatGPT or Codex for a week of ${name} posts. They write captions in your voice and drop them onto your calendar as drafts, ready to review.`
		},
		channel.community
			? {
					icon: MessageCircle,
					tint: '#5b8cff',
					title: `Reply to every ${name} comment in one inbox`,
					text: `Stop hopping between tabs. Read and answer ${name} comments inside PostMovo, with saved replies and a filter for the ones that need you.`
				}
			: {
					icon: Share2,
					tint: '#5b8cff',
					title: `Post to ${name} and every other network`,
					text: `Write once and give ${name} and your other channels their own version of the same post, each with its own text, media and settings.`
				},
		channel.insights
			? {
					icon: Star,
					tint: '#60a5fa',
					title: `${name} analytics that actually help`,
					text: `See which ${name} posts drive views and engagement, compare them fairly and schedule more of what already works.`
				}
			: {
					icon: Users,
					tint: '#60a5fa',
					title: 'Built for teams',
					text: `Invite teammates and decide who publishes to ${name} and who drafts for approval.`
				}
	]);

	const faqs: FaqItem[] = $derived([
		{
			question: `How do I set up automatic posts on ${name} with PostMovo?`,
			answer: [
				`Connect your ${name} account under Channels, set its posting slots, then add posts to the ${name} queue. Each one takes the next open slot and PostMovo publishes it at that time.`
			]
		},
		{
			question: `How do I schedule multiple ${name} posts at once?`,
			answer: [
				`Add as many posts as you like to the ${name} queue, or drag drafts onto the calendar. You can also ask your AI agent to plan and schedule a whole week in one request.`
			]
		},
		{
			question: `What can I publish to ${name}?`,
			answer: [
				`${channel.formats}. The composer shows the settings ${name} supports and checks length and media limits before you schedule.`
			]
		},
		{
			question: `Is ${name} available today?`,
			answer: channel.live
				? [`Yes. You can connect ${name} today.`]
				: [
						`${name} opens to customers once ${name} approves our app. Start your trial now with YouTube, Discord or Telegram, and connect ${name} when it opens.`
					]
		},
		{
			question: `Is there a free ${name} scheduler?`,
			answer: [
				`Every account starts with a ${trialDays}-day free trial with every feature. After that it is $${pricePerChannel} per connected channel per month.`
			]
		},
		...(channel.insights
			? [
					{
						question: `What ${name} analytics does PostMovo show?`,
						answer: [
							`Views, engagement and follower changes for your ${name} channel and for each post, with best posting times and a report you can export.`
						]
					}
				]
			: []),
		{
			question: `Can I schedule ${name} posts from Claude or another AI assistant?`,
			answer: [
				`Yes. Connect your assistant to the PostMovo MCP server and ask it to draft or schedule ${name} posts. Everything appears on your calendar, where you can review it first.`
			]
		},
		{
			question: `Does PostMovo have a public API for ${name} scheduling?`,
			answer: [
				`Yes. The REST API, SDK and CLI create and schedule ${name} posts the same way the app does, and webhooks tell you when they publish.`
			]
		}
	]);
</script>

<div class="pm-site pm-page" style:--accent={channel.color}>
	<section class="pm-chero">
		<div class="pm-chero-deco pm-chero-deco--start" aria-hidden="true">
			<div class="pm-deco-cal">
				<div class="pm-deco-cal-head"><b>December 2026</b><span>›</span></div>
				<div class="pm-deco-cal-days">
					{#each ['Mo', 'Tu', 'We', 'Th', 'Fr', 'Sa', 'Su'] as day (day)}<i>{day}</i>{/each}
					{#each Array.from({ length: 28 }, (_, index) => index + 1) as day (day)}
						<span data-on={day === 16 ? '' : undefined}>{day}</span>
					{/each}
				</div>
			</div>
			<div class="pm-deco-face">
				<img src={avatars[2]} alt="" width="110" height="110" />
				<span><Users />8.3K</span>
			</div>
			<span class="pm-deco-wand"><WandSparkles /></span>
		</div>
		<div class="pm-chero-deco pm-chero-deco--end" aria-hidden="true">
			<div class="pm-deco-profile">
				<img src={avatars[4]} alt="" width="44" height="44" />
				<div><b>Mina Cho</b><i></i><i></i></div>
			</div>
			<img class="pm-deco-photo" src={media[1]} alt="" width="200" height="200" />
			<div class="pm-deco-slots">
				<b>Wed</b>
				{#each [{ t: '10:00 AM', a: 0, p: 'tiktok' }, { t: '3:00 PM', a: 3, p: channel.slug }] as slot (slot.t)}
					<span
						>{slot.t}<em
							><img src={avatars[slot.a]} alt="" width="30" height="30" /><ChannelTile
								platform={slot.p}
								size={14}
							/></em
						></span
					>
				{/each}
			</div>
		</div>
		<div class="pm-wrap pm-chero-inner">
			<span class="pm-chero-tag">
				<ChannelTile platform={channel.slug} size={28} />{name.toUpperCase()}
				<Doodle kind="underline" class="pm-chero-ud" color="#d65cfb" />
			</span>
			<h1>{name} post scheduler to schedule {name} {channel.formats}</h1>
			<p>
				Schedule {name}
				{formats} in bulk, let your AI agent draft them, and manage every comment from one dashboard.
				PostMovo pairs AI drafting with real analytics, so your {name} channel publishes at the right
				time, every time, without babysitting.
			</p>
			<a class="pm-btn pm-btn--primary" href={signupUrl}
				>Start for $0<ChevronsRight aria-hidden="true" /></a
			>
			{#if channel.live}
				<span class="pm-chip pm-chip--ok">Available now</span>
			{:else}
				<span class="pm-chip pm-chip--soon">Opens when {name} approves our app</span>
			{/if}
		</div>
	</section>

	<section class="pm-wrap pm-ccards" aria-label="{name} features">
		{#each cards as card (card.title)}
			<div class="pm-ccard">
				<card.icon aria-hidden="true" strokeWidth={1.4} color={card.tint} />
				<h2>{card.title}</h2>
				<p>{card.text}</p>
			</div>
		{/each}
	</section>

	<section class="pm-section" aria-labelledby="pm-cone-title">
		<div class="pm-wrap">
			<div class="pm-chead">
				<h2 id="pm-cone-title">
					Plan, schedule {name} posts, and grow engagement — all in one app
				</h2>
				<p>
					A {name} post scheduler should do more than post on time. PostMovo pairs your AI agent, a shared
					content calendar, a comment inbox and real numbers, so your whole {name} marketing workflow
					lives in one window instead of five.
				</p>
			</div>
			<div class="pm-rows">
				<div class="pm-row" data-tone="magenta">
					<div class="pm-row-stage"><CalendarMock focus={channel.slug} /></div>
					<div class="pm-row-copy">
						<h3>The all-in-one {name} marketing tool</h3>
						<p>
							Schedule {formats} on a week or month calendar, draft captions with AI, approve with teammates
							and handle comments, all from one window built for teams that actually ship.
						</p>
					</div>
				</div>
				<div class="pm-row pm-row--flip" data-tone="violet">
					<div class="pm-row-stage">
						<ChatMock
							compact
							agent="Claude"
							icon="claude"
							prompt="Plan next week's {name} posts about our spring menu and schedule them at the best open times."
							reply="I drafted five {name} posts and added them to your queue for Monday to Friday."
							cards={[
								{
									platform: channel.slug,
									name,
									text: 'Spring is here and so is our new menu 🌸',
									time: 'Mon, 9:00 AM',
									image: 0
								},
								{
									platform: channel.slug,
									name,
									text: 'Behind the scenes: our first sunrise shoot',
									time: 'Wed, 6:00 PM',
									image: 1
								}
							]}
						/>
					</div>
					<div class="pm-row-copy">
						<h3>Supercharge {name} content creation with AI</h3>
						<p>
							No more empty compose boxes. Connect Claude, ChatGPT or Codex over MCP and they write {name}
							captions in your tone and load them into your content calendar, ready to schedule or review.
						</p>
					</div>
				</div>
				<div class="pm-row" data-tone="blue">
					<div class="pm-row-stage">
						<div class="pm-cross pm-window" aria-hidden="true">
							<div class="pm-cross-src">
								<img src={media[3]} alt="" width="200" height="200" />
								<span><ChannelTile platform={channel.slug} size={20} />{name}</span>
							</div>
							<svg
								viewBox="0 0 120 200"
								fill="none"
								stroke="rgb(255 255 255 / .55)"
								stroke-width="2"
								stroke-dasharray="5 6"
								><path d="M0 100 C 60 100, 60 20, 120 20" /><path
									d="M0 100 C 60 100, 60 75, 120 75"
								/><path d="M0 100 C 60 100, 60 125, 120 125" /><path
									d="M0 100 C 60 100, 60 180, 120 180"
								/></svg
							>
							<div class="pm-cross-targets">
								{#each crossTargets as target (target.slug)}
									<span><ChannelTile platform={target.slug} size={22} />{channelName(target)}</span>
								{/each}
							</div>
						</div>
					</div>
					<div class="pm-row-copy">
						<h3>Cross-post {name} content to every network</h3>
						<p>
							Write one post and publish it to {name} and {crossNames} with a single click. Each network
							gets its own caption, media and settings.
						</p>
					</div>
				</div>
				<div class="pm-row pm-row--flip" data-tone="indigo">
					<div class="pm-row-stage"><TeamMock /></div>
					<div class="pm-row-copy">
						<h3>Team approvals without the spreadsheet</h3>
						<p>
							Invite editors, reviewers and clients. Decide who publishes to {name} and who drafts for
							approval, and stop chasing sign-off in chat threads.
						</p>
					</div>
				</div>
				<div class="pm-row" data-tone="purple">
					<div class="pm-row-stage">
						{#if channel.insights}
							<AnalyticsMock platform={channel.slug} />
						{:else}
							<InboxMock platform={channel.slug} />
						{/if}
					</div>
					<div class="pm-row-copy">
						{#if channel.insights}
							<h3>Know what works on {name}</h3>
							<p>
								See views and engagement per post, pinpoint your best posting times, and schedule
								more of what actually moves the needle.
							</p>
						{:else}
							<h3>Everything in one inbox</h3>
							<p>
								Keep {name} next to the channels where your audience talks back, and answer comments from
								one inbox.
							</p>
						{/if}
					</div>
				</div>
			</div>
		</div>
	</section>

	<CtaBand
		title="Take the hassle out of {name}"
		text="Draft a month of {name} posts in advance and schedule them to go live at the right time, leaving you more time for the things you love."
	/>

	<section class="pm-section pm-section--tight">
		<div class="pm-wrap">
			<Faq items={faqs} id="pm-cfaq-title" />
		</div>
	</section>
</div>

<style>
	/* Hero */
	.pm-chero {
		position: relative;
		overflow: hidden;
		padding: 64px 0 40px;
		text-align: center;
	}
	.pm-chero-inner {
		position: relative;
		z-index: 1;
		display: grid;
		justify-items: center;
		gap: 22px;
	}
	.pm-chero-tag {
		position: relative;
		display: inline-flex;
		align-items: center;
		gap: 10px;
		font-family: var(--pm-font-display);
		font-weight: 650;
		font-size: 20px;
		letter-spacing: 0.01em;
		padding-bottom: 8px;
	}
	:global(.pm-chero-ud) {
		position: absolute;
		inset-inline: 10%;
		bottom: -4px;
		width: 80%;
		height: 10px;
	}
	.pm-chero h1 {
		font-size: clamp(38px, 5.4vw, 68px);
		line-height: 1.04;
		max-width: 900px;
	}
	.pm-chero p {
		max-width: 640px;
		color: var(--pm-muted);
		font-size: 18px;
		line-height: 1.45;
	}
	.pm-chero-deco {
		position: absolute;
		top: 150px;
		width: 250px;
		height: 300px;
	}
	.pm-chero-deco--start {
		inset-inline-start: max(-40px, calc(50% - 760px));
	}
	.pm-chero-deco--end {
		inset-inline-end: max(-40px, calc(50% - 760px));
	}
	.pm-deco-cal {
		position: absolute;
		inset-inline-start: 0;
		top: 0;
		width: 210px;
		padding: 16px;
		border-radius: 20px;
		background: #1c1c1c;
		border: 1px solid var(--pm-line);
		rotate: -9deg;
		text-align: start;
		font-size: 11px;
	}
	.pm-deco-cal-head {
		display: flex;
		justify-content: space-between;
		font-size: 13px;
		margin-bottom: 10px;
	}
	.pm-deco-cal-days {
		display: grid;
		grid-template-columns: repeat(7, 1fr);
		gap: 6px 2px;
		text-align: center;
		color: #d4d4d4;
	}
	.pm-deco-cal-days i {
		font-style: normal;
		color: var(--pm-faint);
		font-size: 10px;
	}
	.pm-deco-cal-days span[data-on] {
		background: var(--pm-brand);
		color: #fff;
		border-radius: 50%;
	}
	.pm-deco-face {
		position: absolute;
		inset-inline-start: 100px;
		top: 150px;
		padding: 10px;
		border-radius: 26px;
		background: #1c1c1c;
		border: 1px solid var(--pm-line);
		rotate: -7deg;
	}
	.pm-deco-face img {
		display: block;
		width: 100px;
		height: 100px;
		border-radius: 50%;
		object-fit: cover;
	}
	.pm-deco-face span {
		position: absolute;
		inset-inline-start: 50%;
		bottom: -8px;
		translate: -50% 0;
		display: inline-flex;
		align-items: center;
		gap: 4px;
		padding: 3px 10px;
		border-radius: 999px;
		background: #2d6ff7;
		font-size: 13px;
		font-weight: 700;
		white-space: nowrap;
	}
	.pm-deco-face span :global(svg) {
		width: 14px;
		height: 14px;
	}
	.pm-deco-wand {
		position: absolute;
		inset-inline-start: 50px;
		top: 225px;
		display: grid;
		place-items: center;
		width: 44px;
		height: 44px;
		border-radius: 12px;
		background: #111;
		border: 1px solid var(--pm-line);
	}
	.pm-deco-wand :global(svg) {
		width: 20px;
		height: 20px;
	}
	.pm-deco-profile {
		position: absolute;
		inset-inline-end: 0;
		top: -10px;
		width: 190px;
		display: flex;
		gap: 10px;
		padding: 14px;
		border-radius: 20px;
		background: #1c1c1c;
		border: 1px solid var(--pm-line);
		rotate: 10deg;
		text-align: start;
	}
	.pm-deco-profile img {
		width: 40px;
		height: 40px;
		border-radius: 50%;
		object-fit: cover;
	}
	.pm-deco-profile div {
		display: grid;
		gap: 6px;
		flex: 1;
		font-size: 13px;
	}
	.pm-deco-profile i {
		height: 6px;
		border-radius: 4px;
		background: #333;
	}
	.pm-deco-photo {
		position: absolute;
		inset-inline-end: -10px;
		top: 80px;
		width: 150px;
		height: 150px;
		object-fit: cover;
		border-radius: 20px;
		border: 6px solid #1c1c1c;
		rotate: 8deg;
	}
	.pm-deco-slots {
		position: absolute;
		inset-inline-end: 80px;
		top: 130px;
		width: 160px;
		display: grid;
		gap: 6px;
		padding: 8px;
		border-radius: 14px;
		background: #1c1c1c;
		border: 1px solid var(--pm-line);
		rotate: -5deg;
		text-align: start;
	}
	.pm-deco-slots b {
		background: #4f46e5;
		border-radius: 8px;
		padding: 6px;
		text-align: center;
		font-weight: 500;
	}
	.pm-deco-slots span {
		display: flex;
		justify-content: space-between;
		align-items: center;
		padding: 6px 8px;
		border-radius: 8px;
		background: #262626;
		font-size: 12px;
	}
	.pm-deco-slots em {
		position: relative;
	}
	.pm-deco-slots em img {
		display: block;
		width: 26px;
		height: 26px;
		border-radius: 50%;
		object-fit: cover;
	}
	.pm-deco-slots em :global(.pm-tile) {
		position: absolute;
		inset-inline-end: -4px;
		bottom: -4px;
	}

	/* Feature cards */
	.pm-ccards {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 12px;
		padding-block: 40px 0;
	}
	.pm-ccard {
		display: grid;
		align-content: start;
		gap: 12px;
		padding: 32px 28px;
		border-radius: 20px;
		background: var(--pm-card);
		border: 1px solid var(--pm-line);
	}
	.pm-ccard :global(svg) {
		width: 52px;
		height: 52px;
		margin-bottom: 18px;
	}
	.pm-ccard h2 {
		font-size: clamp(22px, 2.1vw, 27px);
		line-height: 1.2;
		letter-spacing: -0.01em;
	}
	.pm-ccard p {
		color: var(--pm-muted);
		font-size: 16.5px;
		line-height: 1.45;
	}

	/* Section heading and rows */
	.pm-chead {
		text-align: center;
		max-width: 900px;
		margin: 0 auto 48px;
	}
	.pm-chead h2 {
		font-size: clamp(30px, 3.4vw, 42px);
	}
	.pm-chead p {
		max-width: 640px;
		margin: 26px auto 0;
		color: var(--pm-muted);
		font-size: 17px;
		line-height: 1.45;
	}
	.pm-rows {
		display: grid;
		gap: 12px;
	}
	.pm-row {
		display: grid;
		grid-template-columns: 1.15fr 1fr;
		align-items: center;
		gap: 48px;
		padding: 28px;
		border-radius: 28px;
		border: 1px solid rgb(255 255 255 / 0.12);
	}
	.pm-row[data-tone='magenta'] {
		background: linear-gradient(135deg, #3b0a5c 0%, #7e0f9a 55%, #b316bf 100%);
	}
	.pm-row[data-tone='violet'] {
		background: linear-gradient(135deg, #8b2ef0 0%, #6a1fd6 50%, #3e0f99 100%);
	}
	.pm-row[data-tone='blue'] {
		background: linear-gradient(135deg, #0c2a9e 0%, #1739c9 55%, #2552ea 100%);
	}
	.pm-row[data-tone='indigo'] {
		background: linear-gradient(135deg, #3b1fd8 0%, #2c17b0 55%, #22118a 100%);
	}
	.pm-row[data-tone='purple'] {
		background: linear-gradient(135deg, #3c0d84 0%, #6514b6 55%, #8f1fe0 100%);
	}
	.pm-row--flip > .pm-row-stage {
		order: 2;
	}
	.pm-row-stage {
		background: #0e0e0e;
		border-radius: 18px;
		padding: 28px;
		min-width: 0;
	}
	.pm-row-stage :global(.pm-window) {
		box-shadow: none;
	}
	.pm-row-copy {
		display: grid;
		gap: 12px;
		padding-inline-end: 24px;
	}
	.pm-row-copy h3 {
		font-size: clamp(24px, 2.4vw, 31px);
		line-height: 1.12;
		letter-spacing: -0.01em;
	}
	.pm-row-copy p {
		font-size: 16.5px;
		line-height: 1.45;
		color: rgb(255 255 255 / 0.92);
	}

	/* Cross-post diagram */
	.pm-cross {
		display: grid;
		grid-template-columns: auto 90px 1fr;
		align-items: center;
		gap: 8px;
		padding: 28px 20px;
	}
	.pm-cross-src {
		display: grid;
		gap: 8px;
		padding: 8px;
		border-radius: 14px;
		background: #222;
	}
	.pm-cross-src img {
		width: 120px;
		height: 120px;
		object-fit: cover;
		border-radius: 10px;
	}
	.pm-cross-src span,
	.pm-cross-targets span {
		display: inline-flex;
		align-items: center;
		gap: 8px;
		font-size: 13px;
		font-weight: 650;
	}
	.pm-cross svg {
		width: 100%;
		height: 200px;
	}
	.pm-cross-targets {
		display: grid;
		gap: 14px;
	}
	.pm-cross-targets span {
		justify-self: start;
		padding-block: 6px;
		padding-inline: 6px 12px;
		border-radius: 999px;
		background: #222;
	}

	@media (max-width: 1180px) {
		.pm-chero-deco {
			display: none;
		}
	}
	@media (max-width: 960px) {
		.pm-row {
			grid-template-columns: 1fr;
			gap: 28px;
		}
		.pm-row--flip > .pm-row-stage {
			order: 0;
		}
		.pm-row-copy {
			padding-inline-end: 0;
		}
	}
	@media (max-width: 760px) {
		.pm-chero {
			padding-top: 40px;
		}
		.pm-chero p {
			font-size: 16.5px;
		}
		.pm-ccards {
			grid-template-columns: 1fr;
		}
		.pm-ccard {
			padding: 24px 20px;
		}
		.pm-row {
			padding: 16px;
			border-radius: 22px;
		}
		.pm-row-stage {
			padding: 14px;
		}
		.pm-row-copy {
			padding: 0 8px 12px;
		}
		.pm-cross {
			grid-template-columns: auto 40px 1fr;
			padding: 16px 10px;
		}
		.pm-cross-src img {
			width: 84px;
			height: 84px;
		}
	}
</style>
