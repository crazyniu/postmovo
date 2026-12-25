<script lang="ts">
  import { previewLabels } from "./labels";
  import { tick } from "svelte";
  import type { PreviewMentionRange, PreviewPlatformKey } from "./model";
  import RichText from "./RichText.svelte";
  const t = previewLabels();

  interface Props {
    text: string;
    lines?: number;
    class?: string;
    buttonLabel?: string;
    author?: string;
    platform?: PreviewPlatformKey;
    mentions?: readonly PreviewMentionRange[];
  }

  let {
    text,
    lines = 3,
    class: className = "",
    buttonLabel,
    author,
    platform = "unsupported",
    mentions,
  }: Props = $props();
  const contentId = $props.id();
  const lineLimit = $derived(Math.max(1, Math.floor(lines)));
  let expanded = $state(false);
  let truncated = $state(false);
  let shownLines = $state(0);

  // The last line shown carries the button, so it has to have words on it.
  function lastLineWithWords(node: HTMLElement, limit: number): number {
    const top = node.getBoundingClientRect().top;
    const lineHeight = node.clientHeight / limit;
    const words = document.createRange();
    words.selectNodeContents(node);
    let last = 1;
    for (const box of words.getClientRects()) {
      const line = Math.floor((box.top + box.height / 2 - top) / lineHeight) + 1;
      if (box.width > 1 && line <= limit) last = Math.max(last, line);
    }
    return last;
  }

  function observeOverflow(
    node: HTMLParagraphElement,
    options: { text: string; limit: number },
  ) {
    let active = true;
    let currentLimit = options.limit;
    function measure() {
      if (!active) return;
      // Measure the collapsed box even when expanded, without painting an intermediate state.
      const previousHeight = node.style.maxHeight;
      node.style.maxHeight = `${currentLimit}lh`;
      truncated = node.scrollHeight > node.clientHeight + 1;
      shownLines = truncated
        ? lastLineWithWords(node, currentLimit)
        : currentLimit;
      node.style.maxHeight = previousHeight;
    }
    const observer = new ResizeObserver(measure);
    observer.observe(node);
    void tick().then(measure);
    return {
      update(value: { text: string; limit: number }) {
        currentLimit = value.limit;
        expanded = false;
        void tick().then(measure);
      },
      destroy() {
        active = false;
        observer.disconnect();
      },
    };
  }
</script>

<div class={["preview-text", className]} data-folded={(truncated && !expanded) || undefined}>
  <p
    dir="auto"
    id={contentId}
    use:observeOverflow={{ text: `${author ?? ""}${text}`, limit: lineLimit }}
    style:max-height={expanded ? "none" : `${shownLines || lineLimit}lh`}
  >
    {#if author}<strong><bdi>{author}</bdi></strong>{/if}<RichText {text} {platform} {mentions} />
  </p>
  {#if truncated}
    <button
      type="button"
      aria-expanded={expanded}
      aria-controls={contentId}
      onclick={() => (expanded = !expanded)}
      >{expanded
        ? t().seeLess
        : `… ${buttonLabel ?? t().seeMore}`}</button
    >
  {/if}
</div>

<style>
  /* The text keeps its line breaks; the spaces of this markup must not add one below it. */
  .preview-text {
    position: relative;
    min-width: 0;
    color: inherit;
    font: inherit;
    white-space: normal;
  }
  p {
    overflow: hidden;
    margin: 0;
    white-space: pre-wrap;
    unicode-bidi: plaintext;
    text-align: start;
    overflow-wrap: anywhere;
    font: inherit;
    color: inherit;
  }
  button {
    display: inline-flex;
    align-items: center;
    min-height: 24px;
    border: 0;
    padding: 0;
    background: transparent;
    color: var(--native-muted, currentColor);
    font: inherit;
    font-weight: 600;
    cursor: pointer;
  }
  /* As on the networks: at the end of the last line, over what the fold hides. */
  [data-folded] > button {
    position: absolute;
    inset-block-end: 0;
    inset-inline-end: 0;
    min-height: 1lh;
    padding-inline-start: 0.5em;
    background: var(--native-surface, var(--native-bg, Canvas));
  }
  strong {
    margin-inline-end: 0.35rem;
  }
  button:hover {
    text-decoration: underline;
  }
  button:focus-visible {
    outline: 2px solid currentColor;
    outline-offset: 2px;
  }
  @media (pointer: coarse) {
    button {
      min-width: 44px;
      min-height: 44px;
    }
    [data-folded] > button::after {
      position: absolute;
      inset: -12px 0;
      content: "";
    }
  }
</style>
