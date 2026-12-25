// PostMovo fork: the public API reference and the downloadable OpenAPI document list only the
// operations a customer can call with an API key, for the features PostMovo sells. Upstream's
// spec (apps/web/openapi.json) stays complete for the app, the SDK and the contract checks.

/** Reference groups in reader order. Each maps operation IDs to the group they appear in. */
export const postmovoReferenceGroups = [
  {
    name: "Workspaces",
    description:
      "The workspaces your key can reach, and how far its requests are from your limits.",
    operations: ["list-workspaces", "get-api-usage"],
  },
  {
    name: "Channels",
    description: "Connected channels and the publishing options each one offers.",
    operations: [
      "list-accounts",
      "get-account-destination-options",
      "get-provider-readiness",
      "lookup-account-mentions",
      "pause-channel-queue",
      "resume-channel-queue",
    ],
  },
  {
    name: "Posts",
    description: "Create, schedule, publish and inspect posts and their per-channel versions.",
    operations: [
      "list-publications",
      "create-publication",
      "get-publication",
      "update-publication",
      "delete-publication",
      "validate-publication",
      "upsert-publication-renditions",
      "queue-publication",
      "schedule-publication",
      "publish-publication-now",
      "cancel-publication",
      "retry-failed-publication-renditions",
      "retry-publication-rendition",
      "list-publication-events",
      "list-assigned-publication-reviews",
    ],
  },
  {
    name: "Queue",
    description: "Posting times, free slots and paused queues.",
    operations: [
      "list-posting-schedules",
      "create-posting-schedule",
      "update-posting-schedule",
      "delete-posting-schedule",
      "get-next-available-slot",
      "list-channel-free-slots",
      "list-channel-queue-counts",
      "list-queue-pauses",
      "get-channel-queue-settings",
      "update-channel-queue-settings",
    ],
  },
  {
    name: "Ideas",
    description: "Ideas and the columns of the Ideas board.",
    operations: [
      "list-scratchpad",
      "create-scratchpad-item",
      "get-scratchpad-item",
      "update-scratchpad-item",
      "delete-scratchpad-item",
      "create-scratchpad-draft",
      "get-idea-board",
      "create-idea-group",
      "update-idea-group",
      "delete-idea-group",
      "place-ideas",
    ],
  },
  {
    name: "Tags",
    description: "Labels shared by posts and ideas.",
    operations: [
      "list-tags",
      "create-tag",
      "update-tag",
      "delete-tag",
      "list-tag-assignments",
      "set-publication-tags",
      "set-idea-tags",
    ],
  },
  {
    name: "Media",
    description: "Upload images and videos, then attach them to posts.",
    operations: [
      "create-media-upload-session",
      "sign-media-upload-session-parts",
      "complete-media-upload-session",
      "abort-media-upload-session",
      "list-media",
      "update-media",
      "delete-media",
      "prepare-media-image",
      "get-media-usage",
    ],
  },
  {
    name: "Analytics",
    description: "Post and channel results.",
    operations: [
      "get-analytics-overview",
      "get-publication-analytics",
      "export-analytics",
      "refresh-analytics",
    ],
  },
  {
    name: "Comments",
    description: "Read and answer comments on your posts.",
    operations: [
      "list-engagement",
      "get-engagement-item",
      "queue-engagement-action",
      "mark-engagement-read",
      "set-engagement-state",
    ],
  },
  {
    name: "Webhooks",
    description: "Signed notifications when posts change.",
    operations: [
      "list-webhooks",
      "create-webhook",
      "update-webhook",
      "delete-webhook",
      "test-webhook",
      "renew-webhook-secret",
      "list-webhook-deliveries",
      "get-webhook-delivery",
      "resend-webhook-delivery",
    ],
  },
  {
    name: "Webhooks for apps",
    description: "Events for an app that people connect to their PostMovo account.",
    operations: [
      "create-external-webhook",
      "list-external-webhooks",
      "delete-external-webhook",
      "list-external-webhook-deliveries",
    ],
  },
  {
    name: "Connect links",
    description: "Links that let someone connect a channel to your workspace.",
    operations: [
      "create-connect-link",
      "list-connect-links",
      "get-connect-link",
      "revoke-connect-link",
    ],
  },
  {
    name: "Jobs",
    description: "Background work such as uploads and publishing attempts.",
    operations: ["list-jobs", "get-job"],
  },
];

// Fields that belong to features PostMovo does not sell (editors, stock media, voice profiles)
// or to instance administrators. The API still accepts them; the public
// reference leaves them out.
const hiddenSchemaProperties = {
  CreateMediaUploadSessionInputBody: [
    "asset_kind",
    "design_document_id",
    "design_page_id",
    "project_asset_id",
    "source",
    "stock_provenance",
  ],
  CreateMediaUploadSessionResponse: ["project_asset_id"],
  MediaListItem: ["design_document_id", "design_page_id"],
  MediaUploadResult: ["design_document_id", "design_page_id"],
  PublicationMutationActionInputBody: ["execution_intent"],
  ScratchpadInput: ["voice_profile_id"],
  ScratchpadItem: ["voice_profile_id"],
};

const methods = new Set(["get", "put", "post", "delete", "patch", "head", "options", "trace"]);

function collectRefs(value, refs) {
  if (Array.isArray(value)) {
    for (const item of value) collectRefs(item, refs);
  } else if (value && typeof value === "object") {
    for (const [key, entry] of Object.entries(value)) {
      if (key === "$ref" && typeof entry === "string") refs.add(entry);
      else collectRefs(entry, refs);
    }
  }
}

function operationGroups() {
  const groupOf = new Map();
  for (const group of postmovoReferenceGroups) {
    for (const id of group.operations) groupOf.set(id, group.name);
  }
  return groupOf;
}

/** The listed operations of one path item, regrouped, or undefined when none is listed. */
function publicPathItem(item, groupOf, found) {
  const kept = {};
  for (const [method, operation] of Object.entries(item)) {
    const group = methods.has(method) ? groupOf.get(operation?.operationId) : undefined;
    if (!group) continue;
    found.add(operation.operationId);
    kept[method] = { ...operation, tags: [group], security: [{ bearerAuth: [] }] };
  }
  if (Object.keys(kept).length === 0) return undefined;
  const shared = Object.fromEntries(Object.entries(item).filter(([key]) => !methods.has(key)));
  return { ...shared, ...kept };
}

function publicPaths(spec) {
  const groupOf = operationGroups();
  const found = new Set();
  const paths = {};
  for (const [route, item] of Object.entries(spec.paths ?? {})) {
    const kept = publicPathItem(item, groupOf, found);
    if (kept) paths[route] = kept;
  }
  const missing = [...groupOf.keys()].filter((id) => !found.has(id));
  if (missing.length > 0) {
    throw new Error(
      `OpenAPI operations listed for the public reference are missing: ${missing.join(", ")}`,
    );
  }
  return paths;
}

function componentRef(kind, name) {
  return `#/components/${kind}/${name.replaceAll("~", "~0").replaceAll("/", "~1")}`;
}

function reachableRefs(paths, components) {
  const reachable = new Set();
  const queue = new Set();
  collectRefs(paths, queue);
  while (queue.size > 0) {
    const [ref] = queue;
    queue.delete(ref);
    if (reachable.has(ref)) continue;
    reachable.add(ref);
    const match = /^#\/components\/([^/]+)\/(.+)$/u.exec(ref);
    const target = match
      ? components[match[1]]?.[match[2].replaceAll("~1", "/").replaceAll("~0", "~")]
      : undefined;
    if (target) collectRefs(target, queue);
  }
  return reachable;
}

/** The components reachable from the kept operations, with bearer authentication only. */
function publicComponents(spec, paths) {
  const schemes = spec.components?.securitySchemes ?? {};
  const components = {
    ...spec.components,
    securitySchemes: schemes.bearerAuth ? { bearerAuth: schemes.bearerAuth } : {},
  };
  const reachable = reachableRefs(paths, components);
  for (const [kind, entries] of Object.entries(components)) {
    if (kind === "securitySchemes" || !entries || typeof entries !== "object") continue;
    components[kind] = Object.fromEntries(
      Object.entries(entries).filter(([name]) => reachable.has(componentRef(kind, name))),
    );
  }
  return components;
}

function withoutProperties(schema, hidden) {
  return {
    ...schema,
    properties: Object.fromEntries(
      Object.entries(schema.properties).filter(([key]) => !hidden.includes(key)),
    ),
    ...(schema.required
      ? { required: schema.required.filter((key) => !hidden.includes(key)) }
      : {}),
  };
}

/**
 * Returns the customer-facing copy of an OpenAPI document: the listed operations regrouped
 * under PostMovo's names, bearer authentication only, and only the components they use.
 * Throws when a listed operation is missing, so a renamed operation cannot vanish quietly.
 */
export function postmovoPublicOpenAPI(spec) {
  const paths = publicPaths(spec);
  const components = publicComponents(spec, paths);
  for (const [name, hidden] of Object.entries(hiddenSchemaProperties)) {
    const schema = components.schemas?.[name];
    if (schema?.properties) components.schemas[name] = withoutProperties(schema, hidden);
  }

  return {
    ...spec,
    info: {
      ...spec.info,
      title: "PostMovo API",
      description:
        "Schedule and publish posts, upload media, manage your queue, ideas and tags, and read results in your PostMovo account.",
    },
    // Customers call the hosted service; the relative instance address is for self-hosting.
    servers: [{ description: "PostMovo", url: "https://api.postmovo.com/v1" }],
    security: [{ bearerAuth: [] }],
    tags: postmovoReferenceGroups.map(({ name, description }) => ({ name, description })),
    paths,
    components,
  };
}
