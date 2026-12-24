import { describe, expect, test } from "bun:test";

import contract from "../../../../../../../apps/web/openapi.json";
import { generatedActionRequestMappers } from "../../../../../nodes/PostMovo/v1/actions/generated/requestMappers";
import { buildPostMovoRequest } from "../../../../../nodes/PostMovo/v1/actions/mapper";
import { generatedDescriptionProperties } from "../../../../../nodes/PostMovo/v1/descriptions/generated/descriptions";

type Schema = {
  $ref?: string;
  type?: string | string[];
  required?: string[];
  properties?: Record<string, Schema>;
  additionalProperties?: boolean | Schema;
  items?: Schema;
};
type Operation = {
  parameters?: { name: string; in: string; required?: boolean }[];
  requestBody?: { content: { "application/json"?: { schema: Schema } } };
};

const paths = contract.paths as unknown as Record<string, Record<string, Operation>>;
const schemas = contract.components.schemas as unknown as Record<string, Schema>;

// What a request body gets wrong, as the server would see it.
function mistakes(value: unknown, schema: Schema, at: string): string[] {
  const known = schema.$ref ? schemas[schema.$ref.split("/").at(-1) ?? ""] : schema;
  if (Array.isArray(value)) {
    return value.flatMap((item, index) => mistakes(item, known.items ?? {}, `${at}[${index}]`));
  }
  const types = [known.type ?? []].flat();
  if (value === null || typeof value !== "object") {
    const kind = Number.isInteger(value) ? "integer" : typeof value;
    return types.length === 0 || types.includes(kind) ? [] : [`${at} is a ${kind}`];
  }
  if (types.length > 0 && !types.includes("object")) return [`${at} is an object`];
  const missing = (known.required ?? []).filter((name) => !(name in value));
  return [
    ...missing.map((name) => `${at}.${name} is missing`),
    ...Object.entries(value).flatMap(([name, entry]) => {
      const property = known.properties?.[name];
      if (property) return mistakes(entry, property, `${at}.${name}`);
      return known.additionalProperties === false ? [`${at}.${name} is unknown`] : [];
    }),
  ];
}

// Every field of an action filled in, the way a person would.
function filled(resource: string, operation: string): Map<string, unknown> {
  const examples: Record<string, unknown> = {
    variantsJson: '[{"social_account_id":"account-1","body":"Hello","settings":{}}]',
    targetsJson: '[{"url":"https://example.com/a","weight":1}]',
    advancedJson: '{"goal":"announce"}',
    accountIds: "account-1, account-2",
    mediaIds: "media-1, media-2",
    tags: "one, two",
  };
  const fields = generatedDescriptionProperties.filter(({ displayOptions }) => {
    const show = displayOptions?.show;
    return show?.resource?.includes(resource) && show.operation?.includes(operation);
  });
  return new Map(
    fields.map(({ name, type }) => {
      if (name in examples) return [name, examples[name]];
      if (type === "number") return [name, 3];
      if (type === "boolean") return [name, true];
      if (type === "options") return [name, "example"];
      return [
        name,
        type === "resourceLocator" ? { __rl: true, mode: "id", value: "id-1" } : "text",
      ];
    }),
  );
}

describe("PostMovo node against the API contract", () => {
  // Uploading a file is several requests of its own.
  for (const mapper of generatedActionRequestMappers.filter((action) => !action.synthetic)) {
    test(mapper.actionKey, () => {
      const [resource, operation] = mapper.actionKey.split(".");
      const values = filled(resource, operation);
      const { options } = buildPostMovoRequest({
        baseUrl: "https://example.com",
        mapper,
        itemIndex: 0,
        executionId: "run",
        parameters: { get: (name, fallback) => values.get(name) ?? fallback },
      });

      const entry = paths[mapper.path]?.[mapper.method.toLowerCase()];
      expect(entry).toBeDefined();
      expect(options.url).not.toContain("{");
      const query = (entry.parameters ?? []).filter((parameter) => parameter.in === "query");
      const names = query.map((parameter) => parameter.name);
      expect(Object.keys(options.qs ?? {}).filter((name) => !names.includes(name))).toEqual([]);
      const wanted = query.filter((parameter) => parameter.required).map(({ name }) => name);
      expect(wanted.filter((name) => !(name in (options.qs ?? {})))).toEqual([]);

      const body = entry.requestBody?.content["application/json"]?.schema;
      expect(body ? mistakes(options.body ?? {}, body, "body") : []).toEqual([]);
    });
  }
});
