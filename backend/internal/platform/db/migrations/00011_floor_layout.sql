-- +goose Up
-- Distribución del salón: sillas, forma y posición de cada mesa. Agrega una
-- terraza y dos salones privados pequeños de demostración (editables en el panel).
ALTER TABLE dining_tables ADD COLUMN IF NOT EXISTS seats smallint NOT NULL DEFAULT 4;
ALTER TABLE dining_tables ADD COLUMN IF NOT EXISTS shape text NOT NULL DEFAULT 'cuadrada';
ALTER TABLE dining_tables ADD COLUMN IF NOT EXISTS pos_x smallint;
ALTER TABLE dining_tables ADD COLUMN IF NOT EXISTS pos_y smallint;
ALTER TABLE dining_tables DROP CONSTRAINT IF EXISTS dining_tables_seats_check;
ALTER TABLE dining_tables ADD CONSTRAINT dining_tables_seats_check CHECK (seats BETWEEN 1 AND 12);
ALTER TABLE dining_tables DROP CONSTRAINT IF EXISTS dining_tables_shape_check;
ALTER TABLE dining_tables ADD CONSTRAINT dining_tables_shape_check CHECK (shape IN ('cuadrada','redonda','larga'));
ALTER TABLE dining_tables DROP CONSTRAINT IF EXISTS dining_tables_pos_check;
ALTER TABLE dining_tables ADD CONSTRAINT dining_tables_pos_check CHECK ((pos_x IS NULL OR pos_x BETWEEN 0 AND 7) AND (pos_y IS NULL OR pos_y BETWEEN 0 AND 5));

UPDATE dining_tables SET pos_x = (id - 1) % 3, pos_y = (id - 1) / 3 WHERE id BETWEEN 1 AND 6 AND pos_x IS NULL AND zone = 'Salón principal';

INSERT INTO dining_tables(id, zone, seats, shape, pos_x, pos_y) VALUES
  (7,  'Terraza', 2, 'redonda', 0, 0),
  (8,  'Terraza', 2, 'redonda', 1, 0),
  (9,  'Terraza', 4, 'redonda', 2, 0),
  (10, 'Terraza', 4, 'redonda', 1, 1),
  (11, 'Privado Nogal', 8, 'larga', 0, 0),
  (12, 'Privado Cava', 6, 'larga', 0, 0)
ON CONFLICT (id) DO NOTHING;

-- +goose Down
DELETE FROM dining_tables d WHERE d.id BETWEEN 7 AND 12
  AND NOT EXISTS (SELECT 1 FROM reservations r WHERE d.id = ANY(r.table_ids));
ALTER TABLE dining_tables DROP CONSTRAINT IF EXISTS dining_tables_pos_check;
ALTER TABLE dining_tables DROP CONSTRAINT IF EXISTS dining_tables_shape_check;
ALTER TABLE dining_tables DROP CONSTRAINT IF EXISTS dining_tables_seats_check;
ALTER TABLE dining_tables DROP COLUMN IF EXISTS pos_y;
ALTER TABLE dining_tables DROP COLUMN IF EXISTS pos_x;
ALTER TABLE dining_tables DROP COLUMN IF EXISTS shape;
ALTER TABLE dining_tables DROP COLUMN IF EXISTS seats;
