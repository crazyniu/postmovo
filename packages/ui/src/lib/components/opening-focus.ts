import { tabbable } from "tabbable";

export function preserveOpeningFocus(
  event: Event,
  getContent: () => HTMLElement | null,
  onOpenAutoFocus?: (event: Event) => void,
  { trapFocus = false }: { trapFocus?: boolean } = {},
) {
  onOpenAutoFocus?.(event);
  if (event.defaultPrevented) return;
  event.preventDefault();
  const previousFocus = document.activeElement;
  // Bits defers opening focus to a frame, and the content is bound only after
  // this event. A choice made before that frame must keep focus instead of
  // being reset to the first control.
  requestAnimationFrame(() => {
    const content = getContent();
    if (!content?.isConnected || content.dataset.state !== "open") return;
    const active = content.ownerDocument.activeElement;
    if (content.contains(active)) return;
    // Closing a menu can restore outside focus while its dialog opens.
    // Trapped surfaces must still move focus inside after that restoration.
    // The press that opens a layer focuses its own trigger last, which is no choice either.
    const opener = active?.getAttribute("aria-controls") === content.id;
    if (!trapFocus && !opener && active !== previousFocus) return;
    const first = tabbable(content, { includeContainer: false, getShadowRoot: true })[0];
    (first ?? content).focus();
  });
}
