#!/bin/bash
# Starts and stops the test desktop: desktop.sh start|stop
#
#   start ─► yap-server
#         └► session.sh ─► sound, GNOME Shell, apps, web page
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$HERE/../.." && pwd)"
PORT="${YAP_DESKTOP_PORT:-6080}"

# stop ends the desktop and everything that it started.
stop() {
  local file pid
  for file in /tmp/yap-desktop/session.pid /tmp/yap-desktop/server.pid; do
    [ -s "$file" ] || continue
    pid="$(cat "$file")"
    : > "$file"
    kill -- "-$pid" 2> /dev/null || continue
    for _ in $(seq 30); do
      kill -0 -- "-$pid" 2> /dev/null || break
      sleep 0.1
    done
    kill -KILL -- "-$pid" 2> /dev/null || true
  done
}

# launch runs a command in a process group of its own, so that stop can end all
# of it: launch NAME COMMAND...
launch() {
  local name="$1"
  shift
  setsid "$@" > "/tmp/yap-desktop/$name.log" 2>&1 < /dev/null &
  echo $! > "/tmp/yap-desktop/$name.pid"
}

# start brings up the server and the desktop, and waits for the page.
start() {
  local program="$ROOT/dist/yap-man-linux-amd64"
  if [ "$(uname -m)" = aarch64 ]; then
    program="$ROOT/dist/yap-man-linux-arm64"
  fi
  if [ ! -f "$ROOT/server.env" ]; then
    echo "server.env is missing: copy server.env.example and fill it in" >&2
    exit 1
  fi

  # The file is read as plain NAME=value lines, as Docker does.
  local settings key
  mapfile -t settings < <(grep -E '^[A-Z_]+=' "$ROOT/server.env")
  key="$(sed -n 's/^YAP_KEY=//p' "$ROOT/server.env")"
  launch server env "${settings[@]}" "$ROOT/dist/yap-server"
  "$program" setup -server http://127.0.0.1:8091 <<< "$key" > /dev/null

  launch session env YAP_DESKTOP_PORT="$PORT" YAP_EXTENSION="$ROOT/dist/yap-man-gnome-extension.zip" "$HERE/session.sh"
  for _ in $(seq 150); do
    if curl -sf -o /dev/null "http://localhost:$PORT/healthz"; then
      echo "The test desktop is at http://localhost:$PORT"
      return
    fi
    kill -0 "$(cat /tmp/yap-desktop/session.pid)" 2> /dev/null || break
    sleep 0.2
  done
  echo "the test desktop did not start:" >&2
  tail -n 20 /tmp/yap-desktop/session.log >&2
  exit 1
}

install -d -m 700 /tmp/yap-desktop
case "${1:-}" in
  start) stop; start ;;
  stop) stop ;;
  *) echo "usage: desktop.sh start|stop" >&2; exit 2 ;;
esac
