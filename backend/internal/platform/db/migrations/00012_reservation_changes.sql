-- +goose Up
-- Cambios de horario o mesa hechos desde el panel: el worker avisa al cliente y al restaurante.
CREATE TABLE IF NOT EXISTS reservation_changes (
  id bigserial PRIMARY KEY,
  folio uuid NOT NULL REFERENCES reservations(folio) ON DELETE CASCADE,
  actor text NOT NULL,
  prev_starts_at timestamptz NOT NULL,
  prev_table_ids smallint[] NOT NULL,
  prev_zone text NOT NULL DEFAULT '',
  notify_client boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now(),
  processed_at timestamptz
);
CREATE INDEX IF NOT EXISTS reservation_changes_pending
  ON reservation_changes(created_at) WHERE processed_at IS NULL;

-- Un folio puede tener varios avisos de cambio: se distinguen por change_id.
ALTER TABLE whatsapp_notifications ADD COLUMN IF NOT EXISTS change_id bigint NOT NULL DEFAULT 0;
DROP INDEX IF EXISTS whatsapp_notifications_once;
CREATE UNIQUE INDEX IF NOT EXISTS whatsapp_notifications_once
  ON whatsapp_notifications(folio, kind, recipient, change_id);
ALTER TABLE whatsapp_notifications DROP CONSTRAINT IF EXISTS whatsapp_notifications_kind_check;
ALTER TABLE whatsapp_notifications ADD CONSTRAINT whatsapp_notifications_kind_check
  CHECK (kind IN ('owner_alert', 'client_reminder', 'client_confirmation', 'client_change', 'owner_change', 'client_pending'));

-- +goose Down
DELETE FROM whatsapp_notifications WHERE kind IN ('client_change', 'owner_change', 'client_pending');
ALTER TABLE whatsapp_notifications DROP CONSTRAINT IF EXISTS whatsapp_notifications_kind_check;
ALTER TABLE whatsapp_notifications ADD CONSTRAINT whatsapp_notifications_kind_check
  CHECK (kind IN ('owner_alert', 'client_reminder', 'client_confirmation'));
DROP INDEX IF EXISTS whatsapp_notifications_once;
CREATE UNIQUE INDEX IF NOT EXISTS whatsapp_notifications_once
  ON whatsapp_notifications(folio, kind, recipient);
ALTER TABLE whatsapp_notifications DROP COLUMN IF EXISTS change_id;
DROP TABLE IF EXISTS reservation_changes;
