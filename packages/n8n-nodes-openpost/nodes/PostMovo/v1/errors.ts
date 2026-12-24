import type { INode } from "n8n-workflow";
import { NodeApiError, NodeOperationError } from "n8n-workflow";

export type PostMovoAnswer = {
  statusCode?: number;
  headers: Record<string, unknown>;
  body?: unknown;
};

type RawAnswer = {
  statusCode?: number;
  status?: number;
  headers?: Record<string, unknown>;
  body?: unknown;
  data?: unknown;
};

/**
 * The answer an error carries. n8n wraps the error of its HTTP client, and that
 * client calls the status and the body by other names.
 */
export function answerOf(error: unknown): PostMovoAnswer | undefined {
  let current = error as { response?: RawAnswer; cause?: unknown } | null | undefined;
  for (let depth = 0; current && typeof current === "object" && depth < 5; depth += 1) {
    const { response } = current;
    if (response && typeof response === "object") {
      return {
        statusCode: response.statusCode ?? response.status,
        headers: response.headers ?? {},
        body: parsed(response.body ?? response.data),
      };
    }
    current = current.cause as typeof current;
  }
  return undefined;
}

export function headerOf(headers: Record<string, unknown> | undefined, name: string): string {
  const entry = Object.entries(headers ?? {}).find(([key]) => key.toLowerCase() === name);
  const value = Array.isArray(entry?.[1]) ? entry[1][0] : entry?.[1];
  return String(value ?? "");
}

export function formatPostMovoError(error: unknown): string {
  const answer = answerOf(error);
  const requestId = headerOf(answer?.headers, "x-request-id");
  const status = answer?.statusCode ? `HTTP ${answer.statusCode}` : "PostMovo request failed";
  const message =
    reasonIn(answer?.body) || (error instanceof Error ? error.message : String(error));
  return requestId ? `${status}: ${message} (X-Request-ID: ${requestId})` : `${status}: ${message}`;
}

const reported = new WeakSet<object>();

export function toPostMovoNodeError(
  node: INode,
  error: unknown,
): NodeApiError | NodeOperationError {
  if (error instanceof Error && reported.has(error)) return error as NodeApiError;
  const answer = answerOf(error);
  const message = formatPostMovoError(error);
  const problem = answer
    ? new NodeApiError(node, answer as never, {
        message,
        httpCode: answer.statusCode ? String(answer.statusCode) : undefined,
      })
    : new NodeOperationError(node, message);
  reported.add(problem);
  return problem;
}

// The sentence says what is wrong; for a request that does not fit the format,
// the reasons stand in a list beside it.
function reasonIn(body: unknown): string {
  if (!body || typeof body !== "object") return "";
  const { detail, title, errors } = body as { detail?: string; title?: string; errors?: unknown };
  const sentence = String(detail || title || "");
  if (!Array.isArray(errors)) return sentence;
  const reasons = (errors as { message?: string; location?: string }[])
    .slice(0, 3)
    .map(({ location, message }) => [location, message].filter(Boolean).join(": "))
    .filter(Boolean);
  return [sentence, reasons.join("; ")].filter(Boolean).join(" - ");
}

function parsed(body: unknown): unknown {
  if (typeof body !== "string") return body;
  try {
    return JSON.parse(body);
  } catch {
    return undefined;
  }
}
