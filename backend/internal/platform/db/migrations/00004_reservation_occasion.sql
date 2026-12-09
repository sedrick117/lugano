-- +goose Up
ALTER TABLE reservations
    ADD COLUMN IF NOT EXISTS occasion text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS notes text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE reservations
    DROP COLUMN IF EXISTS notes,
    DROP COLUMN IF EXISTS occasion;
