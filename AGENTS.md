# Lugano — Guía de Arquitectura, Stack y Reglas de Desarrollo (`AGENTS.md`)

Este documento define el alcance técnico, la arquitectura y las reglas obligatorias para construir la demo funcional del sistema de reservaciones, pagos, eventos y panel administrativo de **Lugano**.

---

## 1. Contexto y Reglas Generales
* **Idioma y moneda:** Todos los textos públicos y del panel deben estar en **español de México**, importes en **MXN** y horarios en la zona horaria del restaurante.
* **Tarifa base inicial:** `$100 MXN` por mesa (ej. 2 mesas = `$200 MXN`). Las reservas existentes deben conservar siempre la tarifa pactada al momento de crearse.
* **Entorno actual:** Demo funcional con base de datos persistente, integración en modo de prueba para Stripe y **WhatsApp Cloud API (Meta) en modo de pruebas gratuito**.

---

## 2. Identidad Visual y UX (Bloque 1)
* **Paleta de colores:**
  * Navegación / texto principal sobre acento: Azul tinta `#141925`
  * Fondos principales: Marfil `#F6F1E7`
  * Botón principal (CTA): Latón `#D2AE65` con texto `#141925`
  * Divisores: Nogal `#705035`
  * Textos secundarios: Grafito `#45433E`
* **Tipografía:**
  * Títulos públicos: `Baskervville`
  * Controles, formularios y dashboard: `Inter`
* **Accesibilidad:** Todos los estados (reserva, pago, WhatsApp) deben mostrarse con **texto explícito además de color**.
* **Prioridad móvil (Web pública):** Mostrar logo, «Reserva tu mesa», `$100 MXN por mesa`, fecha, personas y «Ver horarios» **antes de la galería**. Debajo del formulario: eventos publicados, contacto configurable y «Cotizar un evento privado».
* **Prioridad móvil (Dashboard):** Priorizar *Hoy*, *Reservaciones* y *Nueva reservación*; mostrar *Próximas llegadas* antes de las gráficas.

---

## 3. Stack Tecnológico Predefinido

### Backend (Go)
* **Lenguaje:** Go 1.23+
* **Router HTTP:** `github.com/go-chi/chi/v5`
* **Base de datos:** PostgreSQL 16 + `jackc/pgx/v5` + `sqlc` (queries tipadas) + `goose` (migraciones)
* **Sesiones y Auth:** `alexedwards/scs/v2` (cookies `HttpOnly`, `Secure`, `SameSite=Lax` persistidas en Postgres) + `golang.org/x/crypto/bcrypt`
* **Tareas programadas (Demo):** Goroutines con `time.Ticker` (cada 1 min) consultando PostgreSQL con `FOR UPDATE SKIP LOCKED` para:
  1. Liberar apartados vencidos.
  2. Enviar recordatorios de WhatsApp 2 horas antes.
  3. Procesar reintentos de notificaciones.
* **PDF de cotizaciones:** `johnfercher/maroto/v2`
* **Pagos:** `Stripe Checkout Sessions API`
* **WhatsApp:** Cliente estándar `net/http` contra Meta Graph API (Cloud API)
* **Validación y dev:** `go-playground/validator/v10`, `joho/godotenv`, `air` (hot reload)

### Frontend (React + TypeScript)
* **Core:** React + TypeScript + Vite
* **Estilos y UI:** Tailwind CSS + `shadcn/ui` (Radix)
* **Rutas:** React Router (rutas públicas + `/admin` protegido)
* **Estado de servidor:** TanStack Query (React Query)
* **Formularios y validación:** React Hook Form + Zod
* **Gráficas:** Recharts

### Infraestructura Local
* **Docker Compose:** Contenedor de `postgres:16` con volumen persistente.
* **Túnel HTTPS:** `cloudflared` o `ngrok` para recibir webhooks de prueba de Stripe.

---

## 4. Arquitectura: Vertical Slice + SOLID

El proyecto se organiza por **funcionalidades (Vertical Slices)** y no por capas globales. Cada módulo es autocontenido y fácil de leer por desarrolladores e IA.

```text
lugano/
├── AGENTS.md
├── docker-compose.yml
├── backend/
│   ├── cmd/api/main.go              # Ensamblaje de dependencias, router y workers
│   ├── internal/
│   │   ├── config/                  # Carga y validación de variables de entorno
│   │   ├── platform/                # Infraestructura pura (sin reglas de negocio)
│   │   │   ├── db/                  # Pool pgx, migraciones goose, código sqlc
│   │   │   ├── auth/                # Sesiones scs, middlewares RBAC y auditoría
│   │   │   ├── stripe/         # Adaptador concreto de Stripe
│   │   │   └── whatsapp/            # Adaptador concreto de Meta Cloud API
│   │   └── features/                # VERTICAL SLICES (1 carpeta = 1 módulo)
│   │       ├── reservations/        # Disponibilidad, creación, cancelación, llegadas
│   │       │   ├── create.go        # 1 archivo = 1 caso de uso (SRP)
│   │       │   ├── availability.go
│   │       │   ├── cancel.go
│   │       │   ├── ports.go         # Interfaces mínimas requeridas (DIP/ISP)
│   │       │   ├── repo.go          # Acceso a datos del módulo
│   │       │   ├── handler.go       # Endpoints HTTP y DTOs
│   │       │   └── create_test.go   # Pruebas unitarias con mocks
│   │       ├── payments/            # Checkout, webhooks idempotentes, cobro manual, reembolsos
│   │       ├── notifications/       # Aviso al dueño, worker de 2h, log y reintentos
│   │       ├── events/              # Eventos públicos/privados, bloqueos y conflictos
│   │       ├── quotes/              # Solicitudes, cotizaciones, PDF y conversión a evento
│   │       ├── reports/             # Métricas, ocupación, CSV
│   │       └── settings/            # Configuración del dueño, zonas, mesas, horarios, usuarios
│   └── go.mod
└── frontend/
    ├── src/
    │   ├── shared/                  # Componentes shadcn/ui, cliente API, tipos y utilidades
    │   └── features/
    │       ├── booking/             # Página pública, reserva, checkout y comprobante
    │       ├── reception/           # Inicio, próximas llegadas, salón por zona, agenda
    │       ├── payments/            # Listado, filtros, conciliación y reembolsos
    │       ├── events-quotes/       # Gestión de eventos y cotizador PDF
    │       ├── reports/             # Estadísticas y exportación CSV
    │       └── settings/            # Configuración general, mesas, horarios y usuarios
    └── package.json
```

### Reglas SOLID Obligatorias para el Código
1. **SRP (Responsabilidad Única):** Un archivo por caso de uso (`create.go`, `webhook.go`, `send_reminder.go`). Mantener archivos cortos (< 150–200 líneas).
2. **DIP (Inversión de Dependencias):** Los casos de uso en `internal/features/` **NUNCA** importan paquetes concretos de `internal/platform/whatsapp` o `internal/platform/stripe`. Siempre dependen de interfaces definidas en su propio `ports.go`.
3. **ISP (Segregación de Interfaces):** Definir interfaces pequeñas (1–3 métodos) específicas para cada consumidor.
4. **OCP (Abierto/Cerrado):** El cambio de credenciales de prueba a producción (Meta o Stripe) se realiza únicamente mediante variables de entorno y adaptadores en `internal/platform/`, sin tocar la lógica de negocio.

---

## 5. Reglas Críticas de Negocio y Seguridad

### Concurrencia y Disponibilidad (Bloques 2 y 4)
* Web, recepción y eventos comparten la misma disponibilidad en PostgreSQL.
* Toda operación que aparte, reasigne o bloquee mesas debe ejecutarse dentro de una **transacción de PostgreSQL** con bloqueo de filas (`SELECT ... FOR UPDATE`) para garantizar que dos intentos simultáneos sobre la última mesa solo otorguen el turno a uno.
* Al reprogramar una reserva, asegurar primero el nuevo horario antes de liberar el anterior.
* Si un apartado vence o el pago es rechazado, liberar automáticamente las mesas. Ante un cobro tardío con mesa ya reasignada, conservar el movimiento y abrir incidencia.

### Pagos e Idempotencia (Stripe)
* Validar webhooks en servidor (firma + consulta directa del estado real a Stripe).
* Registrar clave de idempotencia única en base de datos: un reenvío del mismo webhook debe producir **un único cobro, una única confirmación y un único aviso**.

### WhatsApp Cloud API — Modo de Pruebas Gratuito (Bloques 4, 6 y 7)
* **Proveedor:** Meta WhatsApp Cloud API directa (sin intermediarios de pago mensual), operando en **modo de pruebas gratuito**.
* **Limitación conocida:** El entorno de pruebas gratuito permite envíos únicamente a un máximo de **5 números de teléfono verificados manualmente** en Meta for Developers (ej. teléfono del dueño + números de prueba para validar recordatorios de cliente).
* **Token:** Usar token permanente de *System User* (Usuario del Sistema) en Meta Business Portfolio para evitar vencimientos cada 24 horas.
* **Aviso 1 — Al dueño (4.8):** Al confirmarse una reserva pagada, enviar plantilla de utilidad con: folio, fecha, hora, cliente, personas, mesa, importe y enlace privado.
* **Aviso 2 — Recordatorio al cliente 2 horas antes (4.10):** Worker programado que envía plantilla de utilidad con fecha, hora, personas y ubicación **2 horas antes** de la reservación, validando que siga confirmada/activa, no cancelada y no notificada previamente.
* **Tolerancia a fallos (4.9 y 7.6):** Registrar destinatario, tipo de aviso (`owner_alert` / `client_reminder`), identificador externo, fecha, estado y error. Un fallo de WhatsApp **nunca** cancela la reserva; crea un pendiente accionable en el dashboard con botón de reintento.

### Roles y Permisos (RBAC — Bloque 6)
* **`dueno` (Administrador):** Control total de usuarios, configuración general (logo, horarios, tarifas, vigencia de apartado, WhatsApp, políticas), cobros, reportes, eventos y cotizaciones.
* **`recepcion`:** Limitado a tareas operativas (agenda, llegadas, cambios de mesa, altas manuales). **Sin acceso** a configuración ni a cobros manuales, salvo que tenga activado el permiso específico `can_register_manual_payment`.
* **Auditoría:** Registrar `user_id` y timestamp en cambios de reservas, pagos y bloqueos.
* **Secretos:** Todas las credenciales van en variables de entorno (`.env` ignorado en Git; proveer `.env.example`).

---

## 6. Resumen de Módulos y Pruebas de Aceptación Clave

| Módulo | Requisitos Clave | Pruebas Críticas (Bloque 7) |
|---|---|---|
| **Reservas y Checkout** | Horarios reales, 1 mesa = $100 / 2 mesas = $200, apartado temporal, Stripe, folio y comprobante. | 7.1 (1 mesa móvil), 7.2 (2 mesas mismo folio), 7.3 (concurrencia web vs recepción), 7.4 (rechazo y vencimiento). |
| **Dashboard y Recepción** | Inicio, Reservaciones, Mesas/horarios, Pagos, Eventos, Cotizaciones, Estadísticas, Configuración. | 7.9 (restricciones de recepción y cobro manual). |
| **Pagos y WhatsApp** | Webhook idempotente, aviso al dueño (4.8), recordatorio 2h antes (4.10), log y reintentos (4.9). | 7.5 (reenvío webhook), 7.6 (fallo y reintento WhatsApp), 7.11 (recordatorio 2h una sola vez y cancelación). |
| **Eventos y Cotizaciones** | Eventos públicos/privados, detección de conflictos, cotizador con PDF y conversión a evento. | 7.7 (cotización aceptada -> evento privado -> mesas bloqueadas). |
| **Reportes** | Ingresos por fecha de cobro, visitas por fecha de servicio, ocupación en minutos, export CSV. | 7.8 (cobro lunes / visita viernes en reportes y CSV). |

---

## 7. Reglas para la IA al Desarrollar
1. **Un slice a la vez:** Implementar y probar un módulo completo antes de pasar al siguiente.
2. **No romper fronteras:** Nunca mezclar lógica de negocio en `handler.go` ni en `internal/platform/`.
3. **Pruebas obligatorias:** Cada caso de uso en `internal/features/*/` debe incluir pruebas unitarias (`*_test.go`) usando mocks de `ports.go` para cubrir el flujo exitoso y los casos de error.
4. **Orden sugerido de desarrollo:**
   1. `docker-compose.yml` + esquema SQL inicial y migraciones (`goose` + `sqlc`).
   2. `platform/auth` (login, sesiones, RBAC `dueno`/`recepcion`).
   3. `features/settings` (zonas, mesas, horarios, configuración del restaurante).
   4. `features/reservations` (disponibilidad con transacciones + creación + panel recepción).
   5. `features/payments` (Stripe + webhooks idempotentes + cobro manual).
   6. `features/notifications` (Meta Cloud API modo pruebas + aviso dueño + worker 2h + reintentos).
   7. `features/events` y `features/quotes` (eventos, conflictos, PDF y conversión).
   8. `features/reports` (métricas, ocupación y CSV) + verificación del Bloque 7.