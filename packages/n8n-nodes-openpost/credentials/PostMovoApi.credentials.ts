import type {
  IAuthenticateGeneric,
  ICredentialTestRequest,
  ICredentialType,
  INodeProperties,
} from "n8n-workflow";

export class PostMovoApi implements ICredentialType {
  name = "postMovoApi";
  displayName = "PostMovo API";
  icon = "file:postmovo.svg" as const;
  documentationUrl = "https://postmovo.com/docs/automate/authentication";
  genericAuth = true;
  supportedNodes = ["postMovo"];
  httpRequestNode = {
    name: "PostMovo API",
    docsUrl: "https://postmovo.com/docs/automate/authentication",
    apiBaseUrlPlaceholder: "https://api.postmovo.com/v1",
  };

  properties: INodeProperties[] = [
    {
      displayName: "Base URL",
      name: "baseUrl",
      type: "string",
      default: "https://api.postmovo.com",
      placeholder: "https://api.postmovo.com",
      required: true,
      description:
        "Address of the PostMovo API without a path. In Docker, localhost means the n8n container.",
    },
    {
      displayName: "API Token",
      name: "apiToken",
      type: "string",
      typeOptions: { password: true },
      default: "",
      required: true,
      description:
        "Use a workspace-bound api:write token for workflows that publish or mutate data.",
    },
  ];

  authenticate: IAuthenticateGeneric = {
    type: "generic",
    properties: {
      headers: {
        Authorization: "=Bearer {{$credentials.apiToken}}",
      },
    },
  };

  test: ICredentialTestRequest = {
    request: {
      method: "GET",
      url: "={{$credentials.baseUrl.replace(/\\/+$/, '') + '/api/v1/workspaces'}}",
    },
  };
}
