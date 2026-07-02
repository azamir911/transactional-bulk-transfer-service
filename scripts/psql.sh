#!/usr/bin/env sh
set -eu

docker compose exec postgres psql -U acme -d bulk_transfers "$@"
