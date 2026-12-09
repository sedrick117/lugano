-- +goose Up
CREATE TABLE IF NOT EXISTS quotes (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 customer text NOT NULL, phone text NOT NULL, title text NOT NULL,
 starts_at timestamptz NOT NULL, guests integer NOT NULL CHECK (guests BETWEEN 1 AND 24),
 items jsonb NOT NULL DEFAULT '[]', state text NOT NULL DEFAULT 'solicitada'
 CHECK (state IN ('solicitada','cotizada','aceptada')),
 created_at timestamptz NOT NULL DEFAULT now(),
 priced_by text, priced_at timestamptz, accepted_by text, accepted_at timestamptz
);
ALTER TABLE reservations ADD COLUMN IF NOT EXISTS quote_id uuid UNIQUE REFERENCES quotes;
ALTER TABLE reservations DROP CONSTRAINT IF EXISTS reservations_guests_check;
ALTER TABLE reservations ADD CONSTRAINT reservations_guests_check CHECK
 (guests BETWEEN 1 AND CASE WHEN quote_id IS NULL THEN 12 ELSE 24 END);
-- +goose Down
ALTER TABLE reservations DROP CONSTRAINT reservations_guests_check;
ALTER TABLE reservations ADD CONSTRAINT reservations_guests_check CHECK (guests BETWEEN 1 AND 12);
ALTER TABLE reservations DROP COLUMN quote_id;
DROP TABLE quotes;

