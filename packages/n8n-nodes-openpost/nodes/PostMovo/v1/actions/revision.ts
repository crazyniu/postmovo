import type { IExecuteFunctions } from "n8n-workflow";

import { postMovoApiRequest } from "../transport/postMovoApiRequest";
import {
  buildPostMovoRequest,
  findRequestMapper,
  retrySafety,
  type ParameterReader,
} from "./mapper";

/**
 * Reads the post's latest revision when the workflow left Expected Revision at 0. A
 * workflow that names a revision is still refused when someone changed the post since.
 */
export async function withLatestRevision(
  context: IExecuteFunctions,
  action: ReturnType<typeof findRequestMapper>,
  request: { baseUrl: string; itemIndex: number; run: string; parameters: ParameterReader },
): Promise<ParameterReader> {
  const { parameters } = request;
  const fields: readonly { name: string }[] = action.fields;
  if (!fields.some(({ name }) => name === "expectedRevision")) return parameters;
  if (Number(parameters.get("expectedRevision", 0))) return parameters;

  const mapper = findRequestMapper("post", "get");
  const { options } = buildPostMovoRequest({ ...request, mapper });
  const response = await postMovoApiRequest(context, options, { idempotency: retrySafety(mapper) });
  const { revision } = response.body as { revision: number };
  return {
    get: (name, fallback) =>
      name === "expectedRevision" ? revision : parameters.get(name, fallback),
  };
}
