#!/bin/bash
set -euo pipefail
umask 077

cd /backups
dump="pingdeck-$(date -u +%Y%m%dT%H%M%SZ).sql.gz"
tmp=$(mktemp .dump.XXXXXXXX)
trap 'rm -f "$tmp"' EXIT

pg_dump --no-password --no-owner --no-acl | gzip > "$tmp"
mv "$tmp" "$dump"

# UTC timestamps sort in the same order as the backups.
files=(pingdeck-*.sql.gz)
if (( ${#files[@]} > 7 )); then
    rm -- "${files[@]:0:${#files[@]}-7}"
fi
echo "Saved $dump"
