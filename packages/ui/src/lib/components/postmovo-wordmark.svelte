<script lang="ts">
	// "PostMovo" as the fixed drawing from `postmovo-wordmark.ts`. It is as tall as the capitals
	// of the surrounding font size, so a parent sizes it with `font-size` like text.
	import { postmovoWordmark } from '../postmovo-wordmark.js';

	interface Props {
		class?: string;
		/** Set when the parent already carries the name, such as a link with an `aria-label`. */
		decorative?: boolean;
	}

	let { class: className = '', decorative = false }: Props = $props();
</script>

<svg
	class="postmovo-wordmark {className}"
	viewBox={postmovoWordmark.viewBox}
	role={decorative ? undefined : 'img'}
	aria-label={decorative ? undefined : 'PostMovo'}
	aria-hidden={decorative ? 'true' : undefined}
	focusable="false"
>
	<path fill="currentColor" d={postmovoWordmark.post} />
	<path class="postmovo-wordmark-accent" d={postmovoWordmark.movo} />
</svg>

<style>
	/* In the base layer, so that a parent can hide it with a utility class. */
	@layer base {
		.postmovo-wordmark {
			display: inline-block;
		}
	}
	.postmovo-wordmark {
		flex: none;
		width: auto;
		height: 0.74em;
		overflow: visible;
	}
	.postmovo-wordmark-accent {
		fill: #612bd3;
	}
	/* A dark page needs the lighter purple to stay readable. */
	:global(:is(.dark, .pm-site)) .postmovo-wordmark-accent {
		fill: #a57bff;
	}
</style>
