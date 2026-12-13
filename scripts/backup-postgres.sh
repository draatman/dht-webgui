#!/bin/sh
set -eu

CONTAINER=${POSTGRES_CONTAINER:-bitmagnet-postgres}
BACKUP_DIR=${BACKUP_DIR:-./data/backups/postgres}

mkdir -p "$BACKUP_DIR"
umask 077
STAMP=$(date -u +%Y%m%dT%H%M%SZ)
FILE="$BACKUP_DIR/bitmagnet-$STAMP.sql.gz"
TMP=$(mktemp "$BACKUP_DIR/.bitmagnet.XXXXXXXX")
trap 'rm -f "$TMP" "$TMP.gz"' EXIT HUP INT TERM

docker exec "$CONTAINER" pg_dump -U postgres -d bitmagnet --format=custom --compress=9 > "$TMP"
gzip -9 "$TMP"
ln "$TMP.gz" "$FILE"

echo "$FILE"
