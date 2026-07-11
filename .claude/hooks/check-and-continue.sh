#!/usr/bin/env bash
# Stop hook — otonom geliştirme döngüsünün motoru.
#
# Akış:
#   0) Migration onayı reddedildiyse (.loop-halt varsa) tamamen dur, hiçbir şey yapma.
#   1) Değişiklik var mı? -> yoksa dokunma, normal dur.
#   2) Backend (go build/vet/test) + Frontend (npm run build) geçiyor mu?
#      -> geçmiyorsa "block" ile Claude'a hatayı geri ver, düzeltmeye devam etsin.
#   3) Geçiyorsa auto/dev-<tarih> branch'ine commit + push (ASLA main'e değil).
#   4) N iterasyonda bir (CLAUDE_LOOP_MAX_ITERATIONS) dur ve onay bekle.
#   5) docs/TODO.md'de ilk işaretlenmemiş [ ] task'ı bul, "block" ile Claude'a
#      sıradaki görevi ver -> döngü devam eder.
#
# Not: Migration komutları confirm-migration.sh (PreToolUse) tarafından ayrıca
# onaya bağlanır; reddedilirse mark-migration-denied.sh (PermissionDenied)
# .loop-halt dosyasını oluşturur ve bu script döngüyü durdurur.
#
# Sıfırlama: bash .claude/hooks/reset-loop.sh (sayaç + halt bayrağını temizler)

set -uo pipefail

MAX_ITERATIONS="${CLAUDE_LOOP_MAX_ITERATIONS:-4}"
AUTO_BRANCH_PREFIX="auto/dev"
STATE_FILE=".claude/hooks/.loop-state.json"
HALT_FILE=".claude/hooks/.loop-halt"
TODO_FILE="docs/TODO.md"

repo_root="$(git rev-parse --show-toplevel 2>/dev/null)" || exit 0
cd "$repo_root" || exit 0

# --- 0. Migration onayı reddedildiyse döngü tamamen durur (commit/push yok) ---
if [[ -f "$HALT_FILE" ]]; then
  denied_cmd="$(jq -r '.command // "?"' "$HALT_FILE" 2>/dev/null)"
  denied_at="$(jq -r '.at // "?"' "$HALT_FILE" 2>/dev/null)"
  echo "⏸️  Otonom döngü durduruldu: bir migration komutu reddedildi ($denied_at)."
  echo "   Komut: $denied_cmd"
  echo "   Devam etmek için migration konusunu elle çöz, sonra: bash .claude/hooks/reset-loop.sh"
  exit 0
fi

mkdir -p "$(dirname "$STATE_FILE")"
[[ -f "$STATE_FILE" ]] || echo '{"iterations":0,"branch":null}' > "$STATE_FILE"

iterations="$(jq -r '.iterations // 0' "$STATE_FILE")"
branch="$(jq -r '.branch // empty' "$STATE_FILE")"

# --- 1. Değişiklik yoksa dokunma ---
if [[ -z "$(git status --porcelain)" ]]; then
  exit 0
fi

# --- 2. Build + test kapısı ---
fail_reason=""

if [[ -d backend ]]; then
  if ! (cd backend && go build ./... && go vet ./... && go test ./...) >/tmp/ftapp-backend-check.log 2>&1; then
    fail_reason="Backend build/vet/test başarısız:
$(tail -n 60 /tmp/ftapp-backend-check.log)"
  fi
fi

if [[ -z "$fail_reason" && -d frontend ]]; then
  if ! (cd frontend && npm run build) >/tmp/ftapp-frontend-check.log 2>&1; then
    fail_reason="Frontend build başarısız:
$(tail -n 60 /tmp/ftapp-frontend-check.log)"
  fi
fi

if [[ -n "$fail_reason" ]]; then
  reason="Commit atmadan önce build/test kontrolü başarısız oldu. Hataları düzelt, sonra tekrar dene:

$fail_reason"
  jq -n --arg reason "$reason" '{decision:"block", reason:$reason}'
  exit 0
fi

# --- 3. Otomasyon branch'ine geç (main asla doğrudan kullanılmaz) ---
if [[ -z "$branch" || "$branch" == "null" ]]; then
  branch="${AUTO_BRANCH_PREFIX}-$(date +%Y%m%d)"
fi

current_branch="$(git rev-parse --abbrev-ref HEAD)"
if [[ "$current_branch" != "$branch" ]]; then
  git checkout -B "$branch" >/dev/null 2>&1
fi

git add -A
git commit -m "auto: task completed ($(date '+%Y-%m-%d %H:%M'))" >/dev/null 2>&1

if ! git push -u origin "$branch" >/tmp/ftapp-push.log 2>&1; then
  reason="Push başarısız oldu ($branch). Log:
$(tail -n 40 /tmp/ftapp-push.log)
Sorunu incele ve tekrar dene."
  jq -n --arg reason "$reason" '{decision:"block", reason:$reason}'
  exit 0
fi

# PR varsa güncelle, yoksa (gh CLI kuruluysa) oluştur — main'e merge kararı insanda kalır
if command -v gh >/dev/null 2>&1; then
  gh pr create --base main --head "$branch" --fill 2>/dev/null || true
fi

# --- 4. İterasyon sayacı ve güvenlik sınırı ---
iterations=$((iterations + 1))
jq -n --arg branch "$branch" --argjson iterations "$iterations" '{iterations:$iterations, branch:$branch}' > "$STATE_FILE"

if [[ "$iterations" -ge "$MAX_ITERATIONS" ]]; then
  echo "🛑 $iterations task otomatik tamamlandı, '$branch' branch'ine push edildi (main'e dokunulmadı)."
  echo "Onay için durduruldu. Devam etmek istersen tekrar mesaj at — sayaç .claude/hooks/reset-loop.sh ile sıfırlanana kadar birikmeye devam eder."
  exit 0
fi

# --- 5. Sıradaki task'ı bul ve devam ettir ---
next_task="$(grep -m1 '^\[ \]' "$TODO_FILE" 2>/dev/null)"

if [[ -z "$next_task" ]]; then
  echo "✅ docs/TODO.md içinde işaretlenmemiş task kalmadı."
  exit 0
fi

reason="Önceki task tamamlandı, build/test geçti, \"$branch\" branch'ine push edildi ($iterations/$MAX_ITERATIONS iterasyon). Sıradaki task:

$next_task

Bu task'ı docs/SPEC.md'ye uygun şekilde uygula. Bitince docs/TODO.md'de ilgili satırı [x] olarak işaretle."

jq -n --arg reason "$reason" '{decision:"block", reason:$reason}'
exit 0
