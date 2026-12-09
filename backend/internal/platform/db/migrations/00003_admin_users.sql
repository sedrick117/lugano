-- +goose Up
CREATE TABLE admin_users (
    id serial PRIMARY KEY,
    username text UNIQUE NOT NULL,
    display_name text NOT NULL,
    role text NOT NULL CHECK (role IN ('dueno', 'recepcion')),
    can_register_manual_payment boolean NOT NULL DEFAULT false,
    password_hash text NOT NULL,
    active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT admin_users_username_lower CHECK (username = lower(trim(username)) AND username <> '')
);

ALTER TABLE admin_sessions DROP CONSTRAINT IF EXISTS admin_sessions_role_check;
ALTER TABLE admin_sessions ADD CONSTRAINT admin_sessions_role_check CHECK (role IN ('dueno', 'recepcion'));
ALTER TABLE admin_sessions ADD COLUMN IF NOT EXISTS username text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE admin_sessions DROP COLUMN IF EXISTS username;
ALTER TABLE admin_sessions DROP CONSTRAINT IF EXISTS admin_sessions_role_check;
ALTER TABLE admin_sessions ADD CONSTRAINT admin_sessions_role_check CHECK (role = 'dueno');
DROP TABLE IF EXISTS admin_users;
