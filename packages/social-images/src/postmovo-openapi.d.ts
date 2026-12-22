export type PostmovoReferenceGroup = {
  name: string;
  description: string;
  operations: string[];
};

export declare const postmovoReferenceGroups: PostmovoReferenceGroup[];

/** The customer-facing copy of an OpenAPI document. */
export declare function postmovoPublicOpenAPI<T extends Record<string, unknown>>(spec: T): T;
