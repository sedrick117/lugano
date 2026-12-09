import { useCallback, useEffect, useMemo, useState } from 'react'
import type { FormEvent } from 'react'
import {
  addDaysIso,
  addMonthsIso,
  dayKey,
  formatDateShort,
  formatMoney,
  formatTime12,
  shortIsoDay,
  shortIsoDayYear,
} from '../../shared/format'
import { states } from '../booking/Receipt'
import { occasionOptions } from '../booking/occasions'
import { EventsAdmin } from '../events-quotes/EventsAdmin'
import { Quotes } from '../events-quotes/Quotes'
import { SettingsAdmin } from '../settings/SettingsAdmin'
import { AnalyticsPair, Statistics } from './Analytics'
import { BrandMark } from './BrandMark'
import { DateSelector } from './DateSelector'
import { FloorGrid } from './FloorGrid'
import { NewReservationPanel } from './NewReservationPanel'
import { PaymentsView } from './PaymentsView'
import { ReservationRow } from './ReservationRow'
import type { Payload } from './types'
import './dashboard.css'

type SessionUser = {
  usuario: string
  nombre: string
  rol: 'dueno' | 'recepcion'
  puedeCobroManual: boolean
}

type Section =
  | 'Inicio'
  | 'Reservaciones'
  | 'Salón'
  | 'Cotizaciones'
  | 'Eventos'
  | 'Pagos'
  | 'Estadísticas'
  | 'Configuración'
  | 'Módulos'
type ResScope = 'vigentes' | 'dia' | 'todas'

function Icon({
  name,
}: {
  name:
    | 'home'
    | 'list'
    | 'grid'
    | 'card'
    | 'chart'
    | 'layers'
    | 'calendar'
    | 'settings'
    | 'alert'
    | 'external'
    | 'logout'
}) {
  const common = {
    width: 16,
    height: 16,
    viewBox: '0 0 24 24',
    fill: 'none',
    stroke: 'currentColor',
    strokeWidth: 1.5,
    strokeLinecap: 'round' as const,
    strokeLinejoin: 'round' as const,
    'aria-hidden': true,
  }
  switch (name) {
    case 'home':
      return <svg {...common}><path d="M3 10.5 12 3l9 7.5V21h-6v-6h-6v6H3z" /></svg>
    case 'list':
      return <svg {...common}><path d="M8 6h13M8 12h13M8 18h13M3 6h.01M3 12h.01M3 18h.01" /></svg>
    case 'grid':
      return <svg {...common}><rect x="3" y="3" width="7" height="7" rx="1" /><rect x="14" y="3" width="7" height="7" rx="1" /><rect x="3" y="14" width="7" height="7" rx="1" /><rect x="14" y="14" width="7" height="7" rx="1" /></svg>
    case 'card':
      return <svg {...common}><rect x="2" y="5" width="20" height="14" rx="2" /><path d="M2 10h20" /></svg>
    case 'chart':
      return <svg {...common}><path d="M3 3v18h18" /><path d="m7 14 4-4 4 3 5-6" /></svg>
    case 'layers':
      return <svg {...common}><path d="m12 3 9 5-9 5-9-5 9-5z" /><path d="m3 13 9 5 9-5" /><path d="m3 18 9 5 9-5" /></svg>
    case 'calendar':
      return <svg {...common}><rect x="3" y="4" width="18" height="18" rx="2" /><path d="M16 2v4M8 2v4M3 10h18" /></svg>
    case 'settings':
      return <svg {...common}><circle cx="12" cy="12" r="3" /><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09a1.65 1.65 0 0 0-1-1.51 1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09a1.65 1.65 0 0 0 1.51-1 1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9c.26.6.85 1 1.51 1H21a2 2 0 1 1 0 4h-.09c-.66 0-1.25.4-1.51 1Z" /></svg>
    case 'alert':
      return <svg {...common}><circle cx="12" cy="12" r="9" /><path d="M12 8v4M12 16h.01" /></svg>
    case 'external':
      return <svg {...common}><path d="M15 3h6v6M10 14 21 3M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6" /></svg>
    case 'logout':
      return <svg {...common}><path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4M16 17l5-5-5-5M21 12H9" /></svg>
  }
}

function ModulesStatus() {
  const [stripeStatus, setStripeStatus] = useState('Consultando')
  useEffect(() => {
    fetch('/api/pagos/configuracion')
      .then(r => r.json())
      .then(d => setStripeStatus(d.activo ? 'Modo de prueba' : 'Pendiente de configuración'))
      .catch(() => setStripeStatus('Sin conexión'))
  }, [])
  const items = [
    {
      name: 'Acceso con usuarios, roles y permisos granulares',
      status: 'Operando',
      detail: 'Autenticación bcrypt, segregación de datos financieros en servidor y permiso de cobro manual',
    },
    {
      name: 'Reservaciones, recepción y disponibilidad transaccional',
      status: 'Operando',
      detail: 'Alta desde panel, llegadas reales, cambio de mesas, reprogramación y cancelación',
    },
    {
      name: 'Stripe Checkout, webhook idempotente, cobro manual y reembolsos',
      status: stripeStatus,
      detail: 'Verificación, liberación por rechazo, cobros manuales y reembolsos desde el panel',
    },
    {
      name: 'Agenda, salón por zonas, estadísticas y exportación CSV/Excel',
      status: 'Operando',
      detail: 'Comensales atendidos por llegada real, ocupación y reportes diarios',
    },
    {
      name: 'Eventos públicos del carrusel y bloqueos independientes',
      status: 'Operando',
      detail: 'Publicación de eventos en carrusel y bloqueo transaccional de zonas/mesas',
    },
    {
      name: 'Cotizaciones y PDF',
      status: 'Operando',
      detail: 'Solicitudes, conceptos en MXN, PDF y conversión a evento privado',
    },
    {
      name: 'Configuración general, tarifas, horarios, políticas y auditoría',
      status: 'Operando',
      detail: 'Administración desde panel y bitácora operativa en PostgreSQL',
    },
    {
      name: 'WhatsApp Cloud API (aviso dueño y recordatorio 2h)',
      status: 'Pendiente de activación',
      detail: 'Requiere credenciales aprobadas de Meta Cloud API y plantillas activas',
    },
  ]
  return (
    <>
      <div className="section-head">
        <div>
          <h2>Módulos del sistema</h2>
          <p className="muted-sub">Estado real frente al checklist de requisitos y arquitectura</p>
        </div>
      </div>
      <div className="modules-list">
        {items.map(item => (
          <div key={item.name} className="module-row">
            <div>
              <strong>{item.name}</strong>
              <p className="muted-sub">{item.detail}</p>
            </div>
            <span
              className={
                item.status === 'Operando' || item.status === 'Modo de prueba'
                  ? 'status-pill status-confirmada'
                  : 'status-pill status-apartado'
              }
            >
              <span className="status-dot" aria-hidden="true" />
              <span>{item.status}</span>
            </span>
          </div>
        ))}
      </div>
    </>
  )
}

export function Dashboard() {
  const [data, setData] = useState<Payload>()
  const [user, setUser] = useState<SessionUser>()
  const [login, setLogin] = useState(false)
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [view, setView] = useState<Section>('Inicio')
  const [selectedDay, setSelectedDay] = useState('')
  const [resScope, setResScope] = useState<ResScope>('vigentes')
  const [query, setQuery] = useState('')
  const [filter, setFilter] = useState('')
  const [occasionFilter, setOccasionFilter] = useState('')
  const [showNewBooking, setShowNewBooking] = useState(false)
  const [busy, setBusy] = useState(false)

  const load = useCallback(async () => {
    try {
      const [agendaRes, meRes] = await Promise.all([
        fetch('/api/admin/agenda', { cache: 'no-store' }),
        fetch('/api/admin/me', { cache: 'no-store' }),
      ])
      if (agendaRes.status === 401 || meRes.status === 401) {
        setData(undefined)
        setUser(undefined)
        setLogin(true)
        return
      }
      if (!agendaRes.ok) throw Error()
      const payload: Payload = await agendaRes.json()
      if (meRes.ok) {
        setUser(await meRes.json())
      }
      setData(payload)
      setSelectedDay(prev => prev || dayKey(payload.ahora))
      setLogin(false)
      setError('')
    } catch {
      setError('No pudimos actualizar la agenda. Vuelve a intentar')
    }
  }, [])

  useEffect(() => {
    void load()
  }, [load])

  useEffect(() => {
    if (!data) return
    const timer = setInterval(load, 30000)
    return () => clearInterval(timer)
  }, [!!data, load])

  async function enter(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setError('')
    try {
      const r = await fetch('/api/admin/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ usuario: username, contrasena: password }),
      })
      if (!r.ok) throw Error(await r.text())
      const session: SessionUser = await r.json()
      setUser(session)
      setPassword('')
      await load()
    } catch (e) {
      setError(e instanceof Error ? e.message : 'No se pudo iniciar sesión')
    } finally {
      setBusy(false)
    }
  }

  async function exit() {
    try {
      const r = await fetch('/api/admin/logout', { method: 'POST' })
      if (!r.ok && r.status !== 401) throw Error()
      setData(undefined)
      setUser(undefined)
      setLogin(true)
      setView('Inicio')
      setShowNewBooking(false)
      setError('')
    } catch {
      setError('No se pudo cerrar la sesión')
    }
  }

  const todayStr = data ? dayKey(data.ahora) : ''
  const horizonEnd = todayStr ? addMonthsIso(todayStr, 12) : ''
  const activeDay = selectedDay || todayStr
  const isOwner = user?.rol === 'dueno'
  const canManualPayment = Boolean(user && (user.rol === 'dueno' || user.puedeCobroManual))
  const totalTables = data?.mesas?.length || 6

  const reservedCounts = useMemo(() => {
    const counts: Record<string, number> = {}
    if (!data || !todayStr) return counts
    for (const r of data.reservas) {
      if (r.estado === 'vencido' || r.estado === 'rechazada' || r.estado === 'cancelada') continue
      const d = dayKey(r.inicio)
      if (d >= todayStr && d <= horizonEnd) {
        counts[d] = (counts[d] || 0) + 1
      }
    }
    return counts
  }, [data, todayStr, horizonEnd])

  const dayReservations = data?.reservas.filter(r => dayKey(r.inicio) === activeDay) || []
  const dayConfirmed = dayReservations.filter(r => r.estado === 'confirmada')
  const dayGuests = dayConfirmed.reduce((n, r) => n + r.personas, 0)
  const occupiedTables = new Set(dayConfirmed.flatMap(r => r.mesas)).size
  const dayCash = data?.cobros.find(c => c.dia === activeDay)?.total || 0

  const upcoming12m = useMemo(() => {
    if (!data || !todayStr) return []
    return data.reservas
      .filter(r => {
        const d = dayKey(r.inicio)
        return d >= todayStr && d <= horizonEnd
      })
      .sort((a, b) => a.inicio.localeCompare(b.inicio))
  }, [data, todayStr, horizonEnd])

  const arrivals = upcoming12m.filter(r => r.estado === 'confirmada')
  const waiting = upcoming12m.filter(r => r.estado === 'apartado')
  const incidents = data?.reservas.filter(r => Boolean(r.incidencia) || r.estado === 'incidencia') || []

  const overviewSeries = useMemo(() => {
    if (!data) return []
    const min = addDaysIso(todayStr, -6)
    const map = new Map<string, { ingresos: number; reservas: number }>()
    for (let i = 6; i >= 0; i--) {
      map.set(addDaysIso(todayStr, -i), { ingresos: 0, reservas: 0 })
    }
    for (const c of data.cobros) {
      if (c.dia >= min && c.dia <= todayStr) {
        const cur = map.get(c.dia) || { ingresos: 0, reservas: 0 }
        cur.ingresos += c.total
        map.set(c.dia, cur)
      }
    }
    for (const r of data.reservas) {
      const d = dayKey(r.inicio)
      if (d >= min && d <= todayStr) {
        const cur = map.get(d) || { ingresos: 0, reservas: 0 }
        cur.reservas += 1
        map.set(d, cur)
      }
    }
    return Array.from(map.entries())
      .sort(([a], [b]) => a.localeCompare(b))
      .map(([dia, v]) => ({ dia, ...v }))
  }, [data, todayStr])

  const overviewPeakHours = useMemo(() => {
    if (!data) return []
    const counts = new Map<string, number>()
    for (const r of data.reservas) {
      if (r.estado === 'vencido' || r.estado === 'rechazada' || r.estado === 'cancelada') continue
      const h = formatTime12(r.inicio)
      counts.set(h, (counts.get(h) || 0) + 1)
    }
    return Array.from(counts.entries())
      .sort((a, b) => b[1] - a[1])
      .slice(0, 6)
  }, [data])

  const shown = useMemo(() => {
    if (!data) return []
    const base =
      resScope === 'vigentes'
        ? upcoming12m
        : resScope === 'dia'
          ? data.reservas
              .filter(r => dayKey(r.inicio) === activeDay)
              .sort((a, b) => a.inicio.localeCompare(b.inicio))
          : data.reservas

    return base.filter(
      r =>
        (!filter || filter === r.estado) &&
        (!occasionFilter || (r.ocasion || 'regular') === occasionFilter) &&
        [r.nombre, r.folio, r.telefono || '', r.notas || ''].some(v =>
          v.toLocaleLowerCase().includes(query.trim().toLocaleLowerCase())
        )
    )
  }, [data, resScope, upcoming12m, activeDay, filter, occasionFilter, query])

  const allNavItems: {
    id: Section
    icon: 'home' | 'list' | 'grid' | 'card' | 'chart' | 'layers' | 'calendar' | 'settings'
    ownerOnly?: boolean
  }[] = [
    { id: 'Inicio', icon: 'home' },
    { id: 'Reservaciones', icon: 'list' },
    { id: 'Salón', icon: 'grid' },
    { id: 'Cotizaciones', icon: 'list', ownerOnly: true },
    { id: 'Eventos', icon: 'calendar', ownerOnly: true },
    { id: 'Pagos', icon: 'card', ownerOnly: true },
    { id: 'Estadísticas', icon: 'chart', ownerOnly: true },
    { id: 'Configuración', icon: 'settings', ownerOnly: true },
    { id: 'Módulos', icon: 'layers', ownerOnly: true },
  ]

  const navItems = allNavItems.filter(item => !item.ownerOnly || isOwner)

  if (login && !data) {
    return (
      <div className="admin-login-shell">
        <form className="admin-login-card" onSubmit={enter}>
          <div className="login-brand-wrap">
            <BrandMark tone="light" />
          </div>
          <h1>Acceso al panel</h1>
          <p className="muted-sub">Ingresa con tu usuario y contraseña de personal</p>
          <label>
            Usuario
            <input
              type="text"
              autoComplete="username"
              required
              placeholder="admin"
              value={username}
              onChange={e => setUsername(e.target.value)}
            />
          </label>
          <label>
            Contraseña
            <input
              type="password"
              autoComplete="current-password"
              required
              value={password}
              onChange={e => setPassword(e.target.value)}
            />
          </label>
          {error && <p role="alert">{error}</p>}
          <button className="primary" type="submit" disabled={busy}>
            {busy ? 'Verificando…' : 'Entrar al panel'}
          </button>
          <a className="login-back" href="/">
            Volver al sitio público
          </a>
        </form>
      </div>
    )
  }

  return (
    <div className="admin-shell">
      <aside className="admin-sidebar">
        <div className="sidebar-top">
          <BrandMark subtitle="Operación" tone="dark" />

          <p className="sidebar-group-label">Panel</p>
          <nav className="sidebar-nav" aria-label="Secciones del panel">
            {navItems.map(item => (
              <button
                key={item.id}
                type="button"
                aria-current={view === item.id ? 'page' : undefined}
                onClick={() => setView(item.id)}
              >
                <Icon name={item.icon} />
                <span>{item.id}</span>
              </button>
            ))}
          </nav>
        </div>

        <div className="sidebar-foot">
          {user && (
            <div className="sidebar-user">
              <strong>{user.nombre}</strong>
              <span>
                @{user.usuario} · {user.rol === 'dueno' ? 'Dueño' : 'Recepción'}
              </span>
            </div>
          )}
          <a className="sidebar-link" href="/">
            <Icon name="external" />
            <span>Sitio público</span>
          </a>
          {data && (
            <button type="button" className="sidebar-link" onClick={exit}>
              <Icon name="logout" />
              <span>Cerrar sesión</span>
            </button>
          )}
        </div>
      </aside>

      <div className="admin-content">
        <header className="admin-topbar">
          <div>
            <h1>{view}</h1>
            {data && (
              <p className="muted-sub">
                {formatDateShort(data.ahora)} · Hora local {formatTime12(data.ahora)}
              </p>
            )}
          </div>
        </header>

        <nav className="mobile-nav" aria-label="Secciones móviles">
          {navItems.map(item => (
            <button
              key={item.id}
              type="button"
              aria-current={view === item.id ? 'page' : undefined}
              onClick={() => setView(item.id)}
            >
              <Icon name={item.icon} />
              <span>{item.id}</span>
            </button>
          ))}
        </nav>

        <main className="admin-main">
          {error && (
            <p role="alert">
              {error} <button onClick={load}>Reintentar</button>
            </p>
          )}

          {!data && !error && <p className="muted-sub">Cargando agenda…</p>}

          {data && (
            <>
              {view === 'Inicio' && (
                <>
                  <div className="section-head">
                    <div>
                      <h2>Resumen operativo</h2>
                      <p className="muted-sub">
                        El calendario marca las fechas que ya cuentan con reservaciones
                      </p>
                    </div>
                    <DateSelector
                      value={activeDay}
                      today={todayStr}
                      maxDate={horizonEnd}
                      reservedCounts={reservedCounts}
                      onChange={next => {
                        setSelectedDay(next)
                      }}
                      label="Fecha del resumen"
                    />
                  </div>

                  <div className="kpi-grid">
                    <button
                      type="button"
                      className="kpi-card kpi-interactive"
                      onClick={() => {
                        setFilter('')
                        setResScope('dia')
                        setView('Reservaciones')
                      }}
                    >
                      <dt>Reservas en {shortIsoDay(activeDay)}</dt>
                      <dd>{dayReservations.length}</dd>
                      <span className="kpi-meta">{dayConfirmed.length} confirmadas</span>
                    </button>
                    <button
                      type="button"
                      className="kpi-card kpi-interactive"
                      onClick={() => {
                        setFilter('confirmada')
                        setResScope('vigentes')
                        setView('Reservaciones')
                      }}
                    >
                      <dt>Comensales en {shortIsoDay(activeDay)}</dt>
                      <dd>{dayGuests}</dd>
                      <span className="kpi-meta">{arrivals.length} llegadas próximas</span>
                    </button>
                    <button
                      type="button"
                      className="kpi-card kpi-interactive"
                      onClick={() => setView('Salón')}
                    >
                      <dt>Mesas con reserva</dt>
                      <dd>
                        {occupiedTables} / {totalTables}
                      </dd>
                      <span className="kpi-meta">{totalTables - occupiedTables} disponibles</span>
                    </button>
                    {isOwner ? (
                      <button
                        type="button"
                        className="kpi-card kpi-interactive"
                        onClick={() => setView('Pagos')}
                      >
                        <dt>Cobros en {shortIsoDay(activeDay)}</dt>
                        <dd>{formatMoney(dayCash)}</dd>
                        <span className="kpi-meta">Ver conciliación</span>
                      </button>
                    ) : (
                      <div className="kpi-card">
                        <dt>Apartados en espera</dt>
                        <dd>{waiting.length}</dd>
                        <span className="kpi-meta">pendientes de pago</span>
                      </div>
                    )}
                  </div>

                  <div className="section-head">
                    <div>
                      <h2>Próximas llegadas</h2>
                      <p className="muted-sub">Reservaciones confirmadas ordenadas por fecha</p>
                    </div>
                    <span>{arrivals.length} confirmadas</span>
                  </div>
                  {arrivals.map(r => (
                    <ReservationRow
                      key={r.folio}
                      r={r}
                      horarios={data.horarios}
                      mesasDetalle={data.mesasDetalle}
                      canManualPayment={canManualPayment}
                      onUpdated={load}
                    />
                  ))}
                  {!arrivals.length && (
                    <p className="empty">
                      No hay llegadas confirmadas próximas
                    </p>
                  )}

                  {(waiting.length > 0 || (isOwner && incidents.length > 0)) && (
                    <section className="actionables">
                      <div className="section-head">
                        <h2>Pendientes accionables</h2>
                        <span>
                          {waiting.length + (isOwner ? incidents.length : 0)} por atender
                        </span>
                      </div>
                      {isOwner &&
                        incidents.map(r => (
                          <div key={'inc-' + r.folio} className="actionable-banner">
                            <Icon name="alert" />
                            <div>
                              <strong>Incidencia de pago · {r.nombre}</strong>
                              <p>{r.incidencia || 'Requiere revisión manual en conciliación'}</p>
                            </div>
                            <button
                              type="button"
                              className="secondary-action"
                              onClick={() => setView('Pagos')}
                            >
                              Revisar pago
                            </button>
                          </div>
                        ))}
                      {waiting.map(r => (
                        <ReservationRow
                          key={r.folio}
                          r={r}
                          horarios={data.horarios}
                          mesasDetalle={data.mesasDetalle}
                          canManualPayment={canManualPayment}
                          onUpdated={load}
                        />
                      ))}
                    </section>
                  )}

                  {isOwner && (
                    <>
                      <div className="section-head">
                        <div>
                          <h2>Gráficas y ocupación</h2>
                          <p className="muted-sub">Últimos 7 días de ingresos y distribución del servicio</p>
                        </div>
                        <button
                          type="button"
                          className="secondary-action"
                          onClick={() => setView('Estadísticas')}
                        >
                          Abrir estadísticas
                        </button>
                      </div>
                      <AnalyticsPair
                        series={overviewSeries}
                        peakHours={overviewPeakHours}
                        reservas={data.reservas}
                      />
                    </>
                  )}
                </>
              )}

              {view === 'Reservaciones' && (
                <>
                  <div className="section-head">
                    <div>
                      <h2>Reservaciones</h2>
                      <p className="muted-sub">
                        {resScope === 'vigentes'
                          ? 'Reservaciones vigentes ordenadas por fecha'
                          : resScope === 'dia'
                            ? `Fecha seleccionada: ${shortIsoDayYear(activeDay)}`
                            : 'Historial completo registrado'}
                      </p>
                    </div>
                    <div className="period-controls">
                      <button
                        type="button"
                        className="btn-gold"
                        onClick={() => setShowNewBooking(prev => !prev)}
                      >
                        {showNewBooking ? 'Cerrar alta' : '+ Nueva reservación'}
                      </button>
                      <div className="segmented" role="group" aria-label="Alcance de fechas">
                        <button
                          type="button"
                          aria-pressed={resScope === 'vigentes'}
                          onClick={() => setResScope('vigentes')}
                        >
                          Próximas
                        </button>
                        <button
                          type="button"
                          aria-pressed={resScope === 'dia'}
                          onClick={() => setResScope('dia')}
                        >
                          Por fecha
                        </button>
                        <button
                          type="button"
                          aria-pressed={resScope === 'todas'}
                          onClick={() => setResScope('todas')}
                        >
                          Todas
                        </button>
                      </div>
                      <DateSelector
                        value={activeDay}
                        today={todayStr}
                        maxDate={horizonEnd}
                        reservedCounts={reservedCounts}
                        onChange={next => {
                          setSelectedDay(next)
                          setResScope('dia')
                        }}
                        label="Filtrar por fecha"
                      />
                    </div>
                  </div>
                  {showNewBooking && (
                    <NewReservationPanel
                      today={todayStr}
                      horarios={data.horarios}
                      mesasDetalle={
                        data.mesasDetalle ||
                        data.mesas.map(id => ({ id, zona: 'Salón principal' }))
                      }
                      canManualPayment={canManualPayment}
                      onCreated={load}
                      onClose={() => setShowNewBooking(false)}
                    />
                  )}
                  <div className="filters">
                    <label>
                      Buscar por nombre, teléfono, notas o folio
                      <input
                        type="search"
                        placeholder="Buscar"
                        value={query}
                        onChange={e => setQuery(e.target.value)}
                      />
                    </label>
                    <label>
                      Estado
                      <select value={filter} onChange={e => setFilter(e.target.value)}>
                        <option value="">Todos los estados</option>
                        {Object.entries(states).map(([k, v]) => (
                          <option key={k} value={k}>
                            {v}
                          </option>
                        ))}
                      </select>
                    </label>
                    <label>
                      Ocasión
                      <select
                        value={occasionFilter}
                        onChange={e => setOccasionFilter(e.target.value)}
                      >
                        <option value="">Todas</option>
                        {occasionOptions.map(opt => (
                          <option key={opt.value} value={opt.value}>
                            {opt.label}
                          </option>
                        ))}
                      </select>
                    </label>
                  </div>
                  {shown.map(r => (
                    <ReservationRow
                      key={r.folio}
                      r={r}
                      horarios={data.horarios}
                      mesasDetalle={data.mesasDetalle}
                      canManualPayment={canManualPayment}
                      onUpdated={load}
                    />
                  ))}
                  {!shown.length && <p className="empty">No hay reservaciones que coincidan</p>}
                </>
              )}

              {view === 'Salón' && (
                <FloorGrid
                  reservas={data.reservas}
                  tables={data.mesas}
                  mesasDetalle={data.mesasDetalle}
                  bloqueos={data.bloqueos}
                  serviceHours={data.horarios}
                  nowDay={todayStr}
                  reservedCounts={reservedCounts}
                />
              )}

              {view === 'Cotizaciones' && isOwner && <Quotes />}
              {view === 'Eventos' && isOwner && (
                <EventsAdmin
                  today={todayStr}
                  horarios={data.horarios}
                  mesasDetalle={
                    data.mesasDetalle ||
                    data.mesas.map(id => ({ id, zona: 'Salón principal' }))
                  }
                  onChanged={load}
                />
              )}
              {view === 'Pagos' && isOwner && (
                <PaymentsView reservas={data.reservas} onUpdated={load} />
              )}

              {view === 'Estadísticas' && isOwner && (
                <Statistics data={data} reservedCounts={reservedCounts} />
              )}

              {view === 'Configuración' && isOwner && (
                <SettingsAdmin currentUser={user?.usuario} onChanged={load} />
              )}

              {view === 'Módulos' && isOwner && <ModulesStatus />}
            </>
          )}
        </main>
      </div>
    </div>
  )
}
