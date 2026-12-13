#!/bin/sh
set -eu

if [ "$#" -ne 1 ]; then
	echo "Usage: $0 /path/to/bitmagnet-backup.sql.gz" >&2
	exit 2
fi

CONTAINER=${POSTGRES_CONTAINER:-bitmagnet-postgres}
BACKUP=$1

if [ ! -f "$BACKUP" ]; then
	echo "Backup file not found: $BACKUP" >&2
	exit 2
fi

umask 077
TMP=$(mktemp)
trap 'rm -f "$TMP"' EXIT HUP INT TERM
if ! gzip -dc "$BACKUP" > "$TMP"; then
	echo "Backup is invalid or incomplete; no database changes were made." >&2
	exit 1
fi
if ! docker exec -i "$CONTAINER" pg_restore --list < "$TMP" > /dev/null; then
	echo "Invalid PostgreSQL archive; no database changes were made." >&2
	exit 1
fi

echo "Stop the Bitmagnet application before restoring; PostgreSQL must remain running."
echo "This replaces objects in the bitmagnet database inside $CONTAINER."
printf "Type RESTORE to continue: "
read answer
if [ "$answer" != "RESTORE" ]; then
	echo "Restore cancelled."
	exit 0
fi

docker exec -i "$CONTAINER" pg_restore -U postgres -d bitmagnet --clean --if-exists --no-owner --single-transaction --exit-on-error < "$TMP"
