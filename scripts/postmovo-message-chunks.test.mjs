import { describe, expect, it } from "bun:test";
import { groupMessages } from "../apps/web/message-chunks.ts";

const messages = "/app/src/lib/paraglide/messages";

function graphOf(modules) {
  return {
    ids: Object.keys(modules),
    info: (id) => {
      const module = modules[id];
      return module ? { code: module.code ?? null, importedIds: module.imports ?? [] } : null;
    },
  };
}

describe("groupMessages", () => {
  it("separates what the first pages need from the other shared messages", () => {
    const { first, shared } = groupMessages(
      graphOf({
        "/app/src/routes/login/+page.svelte": {
          code: "m.common_email()",
          imports: ["/app/src/lib/form.ts", `${messages}/_index.js`],
        },
        "/app/src/lib/form.ts": { code: "m.common_save(), m.only_form()" },
        "/app/src/routes/media/+page.svelte": { code: "m.common_save(), m.common_search()" },
        "/app/src/routes/links/+page.svelte": {
          code: "label: m.common_search, m.common_email(), m.only_links()",
        },
        [`${messages}/_index.js`]: {
          code: "export * from './common_search.js'",
          imports: [`${messages}/common_search.js`],
        },
        [`${messages}/common_email.js`]: { code: 'export const common_email = () => "Email"' },
        [`${messages}/common_save.js`]: { code: 'export const common_save = () => "Save"' },
        [`${messages}/common_search.js`]: { code: 'export const common_search = () => "Find"' },
        [`${messages}/only_form.js`]: { code: 'export const only_form = () => "Form"' },
        [`${messages}/only_links.js`]: { code: 'export const only_links = () => "Links"' },
      }),
    );

    // A message with one user stays in that user's own file.
    expect([...first].sort()).toEqual([
      `${messages}/common_email.js`,
      `${messages}/common_save.js`,
    ]);
    expect([...shared]).toEqual([`${messages}/common_search.js`]);
  });
});
