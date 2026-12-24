#!/bin/sh
# Installs the PostMovo command-line tool on Linux and macOS:
#   curl -fsSL https://postmovo.com/install.sh | sh
set -eu

# Kept equal to packages/cli/package.json by scripts/postmovo-cli-release.test.mjs.
VERSION="1.1.0"
DOWNLOADS="https://github.com/crazyniu/postmovo/releases/download/cli-v${VERSION}"

fail() {
  printf 'PostMovo install failed: %s\n' "$1" >&2
  exit 1
}

need() {
  command -v "$1" >/dev/null 2>&1 || fail "missing required command: $1"
}

detect_os() {
  case "$(uname -s)" in
    Linux) printf '%s\n' linux ;;
    Darwin) printf '%s\n' darwin ;;
    *) fail "unsupported system: $(uname -s)" ;;
  esac
}

detect_arch() {
  case "$(uname -m)" in
    x86_64 | amd64) printf '%s\n' amd64 ;;
    arm64 | aarch64) printf '%s\n' arm64 ;;
    *) fail "unsupported processor: $(uname -m)" ;;
  esac
}

sha256_of() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | cut -d ' ' -f 1
  elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$1" | cut -d ' ' -f 1
  else
    fail "missing required command: sha256sum or shasum"
  fi
}

# Everything runs from main, called on the last line, so a download that breaks
# off half-way runs nothing.
main() {
  need curl
  need uname
  need mktemp

  os=$(detect_os)
  arch=$(detect_arch)

  if [ -n "${POSTMOVO_INSTALL_DIR:-}" ]; then
    dir=$POSTMOVO_INSTALL_DIR
  elif [ "$(id -u)" -eq 0 ]; then
    dir=/usr/local/bin
  else
    [ -n "${HOME:-}" ] || fail "HOME is not set"
    dir=$HOME/.local/bin
  fi
  mkdir -p "$dir" || fail "cannot create $dir"

  tmp=$(mktemp -d "${TMPDIR:-/tmp}/postmovo-install.XXXXXX")
  trap 'rm -rf "$tmp"' EXIT HUP INT TERM

  for name in postmovo postmovo-mcp; do
    asset="${name}-${os}-${arch}"
    printf 'Downloading %s %s\n' "$name" "$VERSION"
    curl -fsSL "${DOWNLOADS}/${asset}" -o "${tmp}/${asset}" || fail "could not download ${DOWNLOADS}/${asset}"
    curl -fsSL "${DOWNLOADS}/${asset}.sha256" -o "${tmp}/${asset}.sha256" || fail "could not download the checksum of ${asset}"
    expected=$(cut -d ' ' -f 1 <"${tmp}/${asset}.sha256")
    [ -n "$expected" ] && [ "$(sha256_of "${tmp}/${asset}")" = "$expected" ] || fail "${asset} does not match its checksum"
    chmod 755 "${tmp}/${asset}"
    mv -f "${tmp}/${asset}" "${dir}/${name}" || fail "cannot write ${dir}/${name}"
  done

  # In GitHub Actions, later steps find the command too.
  if [ -n "${GITHUB_PATH:-}" ]; then
    printf '%s\n' "$dir" >>"$GITHUB_PATH"
  fi

  printf 'Installed postmovo and postmovo-mcp in %s\n' "$dir"
  case ":${PATH}:" in
    *":${dir}:"*) printf 'Next: postmovo auth login\n' ;;
    *)
      # shellcheck disable=SC2016 # The line is for the reader's shell profile.
      printf 'Add this line to your shell profile, then open a new terminal:\n  export PATH="%s:$PATH"\nNext: postmovo auth login\n' "$dir"
      ;;
  esac
}

main
