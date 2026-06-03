#!/bin/sh
# Simple migration runner — applies SQL files in order
set -e

DB_URL="${DB_URL:-postgres://cms_user:cms_password@localhost:5432/cms_db}"
MIGRATIONS_DIR="$(dirname "$0")"

echo "Running migrations against: $DB_URL"

for f in "$MIGRATIONS_DIR"/*.sql; do
  echo "  → Applying $f"
  psql "$DB_URL" -f "$f"
done

echo "All migrations applied."
