import type {
  IExecuteFunctions,
  IDataObject,
  INodeExecutionData,
  INodeType,
  INodeTypeDescription,
} from "n8n-workflow";
import { NodeConnectionTypes, NodeOperationError } from "n8n-workflow";

import { generatedDescriptionProperties } from "./descriptions/generated/descriptions";
import { parameterValue } from "./actions/dateTime";
import { runName } from "./actions/idempotency";
import {
  buildPostMovoRequest,
  extractResult,
  findRequestMapper,
  nextCursorFromHeaders,
  normalizeNodeValue,
  resultTotal,
  retrySafety,
} from "./actions/mapper";
import { withLatestRevision } from "./actions/revision";
import { toPostMovoNodeError } from "./errors";
import { uploadBinaryMedia } from "./media/uploadBinary";
import { listSearch } from "./methods/listSearch";
import { postMovoApiRequest } from "./transport/postMovoApiRequest";
import { normalizePostMovoBaseUrl } from "./transport/url";

export class PostMovoV1 implements INodeType {
  description: INodeTypeDescription = {
    displayName: "PostMovo",
    name: "postMovo",
    icon: { light: "file:postmovo.svg", dark: "file:postmovo.dark.svg" },
    group: ["output"],
    version: 1,
    // Also offers the node to n8n's AI Agent. The person who builds the workflow picks
    // the action, so an agent that may draft cannot publish by itself.
    usableAsTool: true,
    subtitle: '={{$parameter["resource"] + ": " + $parameter["operation"]}}',
    description: "Publish, schedule, and inspect PostMovo posts.",
    defaults: {
      name: "PostMovo",
    },
    inputs: [NodeConnectionTypes.Main],
    outputs: [NodeConnectionTypes.Main],
    credentials: [
      {
        name: "postMovoApi",
        required: true,
      },
    ],
    properties: [
      ...generatedDescriptionProperties,
      {
        displayName: "Return All",
        name: "returnAll",
        type: "boolean",
        default: false,
        description: "Whether to return all results or only up to a given limit",
        displayOptions: {
          show: {
            operation: ["getMany", "getEvents"],
          },
        },
      },
    ],
  };

  methods = {
    listSearch,
  };

  async execute(this: IExecuteFunctions): Promise<INodeExecutionData[][]> {
    const items = this.getInputData();
    const credentials = await this.getCredentials<{ baseUrl: string }>("postMovoApi");
    const baseUrl = normalizePostMovoBaseUrl(credentials.baseUrl);
    const run = runName(this);
    const output: INodeExecutionData[] = [];

    for (let itemIndex = 0; itemIndex < items.length; itemIndex += 1) {
      const resource = String(this.getNodeParameter("resource", itemIndex));
      const operation = String(this.getNodeParameter("operation", itemIndex));
      try {
        if (resource === "media" && operation === "uploadBinary") {
          const result = await uploadBinaryMedia(this, {
            baseUrl,
            itemIndex,
            run,
            idempotencyKey: optionalString(this.getNodeParameter("idempotencyKey", itemIndex, "")),
            workspaceId: String(
              normalizeNodeValue(this.getNodeParameter("workspaceId", itemIndex)),
            ),
            binaryPropertyName: String(
              this.getNodeParameter("binaryPropertyName", itemIndex, "data"),
            ),
            fileName: optionalString(this.getNodeParameter("fileName", itemIndex, "")),
            mimeType: optionalString(this.getNodeParameter("mimeType", itemIndex, "")),
            altText: optionalString(this.getNodeParameter("altText", itemIndex, "")),
            retentionClass: optionalString(
              this.getNodeParameter("retentionClass", itemIndex, "library"),
            ),
            assetKind: optionalString(this.getNodeParameter("assetKind", itemIndex, "library")),
          });
          output.push({ json: asDataObject(result), pairedItem: { item: itemIndex } });
          continue;
        }

        const mapper = findRequestMapper(resource, operation);
        const parameters = await withLatestRevision(this, mapper, {
          baseUrl,
          itemIndex,
          run,
          parameters: {
            get: (name: string, fallback?: unknown) =>
              parameterValue(
                name,
                this.getNodeParameter(name, itemIndex, fallback),
                this.getTimezone(),
              ),
          },
        });
        let cursor = "";
        let offset = 0;
        let hasNextPage = true;
        const seenCursors = new Set<string>();
        const returnAll = Boolean(this.getNodeParameter("returnAll", itemIndex, false));
        do {
          const request = buildPostMovoRequest({
            baseUrl,
            mapper,
            itemIndex,
            run,
            cursor,
            offset,
            parameters,
          });
          const response = await postMovoApiRequest(this, request.options, {
            idempotency: retrySafety(mapper),
          });
          const results = extractResult(response.body, mapper.result);
          for (const result of results) {
            output.push({ json: asDataObject(result), pairedItem: { item: itemIndex } });
          }
          hasNextPage = false;
          if (returnAll && mapper.pagination?.style === "cursor") {
            cursor = nextCursorFromHeaders(
              response.headers as Record<string, unknown> | undefined,
              mapper.pagination.next_cursor_header,
            );
            if (cursor && seenCursors.has(cursor)) {
              throw new NodeOperationError(
                this.getNode(),
                "PostMovo returned the same pagination cursor twice",
              );
            }
            if (cursor) seenCursors.add(cursor);
            hasNextPage = cursor !== "";
          } else if (returnAll && mapper.pagination?.style === "offset") {
            offset += results.length;
            const total = resultTotal(response.body, mapper.pagination.total_path);
            hasNextPage = results.length > 0 && total !== undefined && offset < total;
          }
        } while (hasNextPage);
      } catch (error) {
        if (!this.continueOnFail()) throw toPostMovoNodeError(this.getNode(), error);
        output.push({
          json: { error: error instanceof Error ? error.message : String(error) },
          pairedItem: { item: itemIndex },
        });
      }
    }

    return [output];
  }
}

function optionalString(value: unknown): string | undefined {
  const text = String(normalizeNodeValue(value) ?? "").trim();
  return text || undefined;
}

function asDataObject(value: unknown): IDataObject {
  if (value && typeof value === "object" && !Array.isArray(value)) return value as IDataObject;
  return { value: value as IDataObject[string] };
}
