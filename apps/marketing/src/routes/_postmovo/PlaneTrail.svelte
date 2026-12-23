<script lang="ts">
	// The logo's paper plane flies in along its dashed trail and stops beside the button.
	// Purely decorative; without motion it stands at the end of the finished trail.
	import { play } from './motion';

	let { class: className = '' }: { class?: string } = $props();
	const id = $props.id();
	const trail = 'M8 92C52 122 118 112 122 72C125 40 84 34 80 64C75 102 152 106 214 44';
</script>

<svg class="pm-trail {className}" viewBox="0 0 250 124" fill="none" aria-hidden="true" use:play>
	<mask id="{id}-drawn" maskUnits="userSpaceOnUse" x="0" y="0" width="250" height="124">
		<path class="pm-trail-draw" d={trail} pathLength="1" stroke="#fff" stroke-width="10" />
	</mask>
	<path
		mask="url(#{id}-drawn)"
		d={trail}
		stroke="#f0abfc"
		stroke-width="3"
		stroke-linecap="round"
		stroke-dasharray="7 10"
	/>
	<g class="pm-trail-nudge">
		<g class="pm-trail-plane" style:offset-path="path('{trail}')">
			<g transform="rotate(8) scale(0.15) translate(-300 -252)">
				<path fill="#fff" d="M149 156 453 226 217 260Z" />
				<path fill="#d6c6ff" d="M217 260 453 226 168 375Z" />
			</g>
		</g>
	</g>
</svg>

<style>
	.pm-trail {
		overflow: visible;
	}
	.pm-trail-plane {
		offset-distance: 100%;
		offset-rotate: auto;
	}
	.pm-trail-draw {
		stroke-dasharray: 1;
		stroke-dashoffset: 0;
	}
	.pm-trail-nudge {
		transition: transform 0.6s var(--pm-ease);
	}
	:global(.pm-cta:has(.pm-btn:hover)) .pm-trail-nudge {
		transform: translate(9px, -8px);
	}
	.pm-trail:global([data-armed]:not([data-seen])) {
		.pm-trail-plane {
			offset-distance: 0%;
			opacity: 0;
		}
		.pm-trail-draw {
			stroke-dashoffset: 1;
		}
	}
	.pm-trail:global([data-seen]) {
		.pm-trail-plane {
			animation: pm-trail-fly 1.9s cubic-bezier(0.45, 0.05, 0.25, 1) 0.3s backwards;
		}
		.pm-trail-draw {
			animation: pm-trail-draw 1.9s cubic-bezier(0.45, 0.05, 0.25, 1) 0.3s backwards;
		}
	}
	@keyframes pm-trail-fly {
		from {
			offset-distance: 0%;
			opacity: 0;
		}
		12% {
			opacity: 1;
		}
	}
	@keyframes pm-trail-draw {
		from {
			stroke-dashoffset: 1;
		}
	}
</style>
