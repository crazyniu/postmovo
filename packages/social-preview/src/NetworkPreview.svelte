<script module lang="ts">
  import type { PreviewPlatform } from "./model";

  // PostMovo fork: one card for the networks without a presentation of their
  // own, drawn as what the network publishes.
  export const networkPreviewKinds = {
    tumblr: "post",
    nostr: "post",
    whop: "post",
    slack: "post",
    twitch: "chat",
    kick: "chat",
    wordpress: "article",
    devto: "article",
    hashnode: "article",
    listmonk: "article",
    dribbble: "shot",
  } as const satisfies Partial<Record<PreviewPlatform, string>>;

  export type NetworkPreviewPlatform = keyof typeof networkPreviewKinds;
</script>

<script lang="ts">
  import { previewLabels } from "./labels";
  import "./brand-accents.css";
  import { previewEditing } from "./editing";
  import { usesMarkdown } from "./markdown-marks";
  import MarkdownText from "./MarkdownText.svelte";
  import type { PreviewModel } from "./model";
  import PreviewAttachment from "./PreviewAttachment.svelte";
  import PreviewAvatar from "./PreviewAvatar.svelte";
  import PreviewMedia from "./PreviewMedia.svelte";
  import RichText from "./RichText.svelte";
  const t = previewLabels();

  const editing = previewEditing();

  interface Props {
    model: PreviewModel;
    platform: NetworkPreviewPlatform;
    compact?: boolean;
  }

  let { model, platform, compact = false }: Props = $props();
  const kind = $derived(networkPreviewKinds[platform]);
  const primary = $derived(model.segments[0] ?? { id: "primary", text: "" });
  const media = $derived(primary.media ?? model.media);
  const card = $derived(media.length === 0 ? (primary.card ?? model.card) : undefined);
  const name = $derived(model.identity.displayName || t().yourName);
  const time = $derived(model.createdAtLabel ?? t().now);
  // Articles and shots always have a title; the others only when one is set.
  const titled = $derived(
    kind === "article" || kind === "shot" || (platform !== "nostr" && Boolean(model.title || editing()?.title)),
  );
  const cover = $derived(kind === "article" ? media.slice(0, 1) : []);
  const mediaFirst = $derived(platform === "tumblr");
</script>

{#snippet title()}
  {#if titled}
    <h2 dir="auto">
      {#if editing()?.title}{@render editing()!.title!(model.title ?? "", primary)}{:else}{model.title || t().untitledPost}{/if}
    </h2>
  {/if}
{/snippet}

{#snippet body()}
  {#if editing()?.text}{@render editing()!.text!(primary)}{:else if primary.text && usesMarkdown(platform)}
    <div class="words"><MarkdownText text={primary.text} {platform} mentions={primary.mentions} /></div>
  {:else if primary.text}<p class="words" dir="auto"><RichText text={primary.text} {platform} mentions={primary.mentions} /></p>{/if}
{/snippet}

<article class={["network-preview", kind, compact && "compact"]}>
  {#if kind === "chat"}
    {#each ["62%", "44%"] as width (width)}
      <span class="ghost" style:width aria-hidden="true"></span>
    {/each}
    <div class="line">
      <PreviewAvatar identity={model.identity} size={24} />
      <div class="message"><strong>{name}</strong>{@render body()}</div>
    </div>
  {:else if kind === "shot"}
    <div class="frame">
      <PreviewMedia media={media.slice(0, 1)} segment={primary} layout="single" emptyLabel={t().photoPreview} emptyKind="image" />
    </div>
    {@render title()}
    <div class="byline">
      <PreviewAvatar identity={model.identity} size={24} />
      <strong>{name}</strong>
    </div>
    {@render body()}
  {:else if kind === "article"}
    {#if cover.length}<div class="cover"><PreviewMedia media={cover} segment={primary} layout="single" /></div>{/if}
    {@render title()}
    <div class="byline">
      <PreviewAvatar identity={model.identity} size={28} />
      <strong>{name}</strong><span>{time}</span>
    </div>
    {@render body()}
    <PreviewMedia media={media.slice(1)} segment={primary} />
  {:else}
    <div class="byline">
      <PreviewAvatar identity={model.identity} size={40} />
      <strong>{name}</strong><span>{time}</span>
    </div>
    {#if mediaFirst}<PreviewMedia {media} segment={primary} />{/if}
    {@render title()}
    {@render body()}
    {#if !mediaFirst}<PreviewMedia {media} segment={primary} />{/if}
    {#if card}<PreviewAttachment {card} segment={primary} {platform} />{/if}
  {/if}
</article>

<style>
  .network-preview {
    --native-fg: light-dark(#17191c, #f2f3f5);
    --native-muted: light-dark(#5c6470, #a3abb6);
    --native-border: light-dark(#dfe3e8, #33383f);
    --native-surface: light-dark(#fff, #17191d);
    --native-soft: light-dark(#eef1f4, #262a30);
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 0.75rem;
    width: min(100%, 38rem);
    border: 1px solid var(--native-border);
    border-radius: 0.75rem;
    background: var(--native-surface);
    color: var(--native-fg);
    padding: 1rem;
    font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
  }

  .compact {
    padding: 0.75rem;
  }

  h2,
  p {
    margin: 0;
    overflow-wrap: anywhere;
    text-align: start;
    unicode-bidi: plaintext;
  }

  h2 {
    font-size: 1.2rem;
    font-weight: 700;
    line-height: 1.3;
  }

  p {
    white-space: pre-wrap;
  }

  .words {
    font-size: 0.94rem;
    line-height: 1.55;
  }

  .byline {
    display: flex;
    align-items: center;
    gap: 0.55rem;
    min-width: 0;
    font-size: 0.85rem;
  }

  .byline strong {
    overflow: hidden;
    font-weight: 600;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .byline span {
    flex: none;
    color: var(--native-muted);
  }

  .article h2 {
    font-size: 1.6rem;
    line-height: 1.2;
  }

  .cover {
    margin: -1rem -1rem 0;
  }

  .compact .cover {
    margin: -0.75rem -0.75rem 0;
  }

  .cover :global(.media-tile),
  .cover :global(img) {
    max-height: 20rem;
    border-radius: 0.7rem 0.7rem 0 0;
    object-fit: cover;
  }

  .frame :global(:is(.media-tile, .empty-media)) {
    aspect-ratio: 4 / 3;
    border-radius: 0.5rem;
  }

  .chat {
    align-content: end;
    min-height: 11rem;
  }

  .ghost {
    height: 0.6rem;
    border-radius: 0.3rem;
    background: var(--native-soft);
  }

  .line {
    display: grid;
    grid-template-columns: 1.5rem minmax(0, 1fr);
    gap: 0.55rem;
  }

  .message strong {
    display: block;
    color: light-dark(#6b3fd4, #b79bff);
    font-size: 0.88rem;
    font-weight: 700;
    line-height: 1.5rem;
  }

  :global(.platform-kick) .message strong {
    color: light-dark(#1f7a0c, #53fc18);
  }
</style>
