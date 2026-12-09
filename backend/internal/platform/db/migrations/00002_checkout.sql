-- +goose Up
ALTER TABLE reservations ADD COLUMN phone text, ADD COLUMN checkout_url text, ADD COLUMN confirmed_payment text;
ALTER TABLE reservations DROP CONSTRAINT reservations_status_check;
ALTER TABLE reservations ADD CHECK (status IN ('apartado','vencido','confirmada','rechazada','incidencia'));
CREATE TABLE payments (
 id text PRIMARY KEY, folio uuid NOT NULL REFERENCES reservations,
 status text NOT NULL, amount numeric NOT NULL, currency text NOT NULL,
 approved_at timestamptz, updated_at timestamptz NOT NULL, incident text NOT NULL DEFAULT ''
);
CREATE INDEX payments_folio ON payments(folio);
CREATE TABLE owner_alerts (folio uuid PRIMARY KEY REFERENCES reservations, created_at timestamptz NOT NULL DEFAULT now());
CREATE TABLE admin_sessions (token_hash bytea PRIMARY KEY, role text NOT NULL CHECK (role='dueno'), expires_at timestamptz NOT NULL);
-- +goose Down
ALTER TABLE reservations DROP CONSTRAINT reservations_status_check;
ALTER TABLE reservations ADD CHECK (status IN ('apartado','vencido'));
DROP TABLE admin_sessions,owner_alerts,payments;
ALTER TABLE reservations DROP COLUMN phone,DROP COLUMN checkout_url,DROP COLUMN confirmed_payment;