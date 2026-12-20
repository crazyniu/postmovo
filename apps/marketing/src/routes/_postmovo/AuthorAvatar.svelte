<script lang="ts">
	import { authorSrc } from './art';

	// The portrait of a blog pen name: a generated picture, not a real person.
	let { author, size = 36 }: { author: string; size?: number } = $props();
</script>

<img
	class="pm-author-avatar"
	src={authorSrc(author)}
	alt=""
	width={size}
	height={size}
	style:width="{size}px"
	style:height="{size}px"
	loading="lazy"
/>

<style>
	.pm-author-avatar {
		display: block;
		flex: none;
		border-radius: 50%;
		object-fit: cover;
		background: #262626;
	}
</style>
