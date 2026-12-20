import { defineConfig } from "fumadocs-mdx/config";
import { remarkPostmovoDocs } from "./lib/postmovo-docs";

export default defineConfig({
  mdxOptions: {
    // PostMovo: listed plugins run after heading ids are assigned and before the search index.
    remarkPlugins: [remarkPostmovoDocs],
    rehypeCodeOptions: {
      tokenizeTimeLimit: 0,
      addLanguageClass: true,
    },
  },
});
