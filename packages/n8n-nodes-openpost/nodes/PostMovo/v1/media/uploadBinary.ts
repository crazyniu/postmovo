import type {
  IDataObject,
  IExecuteFunctions,
  IHttpRequestOptions,
  IN8nHttpFullResponse,
} from "n8n-workflow";

import { idempotencyKey } from "../actions/idempotency";
import { postMovoApiRequest } from "../transport/postMovoApiRequest";
import { postMovoApiUrl } from "../transport/url";

export type BinaryUploadInput = {
  baseUrl: string;
  itemIndex: number;
  /** From `runName`. */
  run: string;
  workspaceId: string;
  binaryPropertyName: string;
  fileName?: string;
  mimeType?: string;
  altText?: string;
  retentionClass?: string;
  assetKind?: string;
  /** The person's own key; empty for one of this run. */
  idempotencyKey?: string;
};

export async function uploadBinaryMedia(
  context: IExecuteFunctions,
  input: BinaryUploadInput,
): Promise<unknown> {
  const item = context.getInputData()[input.itemIndex];
  const binary = item.binary?.[input.binaryPropertyName];
  if (!binary)
    throw new Error(`Input item has no binary property named ${input.binaryPropertyName}.`);

  const buffer = await context.helpers.getBinaryDataBuffer(
    input.itemIndex,
    input.binaryPropertyName,
  );
  const filename = input.fileName || binary.fileName || "postmovo-upload";
  const mimeType = input.mimeType || binary.mimeType || "application/octet-stream";
  const sessionBody: IDataObject = {
    workspace_id: input.workspaceId,
    filename,
    mime_type: mimeType,
    size: buffer.length,
    source: "upload",
    asset_kind: input.assetKind || "library",
    retention_class: input.retentionClass || "library",
  };
  if (input.altText) sessionBody.alt_text = input.altText;

  const session = await postMovoApiRequest(
    context,
    {
      method: "POST",
      url: postMovoApiUrl(input.baseUrl, "/media/upload-session"),
      headers: {
        Accept: "application/json",
        "Idempotency-Key": idempotencyKey(
          input.idempotencyKey,
          "media.uploadBinary",
          input.run,
          input.itemIndex,
          sessionBody,
        ),
      },
      body: sessionBody,
      json: true,
      returnFullResponse: true,
    },
    { idempotency: "required" },
  );

  const sessionBodyResult = session.body as MediaUploadSession;
  if (sessionBodyResult.deduped) return sessionBodyResult;

  const upload = sessionBodyResult.upload;
  if (!upload?.url) throw new Error("PostMovo did not return an upload target.");

  const completePath =
    sessionBodyResult.complete_url ||
    `/media/upload-session/${encodeURIComponent(sessionBodyResult.media_id)}/complete`;
  const completeUrl = completePath.startsWith("http")
    ? completePath
    : postMovoApiUrl(input.baseUrl, completePath.replace(/^\/api\/v1/, ""));
  const parsedCompleteUrl = new URL(completeUrl);
  const apiOrigin = new URL(postMovoApiUrl(input.baseUrl, "/")).origin;
  if (
    parsedCompleteUrl.origin !== apiOrigin ||
    parsedCompleteUrl.username ||
    parsedCompleteUrl.password ||
    !parsedCompleteUrl.pathname.startsWith("/api/v1/media/upload-session/") ||
    !parsedCompleteUrl.pathname.endsWith("/complete") ||
    parsedCompleteUrl.search ||
    parsedCompleteUrl.hash
  ) {
    throw new Error("PostMovo returned an invalid upload completion URL.");
  }

  // Local storage returns a path on the PostMovo origin, which needs the API
  // token; storage presigned URLs are absolute and must not receive it.
  const uploadUrl = new URL(upload.url, apiOrigin);
  const uploadsToPostMovo = uploadUrl.origin === apiOrigin;
  const uploadOptions: IHttpRequestOptions = {
    method: (upload.method || "PUT") as IHttpRequestOptions["method"],
    url: uploadsToPostMovo ? uploadUrl.href : upload.url,
    headers: upload.headers ?? {},
    body: buffer,
    returnFullResponse: true,
    json: false,
    sendCredentialsOnCrossOriginRedirect: false,
  };
  // The same bytes sent again to the same session change nothing.
  if (uploadsToPostMovo)
    await postMovoApiRequest(context, uploadOptions, { idempotency: "natural" });
  else await context.helpers.httpRequest(uploadOptions);

  const complete = (await postMovoApiRequest(
    context,
    {
      method: "POST",
      url: completeUrl,
      headers: {
        Accept: "application/json",
      },
      body: { workspace_id: input.workspaceId },
      json: true,
      returnFullResponse: true,
    },
    { idempotency: "natural" },
  )) as IN8nHttpFullResponse;
  return complete.body;
}

type MediaUploadSession = {
  media_id: string;
  complete_url: string;
  deduped: boolean;
  upload: {
    method: string;
    url: string;
    headers: IDataObject;
  };
};
