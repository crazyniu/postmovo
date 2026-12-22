import { mkdir, readFile, writeFile } from "node:fs/promises";
import path from "node:path";
import { fileURLToPath } from "node:url";
// PostMovo fork: the docs publish only the operations customers can call with an API key.
import { postmovoPublicOpenAPI } from "../packages/social-images/src/postmovo-openapi.js";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const source = path.join(root, "apps/web", "openapi.json");
const targets = [
  path.join(root, "apps/docs", ".generated", "openapi.json"),
  path.join(root, "apps/docs", "public", "openapi.json"),
];

const published = JSON.stringify(
  postmovoPublicOpenAPI(JSON.parse(await readFile(source, "utf8"))),
  null,
  "\t",
);
for (const target of targets) {
  await mkdir(path.dirname(target), { recursive: true });
  await writeFile(target, published + "\n");
  console.log(`Synced OpenAPI spec -> ${path.relative(root, target)}`);
}
