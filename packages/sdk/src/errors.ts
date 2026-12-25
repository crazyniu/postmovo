/**
 * Machine-readable error category on {@link PostMovoError.code}.
 */
export type PostMovoErrorCode =
  | "missing_config"
  | "unauthorized"
  | "payment_required"
  | "forbidden"
  | "not_found"
  | "conflict"
  | "validation"
  | "rate_limited"
  | "server"
  | "operation_failed"
  | "ambiguous"
  | "timeout"
  | "network";

/**
 * Fields accepted when constructing an {@link PostMovoError}.
 */
export interface PostMovoErrorOptions {
  status?: number | undefined;
  code?: PostMovoErrorCode | undefined;
  details?: unknown;
  retryAfterMs?: number | undefined;
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null;
}

function firstString(record: Record<string, unknown>, keys: string[]): string {
  for (const key of keys) {
    const value = record[key];
    if (typeof value === "string" && value.trim() !== "") return value;
  }
  return "";
}

/**
 * Extracts a human message from an API error body (`detail`, `message`, `error`, or `title`), else returns `fallback`.
 */
export function errorMessageFromBody(body: unknown, fallback: string): string {
  if (typeof body === "string") return body.slice(0, 300) || fallback;
  if (isRecord(body)) {
    const message = firstString(body, ["detail", "message", "error", "title"]);
    if (message !== "") return message;
  }
  return fallback;
}

/**
 * Maps an HTTP status to an {@link PostMovoErrorCode}. 400 and 422 map to `validation`; unmapped statuses map to `network`.
 */
export function inferCode(status: number | undefined, body: unknown): PostMovoErrorCode {
  if (status === 401) return "unauthorized";
  if (status === 402) return "payment_required";
  if (status === 403) return "forbidden";
  if (status === 404) return "not_found";
  if (status === 409) return "conflict";
  if (status === 422) return "validation";
  if (status === 400) {
    if (isRecord(body) && Array.isArray(body["issues"])) return "validation";
    return "validation";
  }
  if (status === 429) return "rate_limited";
  if (status !== undefined && status >= 500) return "server";
  return "network";
}

/**
 * Parses a `Retry-After` header in seconds into milliseconds, capped at 60 seconds. Returns `undefined` when absent or invalid.
 */
export function retryAfterMsFromHeaders(headers: Headers): number | undefined {
  const retryAfter = headers.get("retry-after");
  if (retryAfter === null) return undefined;
  const seconds = Number(retryAfter);
  if (!Number.isFinite(seconds) || seconds < 0) return undefined;
  return Math.min(seconds, 60) * 1000;
}

/**
 * What to do after an error: `never`, `after-delay`, `after-reconnect`, or `reconcile-first`.
 * `reconcile-first` means the request may have run, so read saved state before retrying.
 * @see {@link https://postmovo.com/docs/automate/sdk/reliability#handle-typed-errors}
 */
export type PostMovoRetryDisposition =
  | "never"
  | "after-delay"
  | "after-reconnect"
  | "reconcile-first";

/**
 * Maps an error code to its retry disposition. The mapping uses the code only, not the request method. For a write, `timeout` and `network` still return `after-delay`, but the write may already have run: read the saved state first and write again only if the change is missing.
 */
export function dispositionFor(code: PostMovoErrorCode): PostMovoRetryDisposition {
  switch (code) {
    case "rate_limited":
    case "server":
    case "timeout":
    case "network":
      return "after-delay";
    case "unauthorized":
      return "after-reconnect";
    case "ambiguous":
      return "reconcile-first";
    case "missing_config":
    case "payment_required":
    case "forbidden":
    case "not_found":
    case "conflict":
    case "validation":
    case "operation_failed":
      return "never";
  }
}

/**
 * Error thrown by every SDK call. Switch on `code` and `disposition`, not the message.
 * @example
 * try {
 *   await postmovo.posts.schedule(id, revision);
 * } catch (error) {
 *   if (error instanceof PostMovoError && error.code === "conflict") {
 *     // Re-read the post and reconcile its revision before retrying.
 *   }
 *   throw error;
 * }
 * @see {@link https://postmovo.com/docs/automate/sdk/reliability#handle-typed-errors}
 */
export class PostMovoError extends Error {
  /** HTTP status, when the error came from a response. */
  readonly status: number | undefined;
  /** Error category. Inferred from `status` when not given. */
  readonly code: PostMovoErrorCode;
  /** Parsed response body or extra context, when available. */
  readonly details: unknown;
  /** Server-requested wait in milliseconds, set on rate limits. */
  readonly retryAfterMs: number | undefined;

  constructor(message: string, options: PostMovoErrorOptions = {}) {
    super(message);
    this.name = "PostMovoError";
    this.status = options.status;
    this.code = options.code ?? inferCode(options.status, options.details);
    this.details = options.details;
    this.retryAfterMs = options.retryAfterMs;
  }

  /**
   * True for `rate_limited`, `server`, `timeout`, and `network`. A true value does not make a write safe to replay, and neither does `disposition`: after a lost write response, read the saved state first and write again only if the change is missing.
   */
  get retryable(): boolean {
    return (
      this.code === "rate_limited" ||
      this.code === "server" ||
      this.code === "timeout" ||
      this.code === "network"
    );
  }

  /** Retry guidance derived from `code`. */
  get disposition(): PostMovoRetryDisposition {
    return dispositionFor(this.code);
  }

  /** Serializable form for logs and job output. */
  toJSON(): {
    name: string;
    message: string;
    code: PostMovoErrorCode;
    status: number | undefined;
    retryAfterMs: number | undefined;
    disposition: PostMovoRetryDisposition;
    details: unknown;
  } {
    return {
      name: this.name,
      message: this.message,
      code: this.code,
      status: this.status,
      retryAfterMs: this.retryAfterMs,
      disposition: this.disposition,
      details: this.details,
    };
  }
}
