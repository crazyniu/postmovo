import type { InvalidateQueryFilters } from "@tanstack/query-core";

export interface QueryCachePlan {
  readonly invalidate: readonly InvalidateQueryFilters[];
}
