#!/usr/bin/env bash
# Installs the self-hosted edition as deploy/self-hosted/README.md says, from a
# local image, and checks that it keeps its data over an update and a restore.
# Usage: install.sh <image tag>, with ghcr.io/crazyniu/postmovo:<tag> built.
set -euo pipefail

root=$(cd "$(dirname "$0")/../.." && pwd)
export POSTMOVO_VERSION=$1 POSTMOVO_PORT=${POSTMOVO_PORT:-8080} COMPOSE_PROJECT_NAME=postmovo-install-test
url=http://localhost:$POSTMOVO_PORT
work=$(mktemp -d)
cd "$work"
cp "$root/deploy/self-hosted/docker-compose.yml" .
cp "$root/deploy/self-hosted/.env.example" .env
sed -i "s#^OPENPOST_APP_URL=.*#OPENPOST_APP_URL=$url#; s#^YOUTUBE_CLIENT_ID=.*#YOUTUBE_CLIENT_ID=id#; s#^YOUTUBE_CLIENT_SECRET=.*#YOUTUBE_CLIENT_SECRET=secret#; s#^KICK_CLIENT_ID=.*#KICK_CLIENT_ID=id#" .env

finish() {
  status=$?
  [ "$status" = 0 ] || docker compose logs --tail 60
  docker compose down -v >/dev/null 2>&1
  exit "$status"
}
trap finish EXIT

step() { echo "== $*"; }
ready() {
  for _ in $(seq 1 60); do
    curl -fsS "$url/api/v1/ready" >/dev/null 2>&1 && return
    sleep 2
  done
  echo "The server did not become ready." >&2
  return 1
}
status_of() { curl -sS -o /dev/null -w '%{http_code}' "$@"; }
json() { curl -fsS -H 'Content-Type: application/json' "$@"; }
sign_in() { json "$url/api/v1/auth/login" -d '{"email":"owner@example.com","password":"password-1234"}' | jq -er .token; }

step "Install"
docker compose up -d --pull never
ready
grep -q "KICK stays off: set KICK_CLIENT_SECRET too" <<<"$(docker compose logs)"

step "First account, then sign-up is closed"
token=$(json "$url/api/v1/auth/register" -d '{"email":"owner@example.com","username":"owner","password":"password-1234"}' | jq -er .token)
test "$(status_of -H 'Content-Type: application/json' "$url/api/v1/auth/register" -d '{"email":"second@example.com","username":"second","password":"password-1234"}')" = 403

step "Media, a draft and the calendar"
workspace=$(json -H "Authorization: Bearer $token" "$url/api/v1/workspaces" -d '{"name":"My channels"}' | jq -er .id)
picture=$root/assets/brand/postmovo/icon-512.png
media=$(curl -fsS -H "Authorization: Bearer $token" -F "workspace_id=$workspace" -F "file=@$picture;type=image/png" "$url/api/v1/media/upload" | jq -er .id)
json -H "Authorization: Bearer $token" "$url/api/v1/publications" -d "{\"workspace_id\":\"$workspace\",\"title\":\"First post\",\"content_profile\":\"image_post\",\"source_text\":\"First post\",\"social_account_ids\":[],\"media\":[{\"media_id\":\"$media\"}]}" >/dev/null
check() {
  local token
  token=$(sign_in)
  json -H "Authorization: Bearer $token" "$url/api/v1/publications?workspace_id=$workspace" | jq -e 'tostring | contains("First post")' >/dev/null
  curl -fsSL -H "Authorization: Bearer $token" "$url/media/$media" | cmp - "$picture"
}
check

step "Backup"
docker compose stop
docker compose run --rm --no-deps --entrypoint tar -v "$PWD:/backup" postmovo -czf /backup/postmovo-backup.tar.gz -C /data .

step "Update"
docker compose up -d --pull never --force-recreate
ready
check

step "Restore on an empty server"
docker compose down -v
docker compose run --rm --no-deps --entrypoint tar -v "$PWD:/backup" postmovo -xzf /backup/postmovo-backup.tar.gz -C /data
docker compose up -d --pull never
ready
check
step "Done"
