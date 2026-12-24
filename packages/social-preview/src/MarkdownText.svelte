<script module lang="ts">
  import type { parseMarkdown } from "./markdown";

  // The parser arrives with the first network that needs it.
  let parse = $state.raw<typeof parseMarkdown>();
</script>

<script lang="ts">
  import type { PhrasingContent, RootContent, Text } from "mdast";
  import type { PreviewMentionRange, PreviewPlatformKey } from "./model";
  import RichText from "./RichText.svelte";

  interface Props {
    text: string;
    platform: PreviewPlatformKey;
    mentions?: readonly PreviewMentionRange[];
  }

  let { text, platform, mentions = [] }: Props = $props();

  $effect(() => {
    if (parse) return;
    // Without the parser the text stays as it was written.
    void import("./markdown").then(
      (module) => (parse = module.parseMarkdown),
      () => undefined,
    );
  });
  const tree = $derived(parse?.(text, platform));

  function webAddress(url: string): string | undefined {
    return /^(?:https?|mailto):/iu.test(url) ? url : undefined;
  }

  // Mentions are marked by their place in the whole text.
  function mentionsIn(node: Text): PreviewMentionRange[] {
    const start = node.position?.start.offset;
    const end = node.position?.end.offset;
    if (start === undefined || end === undefined || end - start !== node.value.length) return [];
    return mentions
      .filter((mention) => mention.start >= start && mention.end <= end)
      .map((mention) => ({ start: mention.start - start, end: mention.end - start }));
  }
</script>

{#snippet inline(nodes: PhrasingContent[])}
  {#each nodes as node, index (index)}
    {#if node.type === "text"}
      <RichText text={node.value} {platform} mentions={mentionsIn(node)} />
    {:else if node.type === "strong"}
      <strong>{@render inline(node.children)}</strong>
    {:else if node.type === "emphasis"}
      <em>{@render inline(node.children)}</em>
    {:else if node.type === "delete"}
      <s>{@render inline(node.children)}</s>
    {:else if node.type === "inlineCode"}
      <code>{node.value}</code>
    {:else if node.type === "break"}
      <br />
    {:else if node.type === "link"}
      <a
        class="rt-entity rt-url"
        href={webAddress(node.url)}
        title={node.url}
        target="_blank"
        rel="noopener noreferrer nofollow">{@render inline(node.children)}</a
      >
    {:else if node.type === "image"}
      <a
        class="picture"
        href={webAddress(node.url)}
        target="_blank"
        rel="noopener noreferrer nofollow">{node.alt || node.url}</a
      >
    {:else if node.type === "html" && platform !== "wordpress"}
      {node.value}
    {/if}
  {/each}
{/snippet}

{#snippet blocks(nodes: RootContent[])}
  {#each nodes as node, index (index)}
    {#if node.type === "paragraph"}
      <p dir="auto">{@render inline(node.children)}</p>
    {:else if node.type === "heading"}
      <svelte:element this={`h${Math.min(6, Math.max(3, node.depth + 1))}`} class={["heading", `level-${node.depth}`]} dir="auto"
        >{@render inline(node.children)}</svelte:element
      >
    {:else if node.type === "list"}
      <svelte:element this={node.ordered ? "ol" : "ul"} start={node.ordered ? (node.start ?? 1) : undefined}>
        {#each node.children as item, position (position)}
          <li>{@render blocks(item.children)}</li>
        {/each}
      </svelte:element>
    {:else if node.type === "blockquote"}
      <blockquote>{@render blocks(node.children)}</blockquote>
    {:else if node.type === "code"}
      <pre dir="ltr"><code>{node.value}</code></pre>
    {:else if node.type === "thematicBreak"}
      <hr />
    {:else if node.type === "table"}
      <div class="table">
        <table>
          <tbody>
            {#each node.children as row, line (line)}
              <tr>
                {#each row.children as cell, column (column)}
                  <svelte:element this={line === 0 ? "th" : "td"}
                    >{@render inline(cell.children)}</svelte:element
                  >
                {/each}
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {:else if node.type === "html" && platform !== "wordpress"}
      <p>{node.value}</p>
    {/if}
  {/each}
{/snippet}

<div class="markdown">
  {#if tree}
    {@render blocks(tree.children)}
  {:else}
    <p dir="auto"><RichText {text} {platform} {mentions} /></p>
  {/if}
</div>

<style>
  .markdown,
  .markdown :is(li, blockquote) {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 0.75em;
  }

  .markdown li {
    display: list-item;
  }

  .markdown :is(p, ul, ol, blockquote, pre, hr, .heading) {
    margin: 0;
  }

  .markdown :is(p, .heading, td, th) {
    overflow-wrap: anywhere;
    text-align: start;
    unicode-bidi: plaintext;
    white-space: pre-wrap;
  }

  .heading {
    font-size: 1em;
    font-weight: 700;
    line-height: 1.3;
  }

  .level-1 {
    font-size: 1.45em;
  }

  .level-2 {
    font-size: 1.28em;
  }

  .level-3 {
    font-size: 1.12em;
  }

  ul,
  ol {
    padding-inline-start: 1.5em;
  }

  ul {
    list-style: disc;
  }

  ol {
    list-style: decimal;
  }

  li + li,
  li > :global(* + *) {
    margin-block-start: 0.3em;
  }

  blockquote {
    border-inline-start: 3px solid color-mix(in srgb, currentColor 25%, transparent);
    padding-inline-start: 0.85em;
    opacity: 0.85;
  }

  code {
    border-radius: 0.25em;
    background: color-mix(in srgb, currentColor 9%, transparent);
    padding: 0.1em 0.3em;
    font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
    font-size: 0.88em;
  }

  pre {
    overflow-x: auto;
    border-radius: 0.5em;
    background: color-mix(in srgb, currentColor 9%, transparent);
    padding: 0.75em 0.9em;
    line-height: 1.5;
  }

  pre code {
    background: none;
    padding: 0;
  }

  hr {
    height: 0;
    border: 0;
    border-block-start: 1px solid color-mix(in srgb, currentColor 22%, transparent);
  }

  .picture {
    display: inline-block;
    max-width: 100%;
    border: 1px dashed color-mix(in srgb, currentColor 35%, transparent);
    border-radius: 0.4em;
    padding: 0.35em 0.7em;
    color: inherit;
    text-decoration: none;
  }

  .table {
    overflow-x: auto;
  }

  table {
    border-collapse: collapse;
    font-size: 0.94em;
  }

  :is(th, td) {
    border: 1px solid color-mix(in srgb, currentColor 22%, transparent);
    padding: 0.35em 0.6em;
  }
</style>
