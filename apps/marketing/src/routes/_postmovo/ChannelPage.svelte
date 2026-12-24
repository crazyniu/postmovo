<script lang="ts">
	import ArrowRight from '@lucide/svelte/icons/arrow-right';
	import ChartColumn from '@lucide/svelte/icons/chart-column';
	import ChevronsRight from '@lucide/svelte/icons/chevrons-right';
	import Clapperboard from '@lucide/svelte/icons/clapperboard';
	import FileText from '@lucide/svelte/icons/file-text';
	import Images from '@lucide/svelte/icons/images';
	import Lightbulb from '@lucide/svelte/icons/lightbulb';
	import MessageCircle from '@lucide/svelte/icons/message-circle';
	import Share2 from '@lucide/svelte/icons/share-2';
	import Star from '@lucide/svelte/icons/star';
	import Trash2 from '@lucide/svelte/icons/trash-2';
	import Type from '@lucide/svelte/icons/type';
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
	import RelatedPosts from './RelatedPosts.svelte';
	import ShowRow from './ShowRow.svelte';
	import TeamMock from './TeamMock.svelte';
	import { avatars, media } from './art';
	import { channelLimits, videoLimit } from './channel-limits';
	import type { PostCardData } from './content/cards';
	import { currentLocale, fill, listNames, messages, named } from './i18n';
	import { channelFormats } from './i18n/head';
	import { siteLocale } from './i18n/locales';
	import type { ChannelsMessages } from './i18n/messages/en/channels';
	import { play, reveal } from './motion';
	import { localPricingLine, paidChannel, pricingValues, usd } from './pricing';
	import {
		channelList,
		channelName,
		docsLinks,
		openChannels,
		signupUrl,
		type PostmovoChannel
	} from './site';

	// One channel's page. Every channel uses this template: `texts` is its words in the page's
	// language (`i18n/messages/*/channels.ts`), with the channel filled in.
	// `guides` are blog articles, which exist in English only, so translated pages pass none.
	let {
		channel,
		texts,
		guides = []
	}: {
		channel: PostmovoChannel;
		texts: ChannelsMessages['page'];
		guides?: readonly PostCardData[];
	} = $props();
	const name = $derived(channelName(channel));
	const crossTargets = $derived(
		channelList.filter((other) => other.slug !== channel.slug).slice(0, 4)
	);
	// What the sentences may name: the channel, what it publishes and the price.
	const values = $derived({
		...pricingValues,
		name,
		...channelFormats(channel, messages().pages),
		names: listNames([name, ...crossTargets.map((target) => channelName(target))]),
		open: listNames(
			openChannels.slice(0, 4).map((other) => channelName(other)),
			'disjunction'
		),
		pricing: localPricingLine(messages().pricing)
	});
	const say = (text: string) => fill(text, values);
	// Two texts promise a comment inbox and numbers: only where PostMovo shows both.
	const readsBack = $derived(channel.community && channel.insights);

	// Four outline icons in different tints, like a sketchbook rather than app tiles.
	const cards = $derived(
		[
			{ icon: Lightbulb, tint: '#d65cfb', copy: texts.cards.bulk },
			{ icon: FileText, tint: '#a78bfa', copy: texts.cards.planner },
			channel.community
				? { icon: MessageCircle, tint: '#5b8cff', copy: texts.cards.inbox }
				: { icon: Share2, tint: '#5b8cff', copy: texts.cards.everyNetwork },
			channel.insights
				? { icon: Star, tint: '#60a5fa', copy: texts.cards.analytics }
				: { icon: Users, tint: '#60a5fa', copy: texts.cards.teams }
		].map((card) => ({ ...card, title: say(card.copy.title), text: say(card.copy.text) }))
	);
	// What one post may carry here, then what PostMovo does with it once it is out.
	const limits = $derived.by(() => {
		const { rows, yes, no } = texts.limits;
		const own = channelLimits.get(channel.slug);
		const lang = siteLocale(currentLocale()).lang;
		const amount = (value: number) => new Intl.NumberFormat(lang).format(value);
		const has = (value: boolean | undefined) => (value ? yes : no);
		return [
			{ icon: Type, label: rows.text, value: amount(own?.text ?? 0) },
			{
				icon: Images,
				label: rows.images,
				value: own?.images ? amount(own.images.most) : no,
				files: own?.images?.files
			},
			{
				icon: Clapperboard,
				label: rows.video,
				value: own?.video ? videoLimit(own.video, lang) || yes : no,
				files: own?.video?.files
			},
			{ icon: MessageCircle, label: rows.comments, value: has(channel.community) },
			{ icon: ChartColumn, label: rows.insights, value: has(channel.insights) },
			{ icon: Trash2, label: rows.deletes, value: has(own?.deletes) }
		];
	});
	const network = $derived(named(texts.networks, channel.slug));
	// On YouTube an assistant and the API only prepare drafts.
	const drafts = $derived(channel.slug === 'youtube' ? texts.youtube : undefined);
	const lastRow = $derived(channel.insights ? texts.rows.analytics : texts.rows.inbox);

	const faqs: FaqItem[] = $derived(
		[
			texts.faq.setup,
			{ ...texts.faq.bulk, answer: drafts?.bulk ?? texts.faq.bulk.answer },
			texts.faq.formats,
			{
				question: texts.faq.available.question,
				answer: !channel.live
					? texts.faq.available.answerLater
					: channel.draft
						? texts.faq.available.answerDraft
						: texts.faq.available.answerOpen
			},
			{
				question: texts.faq.free.question,
				answer: channel.slug === paidChannel ? texts.faq.free.answerPaid : texts.faq.free.answer
			},
			...(channel.insights ? [texts.faq.analytics] : []),
			{ ...texts.faq.assistant, answer: drafts?.assistant ?? texts.faq.assistant.answer },
			{ ...texts.faq.api, answer: drafts?.api ?? texts.faq.api.answer }
		].map((item) => ({
			question: say(item.question),
			answer: [say(item.answer), ...(item === texts.faq.setup && network ? [network.connect] : [])]
		}))
	);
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
			<span class="pm-chero-tag pm-enter">
				<ChannelTile platform={channel.slug} size={28} />{name.toUpperCase()}
				<Doodle kind="underline" class="pm-chero-ud" color="#d65cfb" />
			</span>
			<h1 class="pm-enter" style="--i: 1">{say(texts.title)}</h1>
			<p class="pm-enter" style="--i: 2">{say(readsBack ? texts.lead : texts.leadPublish)}</p>
			<a class="pm-btn pm-btn--primary pm-enter" style="--i: 3" href={signupUrl}
				>{fill(messages().shell.nav.signup, { price: usd(0) })}<ChevronsRight
					aria-hidden="true"
				/></a
			>
			{#if channel.live}
				<span class="pm-chip pm-chip--ok pm-enter" style="--i: 4">{texts.availableNow}</span>
			{:else}
				<span class="pm-chip pm-chip--soon pm-enter" style="--i: 4"
					>{say(texts.opensWhenApproved)}</span
				>
			{/if}
		</div>
	</section>

	<section class="pm-wrap pm-ccards" aria-label={say(texts.cardsLabel)}>
		{#each cards as card, index (card.title)}
			<div class="pm-ccard pm-card pm-enter" style:--i={index + 4}>
				<card.icon aria-hidden="true" strokeWidth={1.4} color={card.tint} />
				<h2>{card.title}</h2>
				<p>{card.text}</p>
			</div>
		{/each}
	</section>

	<section class="pm-section" aria-labelledby="pm-cone-title">
		<div class="pm-wrap">
			<div class="pm-chead" use:reveal>
				<h2 id="pm-cone-title">{say(texts.rows.title)}</h2>
				<p>{say(readsBack ? texts.rows.text : texts.rows.textPublish)}</p>
			</div>
			<div class="pm-rows">
				<ShowRow tone="magenta">
					{#snippet stage()}<CalendarMock focus={channel.slug} />{/snippet}
					<h3>{say(texts.rows.allInOne.title)}</h3>
					<p>{say(texts.rows.allInOne.text)}</p>
				</ShowRow>
				<ShowRow tone="violet" flip>
					{#snippet stage()}
						<ChatMock
							compact
							agent="Claude"
							icon="claude"
							prompt={drafts?.prompt ?? say(texts.chat.prompt)}
							reply={drafts?.reply ?? say(texts.chat.reply)}
							tool={drafts ? 'create_post' : undefined}
							done={drafts ? 'Saved as drafts in PostMovo' : undefined}
							cards={[
								{
									platform: channel.slug,
									name,
									text: texts.chat.firstPost,
									time: 'Mon, 9:00 AM',
									image: 0
								},
								{
									platform: channel.slug,
									name,
									text: texts.chat.secondPost,
									time: 'Wed, 6:00 PM',
									image: 1
								}
							]}
						/>
					{/snippet}
					<h3>{say(texts.rows.ai.title)}</h3>
					<p>{drafts?.ai ?? say(texts.rows.ai.text)}</p>
				</ShowRow>
				<ShowRow tone="blue">
					{#snippet stage()}
						<div class="pm-cross pm-window" aria-hidden="true" use:play>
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
								{#each crossTargets as target, index (target.slug)}
									<span style:--step={index}
										><ChannelTile platform={target.slug} size={22} />{channelName(target)}</span
									>
								{/each}
							</div>
						</div>
					{/snippet}
					<h3>{say(texts.rows.crossPost.title)}</h3>
					<p>{say(texts.rows.crossPost.text)}</p>
				</ShowRow>
				<ShowRow tone="indigo" flip>
					{#snippet stage()}<TeamMock />{/snippet}
					<h3>{say(texts.rows.approvals.title)}</h3>
					<p>{say(texts.rows.approvals.text)}</p>
				</ShowRow>
				<ShowRow tone="purple">
					{#snippet stage()}
						{#if channel.insights}
							<AnalyticsMock platform={channel.slug} />
						{:else}
							<InboxMock platform={channel.slug} />
						{/if}
					{/snippet}
					<h3>{say(lastRow.title)}</h3>
					<p>{say(lastRow.text)}</p>
				</ShowRow>
			</div>
		</div>
	</section>

	<section class="pm-section pm-section--tight" aria-labelledby="pm-climits-title">
		<div class="pm-wrap pm-climits" use:reveal>
			<div class="pm-climits-copy">
				<h2 id="pm-climits-title">{say(texts.limits.title)}</h2>
				<p>{say(texts.limits.text)}</p>
				{#if network}<p>{network.rule}</p>{/if}
				<a class="pm-link" href={docsLinks.mediaLimits}
					>{texts.limits.all}<ArrowRight aria-hidden="true" /></a
				>
			</div>
			<dl class="pm-climits-grid">
				{#each limits as limit (limit.label)}
					<div>
						<dt><limit.icon aria-hidden="true" />{limit.label}</dt>
						<dd data-off={limit.value === texts.limits.no ? '' : undefined}>
							{limit.value}{#if limit.files}<small>{limit.files}</small>{/if}
						</dd>
					</div>
				{/each}
			</dl>
		</div>
	</section>

	<RelatedPosts id="pm-cguides-title" title="Guides for your {name} posts" cards={guides} />

	<CtaBand title={say(texts.band.title)} text={say(texts.band.text)} />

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
		text-wrap: balance;
	}
	.pm-chero p {
		max-width: 640px;
		color: var(--pm-muted);
		font-size: 18px;
		line-height: 1.45;
		text-wrap: pretty;
	}
	/* On a full page load the underline is drawn and the side pieces pop in one after another;
	   four of them then drift, each at its own slow pace. The pieces turn with `rotate`, so the
	   animated `transform` leaves their tilt alone. */
	:global(html.landing .pm-chero-ud) {
		animation: pm-cdraw 0.7s var(--pm-ease) 0.45s both;
	}
	@keyframes pm-cdraw {
		from {
			clip-path: inset(0 100% 0 0);
		}
		to {
			clip-path: inset(0 0 0 0);
		}
	}
	.pm-deco-cal,
	.pm-deco-face,
	.pm-deco-photo,
	.pm-deco-slots {
		animation: pm-float var(--float, 7s) ease-in-out var(--pop, 0s) infinite alternate;
	}
	:global(html.landing) .pm-chero-deco > * {
		animation: pm-pop 0.7s var(--pm-spring) var(--pop, 0s) both;
	}
	:global(html.landing)
		.pm-chero-deco
		> :is(.pm-deco-cal, .pm-deco-face, .pm-deco-photo, .pm-deco-slots) {
		animation:
			pm-pop 0.7s var(--pm-spring) var(--pop, 0s) both,
			pm-float var(--float, 7s) ease-in-out calc(var(--pop, 0s) + 0.7s) infinite alternate;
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
		--pop: 0.25s;
		--float: 8s;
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
		--pop: 0.45s;
		--float: 6.5s;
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
		--pop: 0.65s;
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
		--pop: 0.35s;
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
		--pop: 0.5s;
		--float: 7.5s;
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
		--pop: 0.7s;
		--float: 6s;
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
		transition: transform 0.35s var(--pm-spring);
	}
	@media (hover: hover) {
		.pm-ccard:hover {
			border-color: var(--pm-line-strong);
		}
		.pm-ccard:hover :global(svg) {
			transform: translate3d(0, -3px, 0) rotate(-6deg);
		}
	}
	.pm-ccard h2 {
		font-size: clamp(22px, 2.1vw, 27px);
		line-height: 1.2;
		letter-spacing: -0.01em;
		text-wrap: balance;
	}
	.pm-ccard p {
		color: var(--pm-muted);
		font-size: 16.5px;
		line-height: 1.45;
		text-wrap: pretty;
	}

	/* Section heading and rows */
	.pm-chead {
		text-align: center;
		max-width: 900px;
		margin: 0 auto 48px;
	}
	.pm-chead h2 {
		font-size: clamp(30px, 3.4vw, 42px);
		text-wrap: balance;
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
	/* Limits: the channel's own numbers */
	.pm-climits {
		display: grid;
		grid-template-columns: minmax(0, 0.8fr) minmax(0, 1.4fr);
		align-items: center;
		gap: 56px;
	}
	.pm-climits-copy {
		display: grid;
		justify-items: start;
		gap: 16px;
	}
	.pm-climits-copy h2 {
		font-size: clamp(28px, 3vw, 38px);
		line-height: 1.1;
		text-wrap: balance;
	}
	.pm-climits-copy p {
		color: var(--pm-muted);
		font-size: 17px;
		line-height: 1.45;
		text-wrap: pretty;
	}
	.pm-climits-copy .pm-link {
		display: inline-flex;
		align-items: center;
		gap: 8px;
	}
	.pm-climits-copy .pm-link :global(svg) {
		flex: none;
		width: 18px;
		height: 18px;
	}
	.pm-climits-grid {
		margin: 0;
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 1px;
		overflow: hidden;
		border-radius: 22px;
		border: 1px solid var(--pm-line);
		background: var(--pm-line);
	}
	.pm-climits-grid > div {
		display: grid;
		align-content: space-between;
		gap: 18px;
		padding: 22px 20px;
		background: var(--pm-card);
	}
	.pm-climits-grid dt {
		display: flex;
		align-items: flex-start;
		gap: 9px;
		color: var(--pm-muted);
		font-size: 14.5px;
		line-height: 1.35;
	}
	.pm-climits-grid dt :global(svg) {
		flex: none;
		width: 18px;
		height: 18px;
		color: #a78bfa;
	}
	.pm-climits-grid dd {
		margin: 0;
		font-family: var(--pm-font-display);
		font-size: clamp(20px, 1.9vw, 25px);
		font-weight: 700;
		line-height: 1.15;
		letter-spacing: -0.015em;
	}
	.pm-climits-grid dd small {
		display: block;
		margin-top: 6px;
		color: var(--pm-muted);
		font: 500 12.5px/1.35 var(--pm-font);
		letter-spacing: 0;
	}
	.pm-climits-grid dd[data-off] {
		color: var(--pm-faint);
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
	/* Once on screen (`use:play`) the lines run out from the post and each network pops in at
	   the end of its line; the dashes then keep drifting towards the networks. */
	.pm-cross:global([data-armed]:not([data-seen])) svg {
		clip-path: inset(0 100% 0 0);
	}
	.pm-cross:global([data-armed]:not([data-seen])) .pm-cross-targets span {
		opacity: 0;
	}
	.pm-cross:global([data-seen]) svg {
		animation:
			pm-cdraw 0.8s var(--pm-ease) 0.2s both,
			pm-cflow 6s linear 1s infinite;
	}
	.pm-cross:global([data-seen]) .pm-cross-targets span {
		animation: pm-pop 0.5s var(--pm-spring) both;
		animation-delay: calc(var(--step, 0) * 110ms + 700ms);
	}
	@keyframes pm-cflow {
		to {
			stroke-dashoffset: -44;
		}
	}

	@media (max-width: 1180px) {
		.pm-chero-deco {
			display: none;
		}
	}
	@media (max-width: 960px) {
		.pm-climits {
			grid-template-columns: minmax(0, 1fr);
			gap: 28px;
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
		.pm-climits-grid {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
		.pm-climits-grid > div {
			padding: 16px 14px;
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
