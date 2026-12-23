#!/usr/bin/env bash
# Builds every download of a CLI release with its checksum:
#   scripts/build-cli-release.sh <version> <output directory>
# The names are the ones `packages/cli` and `apps/marketing/static/install.*` ask for.
set -euo pipefail

version=${1:?version, for example 1.0.0}
out=${2:?output directory}
[[ $version =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || {
  echo "Not a version: $version" >&2
  exit 1
}
mkdir -p "$out"
out=$(cd "$out" && pwd)
cd "$(dirname "${BASH_SOURCE[0]}")/../apps/cli"

for target in linux/amd64 linux/arm64 darwin/arm64 darwin/amd64 windows/amd64; do
  os=${target%/*} arch=${target#*/}
  for name in postmovo postmovo-mcp; do
    asset="$name-$os-$arch"
    if [[ $os == windows ]]; then asset="$asset.exe"; fi
    CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath \
      -ldflags "-s -w -X main.version=$version" -o "$out/$asset" "./cmd/$name"
    (cd "$out" && sha256sum "$asset" >"$asset.sha256")
  done
done
ls -l "$out"
