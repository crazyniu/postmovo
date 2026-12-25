<script lang="ts">
	// PostMovo fork: a comment as it was written, or as its readers see it where
	// the network turns Markdown into bold text, lists and links.
	import { usesMarkdown } from '@openpost/social-preview/markdown-marks';
	import { MarkdownText, normalizePreviewPlatform } from '@openpost/social-preview/markdown-text';

	let { text = '', platform }: { text?: string; platform: string } = $props();
</script>

{#if usesMarkdown(platform)}
	<div dir="auto" class="break-words">
		<MarkdownText {text} platform={normalizePreviewPlatform(platform)} />
	</div>
{:else}
	<p dir="auto" class="break-words whitespace-pre-line">{text}</p>
{/if}
