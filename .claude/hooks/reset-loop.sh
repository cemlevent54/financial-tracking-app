#!/usr/bin/env bash
# Otonom döngü iterasyon sayacını VE migration-red halt bayrağını sıfırlar.
# Kullanım: bash .claude/hooks/reset-loop.sh
set -euo pipefail
STATE_FILE=".claude/hooks/.loop-state.json"

HALT_FILE=".claude/hooks/.loop-halt"
repo_root="$(git rev-parse --show-toplevel 2>/dev/null)" || exit 1
cd "$repo_root"
rm -f "$STATE_FILE" "$HALT_FILE"
echo "Loop state sıfırlandı ($STATE_FILE ve $HALT_FILE silindi). Sıradaki Stop event'inde sayaç 0'dan başlayacak."
