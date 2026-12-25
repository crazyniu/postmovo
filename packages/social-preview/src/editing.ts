import { getContext, setContext, type Snippet } from "svelte";
import type { PreviewCard, PreviewSegment } from "./model";

/** What the page around a preview draws itself: its own controls on the link card. */
export interface PreviewEditing {
  card: Snippet<[PreviewCard, PreviewSegment, Snippet]>;
}

const editingContext = Symbol("social-preview-editing");

export function providePreviewEditing(resolve: () => PreviewEditing | undefined) {
  setContext(editingContext, resolve);
}

export function previewEditing(): () => PreviewEditing | undefined {
  return getContext<() => PreviewEditing | undefined>(editingContext) ?? (() => undefined);
}
