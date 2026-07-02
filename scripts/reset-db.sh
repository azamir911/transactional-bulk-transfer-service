#!/usr/bin/env sh
set -eu

SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
REPO_ROOT=$(CDPATH= cd -- "$SCRIPT_DIR/.." && pwd)

DB_NAME="qonto_bulk_transfers"
DB_USER="qonto"
SERVICE_NAME="postgres"

docker compose up -d "$SERVICE_NAME"

printf 'Waiting for PostgreSQL to accept connections'
until docker compose exec -T "$SERVICE_NAME" pg_isready -U "$DB_USER" -d "$DB_NAME" >/dev/null 2>&1; do
    printf '.'
    sleep 1
done
printf '\n'

docker compose exec -T "$SERVICE_NAME" psql \
    -U "$DB_USER" \
    -d "$DB_NAME" \
    -v ON_ERROR_STOP=1 \
    -c 'DROP SCHEMA public CASCADE; CREATE SCHEMA public;'

for migration in "$REPO_ROOT"/migrations/*.sql; do
    printf 'Applying %s\n' "$(basename "$migration")"
    docker compose exec -T "$SERVICE_NAME" psql \
        -U "$DB_USER" \
        -d "$DB_NAME" \
        -v ON_ERROR_STOP=1 \
        < "$migration"
done

printf 'Database reset complete.\n'
