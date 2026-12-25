// Shared account monogram rule (issue #400).
//
// DOM-free and framework-free on purpose: the web account avatar and the
// native avatar adapter both import this module, and the preview package and
// the Go text-card renderer mirror the rule in their own owners. Keep it
// dependency-free so React Native can consume it without DOM or Svelte.
//
// Rule: first and last word initials for multi-word names, otherwise the
// first two characters of the single word, uppercased. Only letters and
// numbers count: "☕ Coffee (EU)" is "CE". A name without any gives its first
// sign. A blank display name falls back to the handle; a blank handle falls
// back to "?".

function initialsOf(value: string): string | null {
  const normalized = value.trim().replace(/^@+/, "");
  if (!normalized) return null;
  const words = normalized
    .split(/\s+/)
    .map((word) => word.match(/[\p{L}\p{N}]/gu) ?? [])
    .filter((letters) => letters.length > 0);
  const first = words[0];
  if (!first) return Array.from(normalized)[0];
  const last = words.at(-1);
  const letters = last && last !== first ? [first[0], last[0]] : first.slice(0, 2);
  return letters.join("").toUpperCase();
}

export function monogramFor(displayName: string, handle?: string | null): string {
  return initialsOf(displayName) ?? initialsOf(handle ?? "") ?? "?";
}
