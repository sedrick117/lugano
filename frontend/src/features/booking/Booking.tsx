import { useCallback, useEffect, useRef, useState } from 'react'
import type { FormEvent, ReactNode, Ref, RefObject } from 'react'
import { formatSlot12 } from '../../shared/format'
import { request, friendlyError } from '../../shared/api'
import { Calendar } from './Calendar'
import './calendar.css'
import { FloorMap3D, type FloorTable } from './FloorMap3D'
import { GuestPicker } from './GuestPicker'
import { occasionOptions } from './occasions'

const zone = 'America/Mexico_City'

function today() {
  const parts = new Intl.DateTimeFormat('en-US', {
    timeZone: zone,
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  }).formatToParts(new Date())
  return ['year', 'month', 'day'].map(k => parts.find(p => p.type === k)?.value).join('-')
}

function nextIsoDay(day: string) {
  const date = new Date(day + 'T12:00:00Z')
  date.setUTCDate(date.getUTCDate() + 1)
  return date.toISOString().slice(0, 10)
}

function longDay(day: string) {
  const s = new Intl.DateTimeFormat('es-MX', { weekday: 'long', day: 'numeric', month: 'long', timeZone: 'UTC' }).format(
    new Date(day + 'T12:00:00Z')
  )
  return s.charAt(0).toUpperCase() + s.slice(1)
}

function sanitizePhoneInput(raw: string) {
  const cleaned = raw.replace(/[^\d+\s()-]/g, '')
  const hasPlus = cleaned.startsWith('+')
  const maxDigits = hasPlus ? 15 : 10
  let seen = 0
  let out = ''
  for (let i = 0; i < cleaned.length; i++) {
    const ch = cleaned[i]
    if (ch === '+') {
      if (i === 0) out += ch
      continue
    }
    if (/\d/.test(ch)) {
      if (seen < maxDigits) {
        out += ch
        seen++
      }
      continue
    }
    out += ch
  }
  return out.slice(0, hasPlus ? 20 : 14)
}

type Slots = { horarios: string[]; mesas: number; total: number }
type Floor = { mesas: FloorTable[]; sugeridas: number[]; zonaSugerida: string; necesarias: number }
type Hold = { folio: string }

export type PublicServiceConfig = {
  tarifa: number
  vigenciaMinutos: number
  horarios: string[]
  politica: string
  direccion: string
  telefonos: string
  instagram: string
}

const plural = (n: number, one: string, many: string) => `${n} ${n === 1 ? one : many}`
const seatsOf = (t?: FloorTable) => (t?.sillas && t.sillas > 0 ? t.sillas : 4)
const joinIds = (ids: number[]) => (ids.length < 2 ? ids.join('') : `${ids.slice(0, -1).join(', ')} y ${ids[ids.length - 1]}`)

/** Etapa activa del asistente: número, título y contenido. */
function Stage({ n, title, hint, innerRef, children }: { n: number; title: string; hint?: string; innerRef?: Ref<HTMLElement>; children?: ReactNode }) {
  return (
    <section className="stage" ref={innerRef} aria-label={title}>
      <div className="stage-head">
        <span className="stage-num" aria-hidden="true">
          {n}
        </span>
        <div className="stage-title">
          <h3>{title}</h3>
          {hint && <p>{hint}</p>}
        </div>
      </div>
      <div className="stage-body">{children}</div>
    </section>
  )
}

type RecapItem = { key: string; label: string; value: string; onEdit: () => void; icon: ReactNode }

const icon = (d: string) => (
  <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
    <path d={d} />
  </svg>
)
const icons = {
  day: icon('M8 2v4M16 2v4M3 9h18M5 4h14a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2z'),
  people: icon('M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2M9 11a4 4 0 1 0 0-8 4 4 0 0 0 0 8zM22 21v-2a4 4 0 0 0-3-3.9M16 3.1a4 4 0 0 1 0 7.8'),
  table: icon('M12 22a10 10 0 1 0 0-20 10 10 0 0 0 0 20zM12 6v6l4 2'),
}

/** Lo que ya eligió el cliente, en una sola tarjeta; cada dato se puede cambiar. */
function Recap({ items }: { items: RecapItem[] }) {
  if (!items.length) return null
  return (
    <div className="recap" role="list" aria-label="Tu reservación hasta ahora">
      {items.map(it => (
        <button key={it.key} type="button" role="listitem" className="recap-item" onClick={it.onEdit} aria-label={`${it.label}: ${it.value}. Cambiar`}>
          <span className="recap-icon">{it.icon}</span>
          <span className="recap-text">
            <small>{it.label}</small>
            <strong>{it.value}</strong>
          </span>
          <span className="recap-edit">Cambiar</span>
        </button>
      ))}
    </div>
  )
}

export function Booking({
  requestedDate,
  config,
}: {
  requestedDate?: { date: string; seq: number }
  config?: PublicServiceConfig
}) {
  const unit = config?.tarifa ?? 100
  const [day, setDay] = useState(today)
  const [dayDone, setDayDone] = useState(false)
  const [guests, setGuests] = useState<number>()
  const [guestsDone, setGuestsDone] = useState(false)
  const [slots, setSlots] = useState<Slots>()
  const [hour, setHour] = useState('')
  const [floor, setFloor] = useState<Floor>()
  const [picked, setPicked] = useState<number[]>([])
  const [tablesDone, setTablesDone] = useState(false)
  const [name, setName] = useState('')
  const [phone, setPhone] = useState('')
  const [occasion, setOccasion] = useState('regular')
  const [notes, setNotes] = useState('')
  const [busy, setBusy] = useState<'' | 'slots' | 'floor' | 'hold'>('')
  const [error, setError] = useState('')

  const guestsRef = useRef<HTMLElement>(null)
  const hoursRef = useRef<HTMLElement>(null)
  const mapRef = useRef<HTMLDivElement>(null)
  const dataRef = useRef<HTMLElement>(null)

  const reveal = (ref: RefObject<HTMLElement | null>, block: ScrollLogicalPosition = 'start') =>
    setTimeout(() => ref.current?.scrollIntoView({ behavior: 'smooth', block }), 80)

  const loadSlots = useCallback(async (targetDay: string, targetGuests: number) => {
    setBusy('slots')
    setError('')
    setHour('')
    setFloor(undefined)
    setPicked([])
    setTablesDone(false)
    try {
      setSlots(await request<Slots>('/api/horarios?' + new URLSearchParams({ fecha: targetDay, personas: String(targetGuests) })))
      setGuestsDone(true)
      return true
    } catch (e) {
      setSlots(undefined)
      setError(friendlyError(e))
      return false
    } finally {
      setBusy('')
    }
  }, [])

  async function chooseDay(d: string) {
    setDay(d)
    setDayDone(true)
    setError('')
    if (guests && guestsDone) {
      if (await loadSlots(d, guests)) reveal(hoursRef)
    } else {
      reveal(guestsRef)
    }
  }

  async function chooseGuests(n: number) {
    setGuests(n)
    if (await loadSlots(day, n)) reveal(hoursRef)
  }

  const guestsValue = useRef(guests)
  guestsValue.current = guests
  useEffect(() => {
    if (!requestedDate?.date) return
    setDay(requestedDate.date)
    setDayDone(true)
    const g = guestsValue.current
    if (g) void loadSlots(requestedDate.date, g).then(ok => ok && reveal(hoursRef))
    else reveal(guestsRef)
  }, [requestedDate, loadSlots])

  async function chooseHour(h: string) {
    if (!guests) return
    setHour(h)
    setPicked([])
    setTablesDone(false)
    setFloor(undefined)
    setBusy('floor')
    setError('')
    try {
      setFloor(await request<Floor>('/api/salon?' + new URLSearchParams({ fecha: day, hora: h, personas: String(guests) })))
      reveal(mapRef, 'center')
    } catch (e) {
      setError(friendlyError(e))
    } finally {
      setBusy('')
    }
  }

  const byId = new Map(floor?.mesas.map(t => [t.id, t]) || [])
  const seatsIn = (ids: number[]) => ids.reduce((s, id) => s + seatsOf(byId.get(id)), 0)
  const need = guests || 0

  /** Al tocar una mesa: se suma a la elección (en la misma zona) y se quitan las que sobren. */
  function toggleTable(id: number) {
    const t = byId.get(id)
    if (!t || !t.libre) return
    setTablesDone(false)
    setPicked(prev => {
      if (prev.includes(id)) return prev.filter(x => x !== id)
      let next = [...prev.filter(x => byId.get(x)?.zona === t.zona), id]
      while (next.length > 1 && seatsIn(next) - seatsOf(byId.get(next[0])) >= need) next = next.slice(1)
      return next
    })
  }

  const chosen = picked.length ? picked : floor?.sugeridas || []
  const chosenSeats = seatsIn(chosen)
  const pickReady = chosen.length > 0 && chosenSeats >= need
  const chosenZone = byId.get(chosen[0])?.zona || floor?.zonaSugerida || ''
  const tablesLabel = `${chosen.length === 1 ? 'Mesa' : 'Mesas'} ${joinIds(chosen)}`

  async function submit(e: FormEvent) {
    e.preventDefault()
    if (busy || !guests) return
    if (occasion === 'otra' && !notes.trim()) {
      setError('Cuéntanos qué ocasión celebras en el campo de peticiones.')
      return
    }
    setBusy('hold')
    setError('')
    try {
      const hold = await request<Hold>('/api/apartados', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          fecha: day,
          hora: hour,
          nombre: name,
          telefono: phone,
          personas: guests,
          ocasion: occasion,
          notas: notes.trim().slice(0, 500),
          mesas: chosen,
        }),
      })
      // El apartado ya existe: el cliente pasa directo a la pantalla de pago.
      location.assign('/pago/' + hold.folio)
    } catch (err) {
      const msg = friendlyError(err)
      setError(msg)
      if (msg.includes('disponibilidad')) {
        await loadSlots(day, guests)
        reveal(hoursRef)
      }
      setBusy('')
    }
  }

  const step = !dayDone ? 1 : !guestsDone ? 2 : !tablesDone ? 3 : 4
  const recap: RecapItem[] = []
  if (dayDone) recap.push({ key: 'day', label: 'Día', value: longDay(day), icon: icons.day, onEdit: () => setDayDone(false) })
  if (dayDone && guestsDone && guests)
    recap.push({
      key: 'guests',
      label: 'Personas',
      value: plural(guests, 'persona', 'personas'),
      icon: icons.people,
      onEdit: () => {
        setGuestsDone(false)
        setTablesDone(false)
      },
    })
  if (tablesDone)
    recap.push({
      key: 'table',
      label: 'Hora y mesa',
      value: `${formatSlot12(hour)} · ${tablesLabel}`,
      icon: icons.table,
      onEdit: () => setTablesDone(false),
    })
  const progress = ['Día', 'Personas', 'Hora y mesa', 'Tus datos']

  return (
    <div className="booking-form">
      <ol className="steps-bar" aria-label="Avance de la reservación">
        {progress.map((label, i) => (
          <li key={label} aria-current={step === i + 1 ? 'step' : undefined} data-done={step > i + 1 || undefined}>
            <span className="step-num">{i + 1}</span>
            <span className="step-label">{label}</span>
          </li>
        ))}
      </ol>

      <Recap items={recap} />

      {!dayDone && (
        <Stage n={1} title="¿Qué día vienes?" hint="Toca el día y seguimos">
          <Calendar value={day} today={today()} onChange={d => void chooseDay(d)} />
        </Stage>
      )}

      {dayDone && !guestsDone && (
        <Stage n={2} title="¿Cuántas personas vienen?" hint="Contando niños y bebés" innerRef={guestsRef}>
          <GuestPicker count={guests} unit={unit} onChange={n => void chooseGuests(n)} />
          {busy === 'slots' && <p className="muted-line">Buscando horarios</p>}
        </Stage>
      )}

      {dayDone && guestsDone && !tablesDone && guests && slots && (
        <Stage n={3} title="Elige hora y mesa" hint={hour ? 'Tu mesa sugerida está en dorado. Toca otra si prefieres' : 'Horarios con lugar para tu grupo'} innerRef={hoursRef}>
          {slots.horarios.length ? (
            <div className="times" role="group" aria-label="Horarios disponibles">
              {slots.horarios.map(h => (
                <button type="button" aria-pressed={hour === h} key={h} onClick={() => void chooseHour(h)}>
                  {formatSlot12(h)}
                </button>
              ))}
            </div>
          ) : (
            <div className="empty-slots">
              <p>No quedan mesas para {plural(guests, 'persona', 'personas')} ese día.</p>
              <button type="button" className="btn-outline" onClick={() => void chooseDay(nextIsoDay(day))}>
                Ver el día siguiente
              </button>
            </div>
          )}

          {!hour && slots.horarios.length > 0 && <p className="muted-line">Al elegir la hora verás el salón con tu mesa sugerida</p>}
          {busy === 'floor' && <div className="map-skeleton" role="status" aria-label="Preparando el mapa del salón" />}
          {floor && (
            <div ref={mapRef} className="map-block">
              <FloorMap3D tables={floor.mesas} suggested={floor.sugeridas} selected={picked} onToggle={toggleTable} />
              <div className={`pick-card${pickReady ? '' : ' is-short'}`} role="status">
                {chosen.length === 0 ? (
                  <p>No hay mesas libres para tu grupo a esa hora. Prueba otro horario.</p>
                ) : pickReady ? (
                  <p>
                    {picked.length ? 'Elegiste' : 'Te sugerimos'} <strong>{tablesLabel}</strong> en {chosenZone}
                    <span className="pick-meta">
                      {chosenSeats} lugares · ${chosen.length * unit} MXN
                    </span>
                  </p>
                ) : (
                  <p>
                    Faltan <strong>{need - chosenSeats} lugares</strong>. Toca otra mesa libre de {chosenZone}
                  </p>
                )}
                {picked.length > 0 && (
                  <button type="button" className="link-btn" onClick={() => setPicked([])}>
                    Usar la sugerencia
                  </button>
                )}
              </div>
              <button
                className="primary"
                type="button"
                disabled={!pickReady}
                onClick={() => {
                  setTablesDone(true)
                  reveal(dataRef)
                }}
              >
                Continuar con {formatSlot12(hour)}
              </button>
            </div>
          )}
        </Stage>
      )}

      {tablesDone && guests && (
        <Stage n={4} title="¿A nombre de quién?" hint="Último paso antes de pagar" innerRef={dataRef}>
          <form className="booking-contact" onSubmit={submit}>
            <fieldset disabled={busy === 'hold'}>
              <div className="field-row">
                <label>
                  Nombre de la reservación
                  <input autoComplete="name" required maxLength={80} pattern=".*\S.*" value={name} onChange={e => setName(e.target.value)} />
                </label>
                <label>
                  WhatsApp
                  <input
                    type="tel"
                    inputMode="tel"
                    autoComplete="tel"
                    required
                    placeholder="618 123 4567"
                    aria-describedby="phone-help"
                    value={phone}
                    onChange={e => setPhone(sanitizePhoneInput(e.target.value))}
                  />
                </label>
              </div>
              <small id="phone-help">Ahí te llega tu ticket con código QR y un recordatorio 2 horas antes</small>
              <label>
                ¿Celebras algo?
                <select value={occasion} onChange={e => setOccasion(e.target.value)}>
                  {occasionOptions.map(opt => (
                    <option key={opt.value} value={opt.value}>
                      {opt.label}
                    </option>
                  ))}
                </select>
              </label>
              <details className="more-notes" open={occasion === 'otra' || notes.length > 0}>
                <summary>Alergias o alguna petición</summary>
                <textarea
                  maxLength={300}
                  required={occasion === 'otra'}
                  placeholder="Ej. alergia a mariscos, silla para bebé, postre con vela"
                  value={notes}
                  onChange={e => setNotes(e.target.value)}
                />
              </details>

              <div className="pay-summary">
                <p className="stub-kicker">Tu apartado</p>
                <dl>
                  <div>
                    <dt>{longDay(day)}</dt>
                    <dd>{formatSlot12(hour)}</dd>
                  </div>
                  <div>
                    <dt>
                      {tablesLabel} · {chosenZone}
                    </dt>
                    <dd>{plural(guests, 'persona', 'personas')}</dd>
                  </div>
                  <div className="pay-total">
                    <dt>
                      {plural(chosen.length, 'mesa', 'mesas')} × ${unit} MXN
                    </dt>
                    <dd>${chosen.length * unit} MXN</dd>
                  </div>
                </dl>
                <p className="stub-note">
                  Apartamos tu mesa {config?.vigenciaMinutos ?? 15} minutos mientras pagas. {config?.politica}
                </p>
              </div>

              {error && <p role="alert">{error}</p>}
              <button className="primary" type="submit">
                {busy === 'hold' ? 'Apartando tu mesa' : 'Apartar y pagar'}
              </button>
            </fieldset>
          </form>
        </Stage>
      )}

      {error && step < 4 && <p role="alert">{error}</p>}
    </div>
  )
}
