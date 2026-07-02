BEGIN;

CREATE TABLE bank_accounts (
    id BIGSERIAL PRIMARY KEY,
    organization_name TEXT NOT NULL,
    balance_cents BIGINT NOT NULL CHECK (balance_cents >= 0),
    iban TEXT NOT NULL,
    bic TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (iban, bic)
);

CREATE TABLE transactions (
    id BIGSERIAL PRIMARY KEY,
    bank_account_id BIGINT NOT NULL REFERENCES bank_accounts(id),
    counterparty_name TEXT NOT NULL,
    counterparty_iban TEXT NOT NULL,
    counterparty_bic TEXT NOT NULL,
    amount_cents BIGINT NOT NULL CHECK (amount_cents < 0),
    amount_currency TEXT NOT NULL CHECK (amount_currency = 'EUR'),
    description TEXT NOT NULL,
    bulk_request_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX transactions_bank_account_id_created_at_idx
    ON transactions (bank_account_id, created_at);

CREATE INDEX transactions_bulk_request_id_idx
    ON transactions (bulk_request_id);

CREATE TABLE idempotency_keys (
    id BIGSERIAL PRIMARY KEY,
    organization_iban TEXT NOT NULL,
    organization_bic TEXT NOT NULL,
    idempotency_key TEXT NOT NULL,
    request_hash TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('processing', 'succeeded', 'failed')),
    response_status INTEGER,
    bulk_request_id UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (organization_iban, organization_bic, idempotency_key)
);

COMMIT;
