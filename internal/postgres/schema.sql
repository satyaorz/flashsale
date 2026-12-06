CREATE SCHEMA IF NOT EXISTS flashsale;

CREATE TABLE IF NOT EXISTS flashsale.sales (
    id text PRIMARY KEY CHECK (id COLLATE "C" ~ '^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$'),
    strategy text NOT NULL CHECK (strategy IN ('for_update', 'optimistic', 'atomic')),
    stock integer NOT NULL CHECK (stock BETWEEN 1 AND 100000),
    remaining integer NOT NULL CHECK (remaining BETWEEN 0 AND stock),
    version integer NOT NULL DEFAULT 0 CHECK (version = stock - remaining),
    created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);

CREATE TABLE IF NOT EXISTS flashsale.receipts (
    sale_id text NOT NULL REFERENCES flashsale.sales (id),
    buyer text NOT NULL CHECK (buyer COLLATE "C" ~ '^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$'),
    ticket integer NOT NULL CHECK (ticket > 0),
    issued_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    PRIMARY KEY (sale_id, buyer),
    UNIQUE (sale_id, ticket)
);
