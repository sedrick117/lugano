-- +goose Up
ALTER TABLE reservations ADD COLUMN IF NOT EXISTS stripe_session_id text UNIQUE;
-- +goose Down
ALTER TABLE reservations DROP COLUMN stripe_session_id;
