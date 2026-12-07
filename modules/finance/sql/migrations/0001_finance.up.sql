CREATE TABLE finance_accounts (
    user_id uuid PRIMARY KEY,
    free_micros bigint NOT NULL CHECK (free_micros >= 0)
);

CREATE TABLE finance_leases (
    id uuid PRIMARY KEY,
    node text NOT NULL,
    user_id uuid NOT NULL REFERENCES finance_accounts (user_id),
    micros bigint NOT NULL CHECK (micros >= 0),
    heartbeat_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL,
    UNIQUE (node, user_id)
);

CREATE INDEX finance_leases_expires_idx ON finance_leases (expires_at);

CREATE TABLE finance_transactions (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL,
    node text,
    kind text NOT NULL CHECK (kind IN ('credit', 'debit', 'spend')),
    amount_micros bigint NOT NULL CHECK (amount_micros > 0),
    window_start timestamptz,
    idempotency_key text NOT NULL,
    comment text,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (idempotency_key)
);

CREATE INDEX finance_transactions_user_created_idx
    ON finance_transactions (user_id, created_at DESC);

CREATE TABLE finance_transaction_campaigns (
    transaction_id uuid NOT NULL REFERENCES finance_transactions (id),
    campaign_id uuid NOT NULL,
    amount_micros bigint NOT NULL CHECK (amount_micros > 0),
    PRIMARY KEY (transaction_id, campaign_id)
);
