#!/bin/sh
set -eu

if [ "$#" -ne 1 ]; then
	echo "Usage: $0 /path/to/pre-migration-backup.sql.gz" >&2
	exit 2
fi

echo "Migration rollback restores a pre-migration PostgreSQL backup."
exec ./scripts/restore-postgres.sh "$1"
