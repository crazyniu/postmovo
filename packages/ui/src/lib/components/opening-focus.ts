import { tabbable } from "tabbable";

export function preserveOpeningFocus(
  event: Event,
  getContent: () => HTMLElement | null,
  onOpenAutoFocus?: (event: Event) => void,
  {
    trapFocus = false,
    pick = (content) =>
      tabbable(content, { includeContainer: false, getShadowRoot: true })[0] ?? content,
  }: {
    trapFocus?: boolean;
    /** Which part of the opened layer takes the focus: its first control. */
    pick?: (content: HTMLElement) => HTMLElement | SVGElement;
  } = {},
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
    pick(content).focus();
  });
}

/** A form starts in its first field; anything else that opens is read from its top. */
export function firstField(content: HTMLElement): HTMLElement {
  const body = content.querySelector<HTMLElement>('[data-slot="drawer-body"]') ?? content;
  const first = tabbable(body, { includeContainer: false })[0];
  return first instanceof HTMLInputElement || first instanceof HTMLTextAreaElement
    ? first
    : content;
}
