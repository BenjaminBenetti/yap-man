#!/bin/bash
# Prepares a new devcontainer: trusts GitHub's SSH host keys, downloads the Go
# modules and checks that the project builds. Safe to run again.
set -euo pipefail

HERE="$(cd "$(dirname "$0")" && pwd)"

# trust_github adds GitHub's published host keys (https://api.github.com/meta),
# so git over SSH works without accepting an unverified key.
trust_github() {
  local known_hosts="$HOME/.ssh/known_hosts"
  mkdir -p "$HOME/.ssh"
  chmod 700 "$HOME/.ssh"
  touch "$known_hosts"
  while IFS= read -r key; do
    grep -qxF -- "$key" "$known_hosts" || printf '%s\n' "$key" >> "$known_hosts"
  done < "$HERE/github_known_hosts"
}

trust_github
cd "$HERE/.."
go mod download
make build check-static
