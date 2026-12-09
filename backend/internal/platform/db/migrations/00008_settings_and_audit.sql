-- +goose Up
ALTER TABLE service_config
  ADD COLUMN IF NOT EXISTS contact_phones text NOT NULL DEFAULT '618 130 1040 · 618 130 1548 · 618 832 9823',
  ADD COLUMN IF NOT EXISTS contact_address text NOT NULL DEFAULT 'Blvd. Guadiana L18 y L19, Fracc. Lomas del Parque',
  ADD COLUMN IF NOT EXISTS instagram_handle text NOT NULL DEFAULT '@lugano1994',
  ADD COLUMN IF NOT EXISTS whatsapp_phone text NOT NULL DEFAULT '';

ALTER TABLE payments
  ADD COLUMN IF NOT EXISTS method text NOT NULL DEFAULT 'stripe',
  ADD COLUMN IF NOT EXISTS reference text NOT NULL DEFAULT '';

ALTER TABLE operations_log
  ADD COLUMN IF NOT EXISTS detail text NOT NULL DEFAULT '';

ALTER TABLE public_events
  ADD COLUMN IF NOT EXISTS updated_at timestamptz NOT NULL DEFAULT now();

CREATE TABLE IF NOT EXISTS stripe_events (
  id text PRIMARY KEY,
  event_type text NOT NULL,
  received_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS table_blocks (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  title text NOT NULL,
  starts_at timestamptz NOT NULL,
  table_ids smallint[] NOT NULL CHECK (cardinality(table_ids) > 0),
  notes text NOT NULL DEFAULT '',
  created_by text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS table_blocks_starts_at ON table_blocks(starts_at);

-- +goose Down
DROP TABLE IF EXISTS table_blocks;
DROP TABLE IF EXISTS stripe_events;
ALTER TABLE public_events DROP COLUMN IF EXISTS updated_at;
ALTER TABLE operations_log DROP COLUMN IF EXISTS detail;
ALTER TABLE payments DROP COLUMN IF EXISTS reference, DROP COLUMN IF EXISTS method;
ALTER TABLE service_config
  DROP COLUMN IF EXISTS whatsapp_phone,
  DROP COLUMN IF EXISTS instagram_handle,
  DROP COLUMN IF EXISTS contact_address,
  DROP COLUMN IF EXISTS contact_phones;
