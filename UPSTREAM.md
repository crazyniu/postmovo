# Upstream provenance

PostMovo is based on [OpenPost](https://github.com/getopenpost/openpost) v9.16.0,
original commit `2a7826346741fa3a758ea70364e4bb29f88a0802`.
The upstream license and notices are retained. Distributed under AGPL-3.0;
see [LICENSE](LICENSE). PostMovo modifications replace visible branding and
local entry points; they do not alter publishing behavior or support.
The upstream logo is retained for this preview. The original policy pages
are references for OpenPost's own service, not PostMovo's privacy terms.

Build the app with `bun install --frozen-lockfile`, `bun run build -- frontend`,
and `go build ./cmd/openpost` in `apps/server` (Go 1.27.5).
Build the static website with `bun run build -- public-site`.
For deployed network users the matching source is served at
https://postmovo.com/source/postmovo-source.tar.gz.
