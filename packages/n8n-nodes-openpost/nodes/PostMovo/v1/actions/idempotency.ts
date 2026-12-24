import type { IExecuteFunctions } from "n8n-workflow";

type RunContext = Pick<IExecuteFunctions, "getContext" | "getWorkflowDataProxy">;

/**
 * Names one run of one node. n8n keeps the node's memory for the whole execution, so a
 * second try of the run has the same name and PostMovo answers with what it already made.
 * The execution's number would not do: it starts over in a new n8n, and every round of a
 * loop and every other node of the workflow shares it.
 */
export function runName(context: RunContext): string {
  const memory = context.getContext("node");
  memory.postMovoRun ??= `${Date.now().toString(36)}${Math.random().toString(36).slice(2)}`;
  return `${memory.postMovoRun}:${context.getWorkflowDataProxy(0).$runIndex}`;
}

/** The person's own key, or one that repeats only for the same request of the same item and run. */
export function idempotencyKey(
  explicit: unknown,
  actionKey: string,
  run: string,
  itemIndex: number,
  request: unknown,
): string {
  const value = String(explicit ?? "").trim();
  if (value) return value;
  return `n8n:${actionKey}:${fingerprint(JSON.stringify([run, itemIndex, request]))}`;
}

// Two 32-bit halves (cyrb53). Verified nodes may not load a crypto module.
function fingerprint(text: string): string {
  let high = 0xdeadbeef;
  let low = 0x41c6ce57;
  for (let index = 0; index < text.length; index += 1) {
    const code = text.charCodeAt(index);
    high = Math.imul(high ^ code, 2654435761);
    low = Math.imul(low ^ code, 1597334677);
  }
  high = Math.imul(high ^ (high >>> 16), 2246822507) ^ Math.imul(low ^ (low >>> 13), 3266489909);
  low = Math.imul(low ^ (low >>> 16), 2246822507) ^ Math.imul(high ^ (high >>> 13), 3266489909);
  return [high, low].map((half) => (half >>> 0).toString(16).padStart(8, "0")).join("");
}
