$ErrorActionPreference = 'Stop'
$root = Split-Path $PSScriptRoot
$local = Join-Path $root '.local'
$data = Join-Path $local 'postgres'
$urlFile = Join-Path $local 'database-url'
New-Item -ItemType Directory -Force $local | Out-Null

function Check-Step($name) {
    if ($LASTEXITCODE -ne 0) { throw "Falló $name." }
}

if (-not (Test-Path (Join-Path $data 'PG_VERSION'))) {
    New-Item -ItemType Directory -Force $data | Out-Null
    $secret = [guid]::NewGuid().ToString('N') + [guid]::NewGuid().ToString('N')
    $keyfile = Join-Path $local 'init-password'
    Set-Content -Encoding ASCII -LiteralPath $keyfile -Value $secret
    try {
        initdb -D $data -U lugano --pwfile=$keyfile --auth=scram-sha-256 --encoding=UTF8 --locale=C
        Check-Step 'la inicialización de PostgreSQL'
        Set-Content -Encoding ASCII -LiteralPath $urlFile -Value ("postgresql://lugano:{0}@127.0.0.1:55438/postgres?sslmode=disable" -f $secret)
    } finally { Remove-Item -LiteralPath $keyfile -ErrorAction SilentlyContinue }
}
pg_ctl status -D $data *> $null
if ($LASTEXITCODE -ne 0) {
    $pgArgs = @('-D','".local/postgres"','-h','127.0.0.1','-p','55438')
    $pg = Start-Process (Get-Command postgres.exe).Source -ArgumentList $pgArgs -WorkingDirectory $root -WindowStyle Hidden -RedirectStandardError (Join-Path $local 'postgres.log') -PassThru
    for ($i=0; $i -lt 30; $i++) {
        if ($pg.HasExited) { throw 'PostgreSQL no pudo iniciar. Revisa .local/postgres.log.' }
        pg_isready -q -h 127.0.0.1 -p 55438
        if ($LASTEXITCODE -eq 0) { break }
        Start-Sleep -Seconds 1
    }
}
$env:DATABASE_URL = (Get-Content -Raw $urlFile).Trim()
$env:PGPASSWORD = ([uri]$env:DATABASE_URL).UserInfo.Split(':')[1]
$pgArgs = @('-X','-h','127.0.0.1','-p','55438','-U','lugano','-d','postgres','-v','ON_ERROR_STOP=1')
$schemaExists = psql @pgArgs -Atc "SELECT to_regclass('public.reservations') IS NOT NULL"
Check-Step 'la conexión con PostgreSQL'
if ($schemaExists -eq 'f') {
    $migration = Get-Content -Raw (Join-Path $root 'backend/internal/platform/db/migrations/00001_reservations.sql')
    ($migration -split '-- \+goose Down')[0] | psql @pgArgs -1 -f -
    Check-Step 'la migración inicial'
}
$checkoutSchema = psql @pgArgs -Atc "SELECT to_regclass('public.payments') IS NOT NULL"
Check-Step 'la versión del esquema de pagos'
if ($checkoutSchema -eq 'f') {
    $migration = Get-Content -Encoding UTF8 -Raw (Join-Path $root 'backend/internal/platform/db/migrations/00002_checkout.sql')
    ($migration -split '-- \+goose Down')[0] | psql @pgArgs -1 -f -
    Check-Step 'la migración de pagos'
}
$usersSchema = psql @pgArgs -Atc "SELECT to_regclass('public.admin_users') IS NOT NULL"
Check-Step 'la versión del esquema de usuarios'
if ($usersSchema -eq 'f') {
    $migration = Get-Content -Encoding UTF8 -Raw (Join-Path $root 'backend/internal/platform/db/migrations/00003_admin_users.sql')
    ($migration -split '-- \+goose Down')[0] | psql @pgArgs -1 -f -
    Check-Step 'la migración de usuarios del panel'
}
$occasionSchema = psql @pgArgs -Atc "SELECT EXISTS(SELECT 1 FROM information_schema.columns WHERE table_name='reservations' AND column_name='occasion')"
Check-Step 'la versión del esquema de ocasiones'
if ($occasionSchema -eq 'f') {
    $migration = Get-Content -Encoding UTF8 -Raw (Join-Path $root 'backend/internal/platform/db/migrations/00004_reservation_occasion.sql')
    ($migration -split '-- \+goose Down')[0] | psql @pgArgs -1 -f -
    Check-Step 'la migración de ocasiones especiales'
}

$migration = Get-Content -Encoding UTF8 -Raw (Join-Path $root 'backend/internal/platform/db/migrations/00005_stripe.sql')
($migration -split '-- \+goose Down')[0] | psql @pgArgs -1 -f -
Check-Step 'la migración de sesiones Stripe'

$migration = Get-Content -Encoding UTF8 -Raw (Join-Path $root 'backend/internal/platform/db/migrations/00006_quotes.sql')
($migration -split '-- \+goose Down')[0] | psql @pgArgs -1 -f -
Check-Step 'la migración de cotizaciones'

$hasOps = psql @pgArgs -Atc "SELECT to_regclass('public.service_config') IS NOT NULL"
Check-Step 'el esquema operativo'
if ($hasOps -eq 'f') {
    $migration = Get-Content -Encoding UTF8 -Raw (Join-Path $root 'backend/internal/platform/db/migrations/00007_operations.sql')
    ($migration -split '-- \+goose Down')[0] | psql @pgArgs -1 -f -
    Check-Step 'la migración de operaciones'
}
$hasSettings = psql @pgArgs -Atc "SELECT to_regclass('public.table_blocks') IS NOT NULL"
Check-Step 'el esquema de configuración y bloqueos'
if ($hasSettings -eq 'f') {
    $migration = Get-Content -Encoding UTF8 -Raw (Join-Path $root 'backend/internal/platform/db/migrations/00008_settings_and_audit.sql')
    ($migration -split '-- \+goose Down')[0] | psql @pgArgs -1 -f -
    Check-Step 'la migración de configuración y auditoría'
}
$hasWaNotifications = psql @pgArgs -Atc "SELECT to_regclass('public.whatsapp_notifications') IS NOT NULL"
Check-Step 'el esquema de notificaciones WhatsApp'
if ($hasWaNotifications -eq 'f') {
    $migration = Get-Content -Encoding UTF8 -Raw (Join-Path $root 'backend/internal/platform/db/migrations/00009_whatsapp_notifications.sql')
    ($migration -split '-- \+goose Down')[0] | psql @pgArgs -1 -f -
    Check-Step 'la migración de notificaciones WhatsApp'
}
$migration = Get-Content -Encoding UTF8 -Raw (Join-Path $root 'backend/internal/platform/db/migrations/00010_demo_ticket_whatsapp.sql')
($migration -split '-- \+goose Down')[0] | psql @pgArgs -1 -f -
Check-Step 'la migración de ticket, demo y WhatsApp'
$migration = Get-Content -Encoding UTF8 -Raw (Join-Path $root 'backend/internal/platform/db/migrations/00011_floor_layout.sql')
($migration -split '-- \+goose Down')[0] | psql @pgArgs -1 -f -
Check-Step 'la migración del plano del salón'
$migration = Get-Content -Encoding UTF8 -Raw (Join-Path $root 'backend/internal/platform/db/migrations/00012_reservation_changes.sql')
($migration -split '-- \+goose Down')[0] | psql @pgArgs -1 -f -
Check-Step 'la migración de avisos de cambio'
$dotenv = Join-Path $root '.env'
if (Test-Path $dotenv) {
    foreach ($line in Get-Content -Encoding UTF8 $dotenv) {
        if ($line -match '^\s*(STRIPE_SECRET_KEY|STRIPE_WEBHOOK_SECRET|PUBLIC_BASE_URL|WA_BRIDGE_URL|WA_BRIDGE_TOKEN|OWNER_WHATSAPP_PHONE)\s*=(.*)$') {
            $value = $Matches[2].Trim().Trim('"').Trim("'")
            if ($value) { [Environment]::SetEnvironmentVariable($Matches[1],$value,'Process') }
        }
    }
}
Push-Location (Join-Path $root 'frontend')
try {
    if (-not (Test-Path 'node_modules')) { npm.cmd ci; Check-Step 'npm ci' }
    npm.cmd run build
    Check-Step 'la compilación del sitio'
} finally { Pop-Location }
Push-Location (Join-Path $root 'backend')
try {
    $exe = Join-Path $local 'lugano.exe'
    $running = Get-Process -Name lugano -ErrorAction SilentlyContinue | Where-Object { $_.Path -eq $exe }
    $build = Join-Path $local 'lugano-next.exe'
    go build -o $build ./cmd/api
    Check-Step 'la compilación de la API'
    if ($running) { $running | Stop-Process; $running | Wait-Process -ErrorAction SilentlyContinue }
    # Windows puede tardar en soltar el ejecutable recién detenido.
    for ($try = 1; $try -le 20; $try++) {
        try { Copy-Item -Force -LiteralPath $build -Destination $exe -ErrorAction Stop; break }
        catch { if ($try -eq 20) { throw }; Start-Sleep -Milliseconds 500 }
    }
    Remove-Item -LiteralPath $build
    Start-Process $exe -WorkingDirectory (Get-Location).Path -WindowStyle Hidden -RedirectStandardError (Join-Path $local 'api.log')
    Write-Output 'Demo local en http://127.0.0.1:8786'
} finally { Pop-Location }

