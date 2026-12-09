#!/bin/sh
set -e

if [ -z "$DATABASE_URL" ]; then
  echo "Falta DATABASE_URL" >&2
  exit 1
fi

run_up() {
  awk '/-- \+goose Down/{exit} {print}' "$1" | psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -1 -f -
}

check_table() {
  psql "$DATABASE_URL" -Atc "SELECT to_regclass('public.$1') IS NOT NULL"
}

if [ "$(check_table reservations)" = "f" ]; then
  run_up "./internal/platform/db/migrations/00001_reservations.sql"
fi

if [ "$(check_table payments)" = "f" ]; then
  run_up "./internal/platform/db/migrations/00002_checkout.sql"
fi

if [ "$(check_table admin_users)" = "f" ]; then
  run_up "./internal/platform/db/migrations/00003_admin_users.sql"
fi

has_occasion=$(psql "$DATABASE_URL" -Atc "SELECT EXISTS(SELECT 1 FROM information_schema.columns WHERE table_name='reservations' AND column_name='occasion')")
if [ "$has_occasion" = "f" ]; then
  run_up "./internal/platform/db/migrations/00004_reservation_occasion.sql"
fi

run_up "./internal/platform/db/migrations/00005_stripe.sql"
run_up "./internal/platform/db/migrations/00006_quotes.sql"

if [ "$(check_table service_config)" = "f" ]; then
  run_up "./internal/platform/db/migrations/00007_operations.sql"
fi

if [ "$(check_table table_blocks)" = "f" ]; then
  run_up "./internal/platform/db/migrations/00008_settings_and_audit.sql"
fi

if [ "$(check_table whatsapp_notifications)" = "f" ]; then
  run_up "./internal/platform/db/migrations/00009_whatsapp_notifications.sql"
fi

run_up "./internal/platform/db/migrations/00010_demo_ticket_whatsapp.sql"
run_up "./internal/platform/db/migrations/00011_floor_layout.sql"
run_up "./internal/platform/db/migrations/00012_reservation_changes.sql"

exec ./lugano
