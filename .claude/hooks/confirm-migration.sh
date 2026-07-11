#!/usr/bin/env bash
# PreToolUse hook (matcher: Bash) — migration ile ilgili komutlarda her zaman
# kullanıcıdan onay ister (mevcut geniş Bash izinlerini bu komutlar için ezer).
set -uo pipefail

input="$(cat)"
command="$(echo "$input" | jq -r '.tool_input.command // empty' 2>/dev/null)"

[[ -z "$command" || "$command" == "null" ]] && exit 0

# Migration ile ilgili bir komut değilse dokunma, normal akış devam eder.
if ! echo "$command" | grep -Eiq 'migrate[ _-]?(up|down|create|force)|golang-migrate|cmd/migrate|make[[:space:]]+migrate'; then
  exit 0
fi

repo_root="$(git rev-parse --show-toplevel 2>/dev/null)" || repo_root="."
migrations_dir="$repo_root/backend/infrastructure/db/migrations"
pending="$(ls "$migrations_dir"/*.up.sql 2>/dev/null | xargs -n1 basename 2>/dev/null | paste -sd ', ' -)"
[[ -z "$pending" ]] && pending="(migration dosya listesi okunamadı)"

reason="Şu komutu çalıştırmak üzereyim:
\`$command\`

Bu, infrastructure/db/migrations/ altındaki şu dosyaları (henüz uygulanmamış olanları) veritabanına uygulayacak:
$pending

Devam edeyim mi?"

jq -n --arg reason "$reason" '{hookSpecificOutput: {hookEventName: "PreToolUse", permissionDecision: "ask", permissionDecisionReason: $reason}}'
exit 0
