<script lang="ts">
	import ArrowRight from '@lucide/svelte/icons/arrow-right';
	import BookOpen from '@lucide/svelte/icons/book-open';
	import Mail from '@lucide/svelte/icons/mail';
	import Plug from '@lucide/svelte/icons/plug';
	import ShieldAlert from '@lucide/svelte/icons/shield-alert';
	import { contactEmail, docsLinks, loginUrl, securityEmail } from './site';

	const cards = [
		{
			icon: Mail,
			need: 'Help with your account',
			title: 'Email support',
			text: 'Questions about posting, channels, your plan or billing. Include the email you sign in with.',
			link: contactEmail,
			href: `mailto:${contactEmail}`
		},
		{
			icon: Plug,
			need: 'A network we don’t support',
			title: 'Request a channel',
			text: 'Tell us which network and what you’d post. Requests decide what we add next.',
			link: 'Request in the app',
			href: loginUrl
		},
		{
			icon: BookOpen,
			need: 'How do I…?',
			title: 'Read the docs',
			text: 'Guides for your first post, connecting channels, the API and MCP.',
			link: 'Open the docs',
			href: docsLinks.start
		},
		{
			icon: ShieldAlert,
			need: 'A security issue',
			title: 'Tell us privately',
			text: 'Describe what happened and how to reproduce it. Please keep reports out of public issues.',
			link: securityEmail,
			href: `mailto:${securityEmail}`
		}
	];
</script>

<div class="pm-site pm-page">
	<section class="pm-contact">
		<div class="pm-wrap">
			<h1 class="pm-enter">Contact us</h1>
			<p class="pm-contact-lead pm-enter" style="--i: 1">Pick the quickest way to reach us.</p>
			<ul class="pm-cgrid">
				{#each cards as card, index (card.title)}
					<li class="pm-card pm-enter" style:--i={index + 2}>
						<span class="pm-cicon"><card.icon aria-hidden="true" /></span>
						<small>{card.need}</small>
						<h2>{card.title}</h2>
						<p>{card.text}</p>
						<a class="pm-link" href={card.href}>{card.link}<ArrowRight aria-hidden="true" /></a>
					</li>
				{/each}
			</ul>
		</div>
	</section>
</div>

<style>
	.pm-contact {
		padding: 88px 0 110px;
		background: radial-gradient(50% 50% at 50% 0%, rgb(124 58 237 / 0.28), transparent 70%);
	}
	.pm-contact h1 {
		font-size: clamp(40px, 5vw, 60px);
		text-align: center;
	}
	.pm-contact-lead {
		text-align: center;
		font-size: 19px;
		color: var(--pm-muted);
		margin: 14px 0 0;
	}
	.pm-cgrid {
		list-style: none;
		padding: 0;
		margin: 40px 0 0;
		display: grid;
		grid-template-columns: repeat(2, 1fr);
		gap: 16px;
	}
	.pm-cgrid li {
		border: 1px solid var(--pm-line);
		border-radius: 18px;
		padding: 26px;
		background: var(--pm-card);
	}
	@media (hover: hover) {
		.pm-cgrid li:hover {
			border-color: var(--pm-line-strong);
		}
		.pm-cgrid li:hover .pm-cicon {
			transform: translate3d(0, -2px, 0) rotate(-6deg) scale(1.06);
		}
		.pm-cgrid a:hover :global(svg) {
			transform: translate3d(3px, 0, 0);
		}
	}
	.pm-cicon {
		width: 42px;
		height: 42px;
		border-radius: 12px;
		background: var(--pm-grad-violet);
		color: #fff;
		display: grid;
		place-items: center;
		transition: transform 0.35s var(--pm-spring);
	}
	.pm-cicon :global(svg) {
		width: 20px;
		height: 20px;
	}
	.pm-cgrid small {
		display: block;
		color: var(--pm-muted);
		font-size: 12.5px;
		font-weight: 600;
		text-transform: uppercase;
		letter-spacing: 0.04em;
		margin-top: 18px;
	}
	.pm-cgrid h2 {
		font-size: 20px;
		margin-top: 4px;
	}
	.pm-cgrid p {
		color: var(--pm-muted);
		margin: 8px 0 0;
		text-wrap: pretty;
	}
	.pm-cgrid a {
		display: inline-flex;
		gap: 6px;
		align-items: center;
		margin-top: 10px;
		min-height: 44px;
	}
	.pm-cgrid a :global(svg) {
		width: 16px;
		height: 16px;
		transition: transform 0.2s var(--pm-ease);
	}
	@media (max-width: 760px) {
		.pm-contact {
			padding-top: 44px;
		}
		.pm-contact h1 {
			font-size: 38px;
		}
		.pm-cgrid {
			grid-template-columns: 1fr;
		}
	}
</style>
