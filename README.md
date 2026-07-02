# Qonto Bulk Transfers

Backend engineering skills test implementation in Go.

This service receives bulk transfer requests from a Qonto account, validates that the account has enough funds, and either rejects the entire request or records all transfers atomically.

## Status

Work in progress. The current implementation only includes the local PostgreSQL development environment, schema migrations, deterministic seed data, and database helper scripts. The HTTP API and transfer business logic are not implemented yet.

## Local PostgreSQL Setup

Prerequisite: Docker with Docker Compose.

Start PostgreSQL:

```sh
docker compose up -d
```

Reset the database and apply migrations:

```sh
./scripts/reset-db.sh
```

Open a `psql` shell:

```sh
./scripts/psql.sh
```

Verify the seed data:

```sql
SELECT organization_name, iban, bic, balance_cents FROM bank_accounts;
SELECT count(*) FROM transactions;
```

The seed account is `ACME Corp` with IBAN `FR10474608000002006107XXXXX`, BIC `OIVUSCLQXXX`, and `10000000` cents. No transfer rows are seeded.
