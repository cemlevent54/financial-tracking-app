#!/usr/bin/env bash
# PermissionDenied hook (matcher: Bash) — migration komutu reddedilirse
# otonom döngüyü (Stop hook) durdurmak için bir "halt" bayrağı bırakır.
set -uo pipefail

input="$(cat)"
command="$(echo "$input" | jq -r '.tool_input.command // empty' 2>/dev/null)"

[[ -z "$command" || "$command" == "null" ]] && exit 0

echo "$command" | grep -Eiq 'migrate[ _-]?(up|down|create|force)|golang-migrate|cmd/migrate|make[[:space:]]+migrate' || exit 0

repo_root="$(git rev-parse --show-toplevel 2>/dev/null)" || exit 0
cd "$repo_root" || exit 0
mkdir -p .claude/hooks

jq -n --arg cmd "$command" --arg at "$(date -Iseconds)" '{command:$cmd, at:$at}' > .claude/hooks/.loop-halt

exit 0
