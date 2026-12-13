#!/usr/bin/env bash
# Deploys a commit to the Hetzner server. From the workstation:
#
#   scripts/deploy.sh            # the commit checked out (the tree must be clean)
#   scripts/deploy.sh v0.1.0     # a tag or any commit
#
# It builds the image here for linux/amd64 from that commit, loads it on the
# server over SSH (no registry), sends deploy/, decrypts the secrets here with
# your own age key and streams them into the server's tmpfs (the server holds
# no key), starts the stack and waits until Maze answers through Caddy.
#
# Settings (environment, or ~/.mondspace/maze.env):
#   MAZE_SSH      maze@<server>
#   MAZE_SECRETS  sops-encrypted YAML, default ~/.mondspace/maze/secrets.yaml,
#                 kept out of this public repository. Keys: MAZE_DOMAIN,
#                 ACME_EMAIL, MAZE_TOKEN, and optionally MAZE_AI_* plus the
#                 provider keys (see server/README.md).
set -euo pipefail
root=$(cd "$(dirname "$0")/.." && pwd)
dir=/opt/maze
run=/run/maze
# shellcheck disable=SC1090
[ -f "$HOME/.mondspace/maze.env" ] && source "$HOME/.mondspace/maze.env"
export SOPS_AGE_KEY_FILE=${SOPS_AGE_KEY_FILE:-$HOME/.mondspace/age.key}
secrets=${MAZE_SECRETS:-$HOME/.mondspace/maze/secrets.yaml}

usage() { echo "usage: $0 [<tag or commit>]" >&2; exit 2; }

send() {
  local ref=${1:-HEAD} commit tag
  : "${MAZE_SSH:?set MAZE_SSH, for example maze@maze.mondspace.com}"
  commit=$(git -C "$root" rev-parse --verify -q "$ref^{commit}") || { echo "no such commit: $ref" >&2; exit 1; }
  if [ "$ref" = HEAD ] && [ -n "$(git -C "$root" status --porcelain)" ]; then
    echo "the tree has changes that are not committed: commit them, or name a commit" >&2; exit 1
  fi
  grep -q '^sops:' "$secrets" 2>/dev/null || { echo "$secrets is missing or not encrypted with sops" >&2; exit 1; }
  tag=$(git -C "$root" rev-parse --short=12 "$commit")

  echo "== building maze:$tag for linux/amd64"
  # From a clean export of the commit, so nothing uncommitted ships.
  build=$(mktemp -d)  # global: the EXIT trap runs after this function returns
  trap 'rm -rf "$build"' EXIT
  git -C "$root" archive "$commit" | tar -x -C "$build"
  docker buildx build --quiet --platform linux/amd64 -t "maze:$tag" --load "$build" >/dev/null

  echo "== loading the image on $MAZE_SSH"
  docker save "maze:$tag" | gzip -1 | ssh "$MAZE_SSH" "gunzip | docker load -q"

  echo "== sending deploy/"
  git -C "$root" archive "$commit" deploy scripts/deploy.sh | ssh "$MAZE_SSH" "mkdir -p $dir && tar -x -C $dir"

  echo "== secrets into $run"
  { sops --decrypt --output-type dotenv "$secrets"; echo "MAZE_TAG=$tag"; } \
    | ssh "$MAZE_SSH" "umask 077 && cat > $run/all.env"
  # shellcheck disable=SC2029  # dir and tag are the workstation's on purpose
  ssh "$MAZE_SSH" "$dir/scripts/deploy.sh --on-server"
}

on_server() {
  cd "$dir/deploy"
  umask 077
  [ -s "$run/all.env" ] || { echo "no secrets arrived" >&2; exit 1; }
  grep -E '^(MAZE_DOMAIN|ACME_EMAIL|MAZE_TAG)=' "$run/all.env" > "$run/compose.env"
  # The app gets its token, AI roles and provider keys; nothing for Caddy.
  grep -vE '^(MAZE_DOMAIN|ACME_EMAIL|MAZE_TAG)=' "$run/all.env" > "$run/app.env"
  rm -f "$run/all.env"
  grep -q '^MAZE_TOKEN=.' "$run/app.env" || { echo "the secrets need MAZE_TOKEN" >&2; exit 1; }

  compose=(docker compose --env-file "$run/compose.env" -f docker-compose.prod.yml)
  echo "== starting"
  "${compose[@]}" pull --quiet caddy
  "${compose[@]}" up -d --wait --remove-orphans
  # Keep the image running now and the one before it, for a quick rollback.
  docker image ls maze --format '{{.Tag}}' | tail -n +3 | xargs -r -I{} docker image rm -f "maze:{}" >/dev/null 2>&1 || true

  local domain
  domain=$(grep -E '^MAZE_DOMAIN=' "$run/compose.env" | cut -d= -f2- | tr -d '"')
  for i in $(seq 1 30); do
    if curl -fsS -m 5 --resolve "$domain:443:127.0.0.1" "https://$domain/api/health" >/dev/null 2>&1; then
      echo "== live at https://$domain"; return
    fi
    sleep 2
  done
  echo "   the app runs, but https://$domain has no certificate yet: does its DNS point at this server?"
  curl -fsS -m 5 http://127.0.0.1:8080/api/health >/dev/null && echo "   (the app itself answers on 127.0.0.1:8080)"
}

case "${1:-}" in
  --on-server) on_server ;;
  -h|--help) usage ;;
  *) send "${1:-HEAD}" ;;
esac
