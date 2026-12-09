-- +goose Up
CREATE TABLE IF NOT EXISTS whatsapp_notifications (
    id bigserial PRIMARY KEY,
    folio uuid NOT NULL REFERENCES reservations(folio) ON DELETE CASCADE,
    kind text NOT NULL CHECK (kind IN ('owner_alert', 'client_reminder')),
    recipient text NOT NULL,
    message_body text NOT NULL,
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'sent', 'failed')),
    external_id text NOT NULL DEFAULT '',
    error_message text NOT NULL DEFAULT '',
    attempts integer NOT NULL DEFAULT 0,
    sent_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (folio, kind)
);

CREATE INDEX IF NOT EXISTS whatsapp_notifications_status_idx
    ON whatsapp_notifications(status, created_at);

-- +goose Down
DROP TABLE IF EXISTS whatsapp_notifications;
