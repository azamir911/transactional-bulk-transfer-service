#!/usr/bin/env sh
set -eu

docker compose exec postgres psql -U bulk -d bulk_transfers "$@"
