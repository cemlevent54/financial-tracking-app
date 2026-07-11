#!/usr/bin/env bash
# PostToolUse hook — Write/Edit sonrası değiştirilen dosyayı otomatik formatlar.
set -uo pipefail

input="$(cat)"
file_path="$(echo "$input" | jq -r '.tool_input.file_path // empty' 2>/dev/null)"

[[ -z "$file_path" || "$file_path" == "null" || ! -f "$file_path" ]] && exit 0

case "$file_path" in
  *.go)
    gofmt -w "$file_path" 2>/dev/null || true
    command -v goimports >/dev/null 2>&1 && goimports -w "$file_path" 2>/dev/null || true
    ;;
  *.ts|*.tsx|*.js|*.jsx|*.json|*.css|*.scss)
    if [[ -x "frontend/node_modules/.bin/prettier" ]]; then
      frontend/node_modules/.bin/prettier --write "$file_path" >/dev/null 2>&1 || true
    fi
    ;;
esac

exit 0
