<script lang="ts">
	import Check from '@lucide/svelte/icons/check';
	import { avatars, media } from './art';
	import { play } from './motion';

	// The members with their roles, and a post of one of them that waits for its approval. Sample
	// people.
	const people = [
		{ name: 'Maya Ortiz', address: 'maya@studio.co', role: 'Admin', avatar: 0 },
		{ name: 'Arjun Rao', address: 'arjun@studio.co', role: 'Approver', avatar: 5 },
		{ name: 'Ellen Hart', address: 'ellen@studio.co', role: 'Editor', avatar: 2, active: true }
	];
</script>

<div class="pm-team pm-window" aria-hidden="true" use:play>
	<div class="pm-team-head"><b>Members</b><span>Invite team member</span></div>
	<div class="pm-team-list">
		{#each people as person, index (person.name)}
			<div class="pm-team-row" data-active={person.active ? '' : undefined} style:--i={index}>
				<img src={avatars[person.avatar]} alt="" width="34" height="34" loading="lazy" />
				<div><b>{person.name}</b><span>{person.address}</span></div>
				<em data-role={person.role.toLowerCase()}>{person.role}</em>
			</div>
		{/each}
		<div class="pm-team-row" data-post style:--i={people.length}>
			<img src={media[1]} alt="" width="34" height="34" loading="lazy" />
			<div><b>Sunrise hike vlog</b><span>Ellen Hart</span></div>
			<em data-role="wait"><i>Awaiting approval</i><i><Check />Approved</i></em>
		</div>
	</div>
</div>

<style>
	.pm-team {
		padding: 16px;
		display: grid;
		gap: 8px;
		text-align: start;
	}
	.pm-team-head {
		display: flex;
		justify-content: space-between;
		align-items: center;
		margin-bottom: 4px;
	}
	.pm-team-head span {
		font-size: 12px;
		font-weight: 650;
		color: #fff;
		background: var(--pm-brand);
		border-radius: 999px;
		padding: 4px 12px;
	}
	.pm-team {
		background: #111;
	}
	.pm-team-row {
		display: flex;
		align-items: center;
		gap: 10px;
		background: #1c1c1c;
		border: 1px solid rgb(255 255 255 / 0.06);
		border-radius: 12px;
		padding: 8px 10px;
		transition: translate 0.8s var(--pm-ease);
	}
	/* The card around the sample is pointed at (`use:demo`): the list scrolls to the post that
	   waits (`--pm-team-scroll`, set where the sample is cut off) and it is approved. */
	:global([data-on]) .pm-team-row {
		translate: 0 var(--pm-team-scroll, 0);
	}
	/* Rows that scroll away stop at the list's upper edge; the wider chosen row keeps its sides. */
	.pm-team-list {
		display: grid;
		gap: 8px;
		clip-path: inset(0 -16px -80px);
	}
	.pm-team-row em[data-role='wait'] {
		display: inline-grid;
		transition:
			background-color 0.3s 0.75s,
			color 0.3s 0.75s;
	}
	.pm-team-row em i {
		grid-area: 1 / 1;
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 4px;
		font-style: normal;
		transition:
			opacity 0.25s 0.75s,
			scale 0.4s var(--pm-spring) 0.75s;
	}
	.pm-team-row em i :global(svg) {
		width: 12px;
		height: 12px;
		stroke-width: 3;
	}
	.pm-team-row em i:last-child {
		opacity: 0;
		scale: 0.6;
	}
	:global([data-on]) .pm-team-row em[data-role='wait'] {
		background: rgb(74 222 128 / 0.14);
		color: var(--pm-ok);
	}
	:global([data-on]) .pm-team-row em i:first-child {
		opacity: 0;
	}
	:global([data-on]) .pm-team-row em i:last-child {
		opacity: 1;
		scale: 1;
	}
	.pm-team-row[data-active] {
		border-color: transparent;
		background: #612bd3;
		box-shadow: 0 16px 34px -16px rgb(97 43 211 / 0.9);
		transform: scale(1.03);
	}
	.pm-team-row img {
		width: 34px;
		height: 34px;
		border-radius: 50%;
		object-fit: cover;
	}
	.pm-team-row[data-post] img {
		border-radius: 8px;
	}
	.pm-team-row div {
		display: grid;
		flex: 1;
		min-width: 0;
		line-height: 1.3;
	}
	.pm-team-row span {
		font-size: 11px;
		color: var(--pm-muted);
	}
	.pm-team-row em {
		font-style: normal;
		font-size: 11px;
		font-weight: 700;
		border-radius: 999px;
		padding: 3px 9px;
		background: rgb(168 85 247 / 0.18);
		color: #d8b4fe;
		white-space: nowrap;
	}
	.pm-team-row em[data-role='admin'] {
		background: rgb(91 140 255 / 0.18);
		color: #a9c1ff;
	}
	.pm-team-row em[data-role='wait'] {
		background: rgb(214 92 251 / 0.16);
		color: #f0abfc;
	}
	.pm-team-row[data-active] span {
		color: rgb(255 255 255 / 0.78);
	}
	.pm-team-row[data-active] em {
		background: #fff;
		color: #3b0f8f;
	}
	/* Plays once on screen: rows rise in, the chosen member's row lifts and its role chip pops as
	   if the role was just set, then the invite button pulses. `translate` leaves the row's scale
	   alone. */
	.pm-team:global([data-armed]:not([data-seen])) .pm-team-row {
		opacity: 0;
	}
	.pm-team:global([data-seen]) .pm-team-row {
		animation: pm-team-rise 0.55s var(--pm-ease) calc(var(--i) * 110ms) both;
	}
	.pm-team:global([data-seen]) .pm-team-row[data-active] {
		animation:
			pm-team-rise 0.55s var(--pm-ease) calc(var(--i) * 110ms) both,
			pm-team-lift 0.5s var(--pm-spring) 1.1s both;
	}
	.pm-team:global([data-seen]) .pm-team-row[data-active] em {
		animation: pm-team-pulse 0.55s var(--pm-ease) 1.5s;
	}
	.pm-team:global([data-seen]) .pm-team-head span {
		animation: pm-team-pulse 0.6s var(--pm-ease) 2.2s;
	}
	@keyframes pm-team-rise {
		from {
			opacity: 0;
			translate: 0 16px;
		}
	}
	@keyframes pm-team-lift {
		from {
			transform: none;
		}
	}
	@keyframes pm-team-pulse {
		50% {
			transform: scale(1.12);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.pm-team-row {
			transition: none;
		}
	}
</style>
