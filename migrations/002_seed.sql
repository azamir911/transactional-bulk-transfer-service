BEGIN;

INSERT INTO bank_accounts (
    organization_name,
    iban,
    bic,
    balance_cents
) VALUES (
    'ACME Corp',
    'FR10474608000002006107XXXXX',
    'OIVUSCLQXXX',
    10000000
)
ON CONFLICT (iban, bic) DO UPDATE
SET organization_name = EXCLUDED.organization_name,
    balance_cents = EXCLUDED.balance_cents,
    updated_at = now();

COMMIT;
