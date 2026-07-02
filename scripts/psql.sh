#!/usr/bin/env sh
set -eu

docker compose exec postgres psql -U qonto -d qonto_bulk_transfers "$@"
