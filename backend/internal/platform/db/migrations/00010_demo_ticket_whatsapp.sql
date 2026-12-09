-- +goose Up
-- Pago de demostración, destinatarios de WhatsApp, registro de entrada por QR y carta pública.
ALTER TABLE service_config
  ADD COLUMN IF NOT EXISTS demo_payments boolean NOT NULL DEFAULT true,
  ADD COLUMN IF NOT EXISTS notify_phones text[] NOT NULL DEFAULT '{}',
  ADD COLUMN IF NOT EXISTS bot_phone text NOT NULL DEFAULT '';

-- El teléfono único anterior pasa a la lista de destinatarios.
UPDATE service_config
   SET notify_phones = ARRAY[whatsapp_phone]
 WHERE whatsapp_phone <> '' AND cardinality(notify_phones) = 0;

ALTER TABLE reservations ADD COLUMN IF NOT EXISTS checkin_by text NOT NULL DEFAULT '';

ALTER TABLE owner_alerts ADD COLUMN IF NOT EXISTS processed_at timestamptz;
-- Los avisos ya enviados con el esquema anterior no se repiten.
UPDATE owner_alerts oa SET processed_at = now()
 WHERE processed_at IS NULL
   AND EXISTS (SELECT 1 FROM whatsapp_notifications wn WHERE wn.folio = oa.folio AND wn.kind = 'owner_alert');

-- Un aviso por folio, tipo y destinatario (antes: uno por folio y tipo).
ALTER TABLE whatsapp_notifications DROP CONSTRAINT IF EXISTS whatsapp_notifications_folio_kind_key;
CREATE UNIQUE INDEX IF NOT EXISTS whatsapp_notifications_once
  ON whatsapp_notifications(folio, kind, recipient);
ALTER TABLE whatsapp_notifications DROP CONSTRAINT IF EXISTS whatsapp_notifications_kind_check;
ALTER TABLE whatsapp_notifications ADD CONSTRAINT whatsapp_notifications_kind_check
  CHECK (kind IN ('owner_alert', 'client_reminder', 'client_confirmation')) NOT VALID;

CREATE TABLE IF NOT EXISTS menu_items (
  id serial PRIMARY KEY,
  category text NOT NULL,
  name text NOT NULL,
  description text NOT NULL DEFAULT '',
  price_mxn integer CHECK (price_mxn IS NULL OR price_mxn > 0),
  position integer NOT NULL DEFAULT 0,
  active boolean NOT NULL DEFAULT true
);

INSERT INTO menu_items (category, name, description, position)
SELECT * FROM (VALUES
  ('Entradas', 'Carpaccio de res', 'Láminas finas de res con aceite de oliva, alcaparras y parmesano', 10),
  ('Entradas', 'Pan artesanal de la casa', 'Recién horneado en nuestro horno de ladrillo', 20),
  ('Entradas', 'Ensalada de la casa', 'Hojas frescas, nuez y aderezo de la casa', 30),
  ('Pastas', 'Fettuccine Alfredo', 'Pasta larga en salsa cremosa de parmesano', 1010),
  ('Pastas', 'Spaghetti a la carbonara', 'Tocino, yema y queso pecorino', 1020),
  ('Pastas', 'Lasaña tradicional', 'Capas de pasta, boloñesa y bechamel gratinada', 1030),
  ('Pizzas al horno de ladrillo', 'Margarita', 'Jitomate, mozzarella y albahaca', 2010),
  ('Pizzas al horno de ladrillo', 'Pepperoni', 'Salsa de la casa, mozzarella y pepperoni', 2020),
  ('Pizzas al horno de ladrillo', 'Lugano', 'La especialidad de la casa, al estilo Lugano', 2030),
  ('Cortes y pescados', 'Filete Lugano', 'Filete de res con queso, pesto, jamón serrano y salsa de champiñones al vino tinto', 3010),
  ('Cortes y pescados', 'Salmón Real', 'Salmón en salsa de camarones con reducción de vino espumoso', 3020),
  ('Cortes y pescados', 'Salmón en salsa de miel', 'Uno de los platillos más pedidos de la casa', 3030),
  ('Postres', 'Tiramisú', 'El clásico italiano con licor de café y mascarpone', 4010),
  ('Postres', 'Pay de limón', 'Receta de la casa', 4020)
) AS seed(category, name, description, position)
WHERE NOT EXISTS (SELECT 1 FROM menu_items);

-- +goose Down
DROP TABLE IF EXISTS menu_items;
DROP INDEX IF EXISTS whatsapp_notifications_once;
ALTER TABLE whatsapp_notifications DROP CONSTRAINT IF EXISTS whatsapp_notifications_kind_check;
ALTER TABLE whatsapp_notifications ADD CONSTRAINT whatsapp_notifications_kind_check
  CHECK (kind IN ('owner_alert', 'client_reminder'));
ALTER TABLE owner_alerts DROP COLUMN IF EXISTS processed_at;
ALTER TABLE reservations DROP COLUMN IF EXISTS checkin_by;
ALTER TABLE service_config
  DROP COLUMN IF EXISTS bot_phone,
  DROP COLUMN IF EXISTS notify_phones,
  DROP COLUMN IF EXISTS demo_payments;
