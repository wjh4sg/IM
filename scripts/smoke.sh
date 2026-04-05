#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

BINARY_PATH="${APP_BIN:-$ROOT_DIR/bin/go-im}"
LISTEN_ADDR="${IM_ADDR:-127.0.0.1:18080}"
PORT="${LISTEN_ADDR##*:}"
BASE_URL="http://127.0.0.1:${PORT}"

if [[ ! -x "$BINARY_PATH" ]]; then
  VERSION="${VERSION:-dev}" COMMIT="${COMMIT:-unknown}" BUILD_DATE="${BUILD_DATE:-unknown}" make build
fi

cleanup() {
  if [[ -n "${APP_PID:-}" ]] && kill -0 "$APP_PID" 2>/dev/null; then
    kill -INT "$APP_PID" 2>/dev/null || true
    wait "$APP_PID" || true
  fi
}

trap cleanup EXIT

IM_ADDR="$LISTEN_ADDR" "$BINARY_PATH" &
APP_PID=$!

ready=false
for _ in $(seq 1 40); do
  if health="$(curl -fsS "$BASE_URL/healthz" 2>/dev/null)" && [[ "$health" == "ok" ]]; then
    ready=true
    break
  fi
  sleep 0.25
done

if [[ "$ready" != "true" ]]; then
  echo "health check did not become ready at $BASE_URL/healthz" >&2
  exit 1
fi

info_json="$(curl -fsS "$BASE_URL/infoz")"
case "$info_json" in
  *'"name":"go-im"'*) ;;
  *)
    echo "unexpected infoz payload: $info_json" >&2
    exit 1
    ;;
esac

case "$info_json" in
  *'"version":"'*) ;;
  *)
    echo "infoz did not include version: $info_json" >&2
    exit 1
    ;;
esac

case "$info_json" in
  *'"commit":"'*) ;;
  *)
    echo "infoz did not include commit: $info_json" >&2
    exit 1
    ;;
esac

case "$info_json" in
  *'"builtAt":"'*) ;;
  *)
    echo "infoz did not include builtAt: $info_json" >&2
    exit 1
    ;;
esac

kill -INT "$APP_PID"
wait "$APP_PID"
APP_PID=""
trap - EXIT
