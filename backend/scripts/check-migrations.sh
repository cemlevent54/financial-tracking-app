#!/usr/bin/env bash
# 000040+ migration'larının veri kaybetmediğini doğrular: geçici bir
# veritabanını 39. sürüme getirir, örnek veri yükler, up → down → up yapar.
#   - up sonrası : taşınan değerler eskisiyle aynı mı (check-migrations/assert_up.sql)
#   - down sonrası: tüm tablolar satır satır başlangıçla aynı mı
#   - 2. up sonrası: tüm tablolar ilk up ile aynı mı
# Fark varsa sıfırdan farklı kodla çıkar.
#
# Kullanım: DATABASE_URL=postgresql://postgres:postgres@localhost:5432/postgres scripts/check-migrations.sh
# DATABASE_URL'deki veritabanına dokunulmaz; yalnızca aynı sunucuda geçici veritabanı açılıp silinir.
set -euo pipefail

BASE_VERSION=39
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
data="$here/check-migrations"

url="${DATABASE_URL:-}"
if [[ ! "$url" =~ ^postgres(ql)?://([^@/?]*@)?(localhost|127\.0\.0\.1)(:[0-9]+)?/[^/?]+(\?[^/]*)?$ ]] || [[ "$url" == *\?*host* ]]; then
  echo "DATABASE_URL yerel bir veritabanını göstermeli (postgresql://...@localhost:5432/...)." >&2
  exit 2
fi
# libpq'nun başka bir sunucuya yönlendirilmesini engelle.
unset PGHOST PGHOSTADDR PGSERVICE PGSERVICEFILE PGOPTIONS

query=""
[[ "$url" == *\?* ]] && query="?${url#*\?}"
base="${url%%\?*}"
tmpdb="migcheck_$$"
tmpurl="${base%/*}/${tmpdb}${query}"
work="$(mktemp -d)"

cleanup() {
  psql "$url" -qXc "DROP DATABASE IF EXISTS $tmpdb" >/dev/null || true
  rm -rf "$work"
}
trap cleanup EXIT

sql() { psql "$tmpurl" -qXAt -v ON_ERROR_STOP=1 "$@"; }
# work dizininden çalışır: backend/.env okunmaz.
migrate() { (cd "$work" && DATABASE_URL="$tmpurl" ./migrate "$@" 2>"$work/migrate.log") || { cat "$work/migrate.log" >&2; exit 1; }; }

# Her satır "tablo<TAB>json"; kolon sırası jsonb ile sabitlenir. Down'ın geri
# getiremediği bilinen alanlar karşılaştırma dışıdır (migration yorumlarına bkz.).
snapshot() {
  local t
  sql -c "SELECT tablename FROM pg_tables WHERE schemaname = 'public' AND tablename <> 'schema_migrations' ORDER BY 1" |
    while read -r t; do
      local drop="'{}'::text[]"
      case "$t" in
        notification_settings) drop="'{email_enabled,push_enabled}'::text[]" ;; # 000041
        background_jobs) continue ;;                                              # 000042: tablo boş döner
        accounts) drop="'{account_type}'::text[]" ;;                              # 000043
        notifications) drop="'{channel,scheduled_for,sent_at}'::text[]" ;;        # 000043
      esac
      sql -c "SELECT '$t' || E'\t' || (to_jsonb(t) - $drop)::text FROM public.$t t ORDER BY t.id"
    done
}

# Kolon (sırasız), kısıt, indeks ve trigger tanımları.
schema() {
  sql -c "SELECT concat_ws(E'\t', table_name, column_name, data_type, is_nullable, column_default)
            FROM information_schema.columns WHERE table_schema = 'public'
          UNION ALL SELECT conrelid::regclass || E'\t' || conname || E'\t' || pg_get_constraintdef(oid)
            FROM pg_constraint WHERE connamespace = 'public'::regnamespace AND contype <> 'n'
          UNION ALL SELECT indexdef FROM pg_indexes WHERE schemaname = 'public'
          UNION ALL SELECT pg_get_triggerdef(oid) FROM pg_trigger WHERE NOT tgisinternal
          ORDER BY 1"
}

compare() { # etiket, beklenen, gerçek
  if ! diff -u "$2" "$3"; then
    echo "HATA: $1" >&2
    exit 1
  fi
  echo "OK: $1 ($(wc -l <"$3") satır, $(cut -f1 "$3" | sort -u | wc -l) dolu tablo)"
}

(cd "$here/.." && go build -o "$work/migrate" ./cmd/migrate)
psql "$url" -qXv ON_ERROR_STOP=1 -c "CREATE DATABASE $tmpdb"

migrate goto "$BASE_VERSION"
schema >"$work/schema_before.tsv"
sql -f "$data/sample_v39.sql"
empty="$(sql -c "SELECT tablename FROM pg_tables WHERE schemaname='public' AND tablename <> 'schema_migrations'" |
  while read -r t; do [[ "$(sql -c "SELECT EXISTS (SELECT 1 FROM public.$t)")" == t ]] || echo "$t"; done)"
if [[ -n "$empty" ]]; then
  echo "HATA: örnek veride boş tablo var: $empty" >&2
  exit 1
fi
# up sonrası eski/yeni karşılaştırması için eski tabloların kopyası.
sql -c "CREATE SCHEMA legacy" -c "DO \$\$ DECLARE t text; BEGIN
  FOR t IN SELECT tablename FROM pg_tables WHERE schemaname='public' LOOP
    EXECUTE format('CREATE TABLE legacy.%I AS TABLE public.%I', t, t);
  END LOOP; END \$\$"
snapshot >"$work/before.tsv"

migrate up
sql -f "$data/assert_up.sql" >/dev/null
echo "OK: up — taşınan değerler korunuyor"
snapshot >"$work/up1.tsv"

migrate goto "$BASE_VERSION"
snapshot >"$work/down.tsv"
schema >"$work/schema_down.tsv"
diff -u "$work/schema_before.tsv" "$work/schema_down.tsv" || { echo "HATA: down sonrası şema 39. sürümden farklı" >&2; exit 1; }
echo "OK: down — şema 39. sürümle aynı"
compare "down — başlangıçla aynı" "$work/before.tsv" "$work/down.tsv"

migrate up
sql -f "$data/assert_up.sql" >/dev/null
snapshot >"$work/up2.tsv"
compare "ikinci up — ilk up ile aynı" "$work/up1.tsv" "$work/up2.tsv"

echo
echo "Tablo satır sayıları (up sonrası):"
cut -f1 "$work/up2.tsv" | sort | uniq -c
