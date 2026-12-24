<script lang="ts">
	// PostMovo fork: a post's text as it was written, or as its readers see it
	// where every channel turns Markdown into headings, lists and links.
	import { usesMarkdown } from '@openpost/social-preview/markdown-marks';
	import { MarkdownText, normalizePreviewPlatform } from '@openpost/social-preview/markdown-text';
	import type { Publication } from './queue.ts';

	let { publication, text }: { publication: Pick<Publication, 'renditions'>; text: string } =
		$props();

	const platforms = $derived((publication.renditions ?? []).map((item) => item.platform));
	const reader = $derived(platforms.every(usesMarkdown) ? platforms[0] : undefined);
</script>

{#if reader}
	<div class="leading-6">
		<MarkdownText {text} platform={normalizePreviewPlatform(reader)} />
	</div>
{:else}
	<p dir="auto" class="leading-6 [overflow-wrap:anywhere] whitespace-pre-wrap">{text}</p>
{/if}
