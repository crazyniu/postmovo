import type { IExecuteFunctions, IHttpRequestOptions, IN8nHttpFullResponse } from "n8n-workflow";
import { sleep } from "n8n-workflow";

import { shouldRetryPostMovo } from "../actions/mapper";
import { answerOf, headerOf, toPostMovoNodeError } from "../errors";

const credentialsType = "postMovoApi";

export async function postMovoApiRequest(
  context: IExecuteFunctions,
  options: IHttpRequestOptions,
  retry: { idempotency: string; maxAttempts?: number } = { idempotency: "none" },
): Promise<IN8nHttpFullResponse> {
  const maxAttempts = retry.maxAttempts ?? 3;
  let lastError: unknown;
  for (let attempt = 1; attempt <= maxAttempts; attempt += 1) {
    try {
      return (await context.helpers.httpRequestWithAuthentication.call(
        context,
        credentialsType,
        options,
      )) as IN8nHttpFullResponse;
    } catch (error) {
      lastError = error;
      const statusCode = answerOf(error)?.statusCode;
      if (
        attempt >= maxAttempts ||
        !shouldRetryPostMovo({
          method: options.method ?? "GET",
          statusCode,
          error,
          idempotency: retry.idempotency,
        })
      ) {
        throw toPostMovoNodeError(context.getNode(), error);
      }
      await delay(retryDelayMs(error, attempt));
    }
  }
  throw toPostMovoNodeError(context.getNode(), lastError);
}

function retryDelayMs(error: unknown, attempt: number): number {
  const retryAfter = headerOf(answerOf(error)?.headers, "retry-after");
  if (retryAfter) {
    const seconds = Number(retryAfter);
    if (Number.isFinite(seconds)) return Math.max(0, seconds * 1000);
    const date = Date.parse(retryAfter);
    if (Number.isFinite(date)) return Math.max(0, date - Date.now());
  }
  return Math.min(250 * 2 ** (attempt - 1), 2000);
}

function delay(ms: number) {
  return sleep(ms);
}
