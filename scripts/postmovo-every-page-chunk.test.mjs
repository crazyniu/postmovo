import assert from "node:assert/strict";
import test from "node:test";

import { staticClosure } from "../apps/web/every-page-chunk.ts";

const messages = "/web/src/lib/paraglide/messages";
const modules = {
  "/web/src/routes/+layout.svelte": {
    code: "m.common_close(); m.common_retry;",
    importedIds: ["/web/src/lib/auth.ts", `${messages}.js`],
  },
  "/web/src/lib/auth.ts": { code: "", importedIds: ["/web/src/lib/http.ts"] },
  "/web/src/lib/http.ts": { code: "", importedIds: ["/web/src/lib/auth.ts"] },
  "/web/src/lib/calendar.ts": { code: "", importedIds: [] },
  [`${messages}.js`]: { code: "", importedIds: [`${messages}/_index.js`] },
  [`${messages}/_index.js`]: {
    code: "",
    importedIds: [`${messages}/a1.js`, `${messages}/b2.js`, `${messages}/c3.js`],
  },
  [`${messages}/a1.js`]: { code: "export const common_close = () => {}", importedIds: [] },
  [`${messages}/b2.js`]: { code: "export const common_retry = () => {}", importedIds: [] },
  [`${messages}/c3.js`]: { code: "export const calendar_next = () => {}", importedIds: [] },
};

test("the shared file takes what the layout imports and only the messages it names", () => {
  const closure = staticClosure(["/web/src/routes/+layout.svelte"], {
    ids: Object.keys(modules),
    info: (id) => modules[id] ?? null,
  });
  assert.deepEqual(
    [...closure].toSorted(),
    [
      "/web/src/lib/auth.ts",
      "/web/src/lib/http.ts",
      `${messages}.js`,
      `${messages}/_index.js`,
      `${messages}/a1.js`,
      `${messages}/b2.js`,
      "/web/src/routes/+layout.svelte",
    ].toSorted(),
  );
});
