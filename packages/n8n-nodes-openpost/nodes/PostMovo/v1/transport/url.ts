import type { INode } from "n8n-workflow";
import { NodeOperationError } from "n8n-workflow";

const urlValidationNode = {
  name: "PostMovo",
  type: "postMovo",
  typeVersion: 1,
  position: [0, 0],
  parameters: {},
} as unknown as INode;

export function normalizePostMovoBaseUrl(input: unknown): string {
  const raw = String(input ?? "").trim();
  if (!raw)
    throw urlError("Enter the address of the PostMovo API, for example https://api.postmovo.com.");
  if (!/^https?:\/\//i.test(raw)) {
    throw urlError("PostMovo Base URL must include http:// or https://.");
  }

  let url: URL;
  try {
    url = new URL(raw);
  } catch {
    throw urlError("PostMovo Base URL is not a valid URL.");
  }

  const pathname = url.pathname.replace(/\/+$/, "");
  if (pathname === "/api" || pathname === "/api/v1") {
    throw urlError("Enter the PostMovo origin without /api or /api/v1.");
  }
  if (pathname && pathname !== "/") {
    throw urlError("Enter only the PostMovo origin, not an API path.");
  }

  url.pathname = "";
  url.search = "";
  url.hash = "";
  return url.toString().replace(/\/$/, "");
}

export function postMovoApiUrl(baseUrl: string, apiPath: string): string {
  const path = apiPath.startsWith("/") ? apiPath : `/${apiPath}`;
  return `${normalizePostMovoBaseUrl(baseUrl)}/api/v1${path}`;
}

function urlError(message: string): NodeOperationError {
  return new NodeOperationError(urlValidationNode, message);
}
