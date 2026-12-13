#!/usr/bin/env bash
# extract-geolite.sh — Extract GeoLite2 MMDB databases from bundled ZIP files.
#
# Usage:  ./scripts/extract-geolite.sh [output-dir]
# Default output directory: ./data/geoip
#
# This script extracts only .mmdb files, validates them with a magic-byte check,
# and preserves any existing working database if extraction fails.
#
# GeoLite2 data is licensed under CC BY-SA 4.0.
# Attribution: "This product includes GeoLite2 data created by MaxMind,
# available from https://www.maxmind.com"
#
# To update databases, download fresh ZIPs from MaxMind (requires free account):
#   https://dev.maxmind.com/geoip/geolite2-free-geolocation-data/

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
OUTPUT_DIR="${1:-$PROJECT_DIR/data/geoip}"

mkdir -p "$OUTPUT_DIR"

# MMDB magic bytes: \xab\xcd\xefMaxMind.com
MMDB_MAGIC=$'\xab\xcd\xef'

validate_mmdb() {
    local file="$1"
    if head -c 3 "$file" | grep -qF "$MMDB_MAGIC" 2>/dev/null; then
        return 0
    fi
    # Also check at offset 0 for the full marker
    if file "$file" 2>/dev/null | grep -qi "maxmind"; then
        return 0
    fi
    return 1
}

extract_zip() {
    local zip="$1"
    local name
    name="$(basename "$zip" .zip)"

    if [ ! -f "$zip" ]; then
        echo "SKIP: $zip not found"
        return 0
    fi

    echo "Extracting $name..."

    # Extract to a temp dir first
    local tmpdir
    tmpdir="$(mktemp -d)"
    trap "rm -rf '$tmpdir'" RETURN

    if ! unzip -o -j "$zip" '*.mmdb' -d "$tmpdir" >/dev/null 2>&1; then
        echo "  ERROR: Failed to extract $zip"
        return 1
    fi

    # Find the .mmdb file
    local mmdb
    mmdb="$(find "$tmpdir" -name '*.mmdb' -type f | head -1)"
    if [ -z "$mmdb" ]; then
        echo "  ERROR: No .mmdb file found in $zip"
        return 1
    fi

    # Validate
    if ! validate_mmdb "$mmdb"; then
        echo "  ERROR: Extracted file does not appear to be a valid MMDB"
        return 1
    fi

    local target="$OUTPUT_DIR/$(basename "$mmdb")"

    # Preserve existing file if it exists and new one is invalid
    if [ -f "$target" ]; then
        cp "$target" "${target}.bak"
    fi

    cp "$mmdb" "$target"
    echo "  OK: $(basename "$mmdb") → $target ($(du -h "$target" | cut -f1))"

    rm -rf "$tmpdir"
    trap - RETURN
}

echo "GeoLite2 Database Extraction"
echo "============================="
echo "Source: $PROJECT_DIR"
echo "Target: $OUTPUT_DIR"
echo ""

EXTRACTED=0
FAILED=0

for zip in "$PROJECT_DIR"/GeoLite2-City.zip "$PROJECT_DIR"/GeoLite2-ASN.zip "$PROJECT_DIR"/GeoLite2-Country.zip; do
    if extract_zip "$zip"; then
        EXTRACTED=$((EXTRACTED + 1))
    else
        FAILED=$((FAILED + 1))
    fi
done

echo ""
echo "Done: $EXTRACTED extracted, $FAILED failed."
echo ""
echo "Attribution: This product includes GeoLite2 data created by MaxMind,"
echo "available from https://www.maxmind.com"
echo ""
echo "Databases are hot-reloaded automatically. No restart needed."
