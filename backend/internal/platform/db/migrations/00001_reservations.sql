-- +goose Up
CREATE TABLE dining_tables (id smallint PRIMARY KEY);
INSERT INTO dining_tables SELECT generate_series(1,6);
CREATE TABLE reservations (
    folio uuid PRIMARY KEY,
    starts_at timestamptz NOT NULL,
    guest_name text NOT NULL,
    guests smallint NOT NULL CHECK (guests BETWEEN 1 AND 12),
    table_ids smallint[] NOT NULL CHECK (cardinality(table_ids)>0),
    unit_price_mxn integer NOT NULL CHECK (unit_price_mxn>0),
    expires_at timestamptz NOT NULL,
    status text NOT NULL DEFAULT 'apartado' CHECK (status IN ('apartado','vencido'))
);
CREATE INDEX reservations_slot ON reservations(starts_at,expires_at) WHERE status='apartado';
-- +goose Down
DROP TABLE reservations;
DROP TABLE dining_tables;
