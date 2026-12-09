import { useCallback, useEffect, useRef, useState } from 'react'
import { formatSlot12 } from '../../shared/format'
import { Calendar } from './Calendar'
import './calendar.css'
import { GuestPicker } from './GuestPicker'
import { Receipt as BookingReceipt } from './Receipt'
import { occasionOptions } from './occasions'
import type { FormEvent } from 'react'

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

function sanitizePhoneInput(raw: string) {
  const cleaned = raw.replace(/[^\d+\s()-]/g, '')
  const hasPlus = cleaned.startsWith('+')
  const digits = cleaned.replace(/\D/g, '')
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
    if (seen < maxDigits || digits.length <= maxDigits) {
      out += ch
    }
  }
  return out.slice(0, hasPlus ? 20 : 14)
}

type Slots = { horarios: string[]; mesas: number; total: number }
type Receipt = { folio: string; inicio: string; vence: string; personas: number; mesas: number; total: number }

async function request<T>(url: string, options?: RequestInit): Promise<T> {
  const res = await fetch(url, options)
  const body = await res.json()
  if (!res.ok) throw new Error(body.error || 'No se pudo completar la solicitud.')
  return body
}

export type PublicServiceConfig = {
  tarifa: number
  vigenciaMinutos: number
  horarios: string[]
  politica: string
  direccion: string
  telefonos: string
  instagram: string
}

export function Booking({
  requestedDate,
  config,
}: {
  requestedDate?: { date: string; seq: number }
  config?: PublicServiceConfig
}) {
  const [day, setDay] = useState(today)
  const [guests, setGuests] = useState(2)
  const [slots, setSlots] = useState<Slots>()
  const [hour, setHour] = useState('')
  const [name, setName] = useState('')
  const [phone, setPhone] = useState('')
  const [allergies, setAllergies] = useState('')
  const [occasion, setOccasion] = useState('regular')
  const [occasionDetail, setOccasionDetail] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [folio, setFolio] = useState<string>(() => {
    const search = new URLSearchParams(location.search)
    if (search.has('nueva')) return ''
    const returned = search.get('reserva')
    if (returned && /^[a-f0-9-]{36}$/.test(returned)) return returned
    try {
      return JSON.parse(sessionStorage.getItem('lugano.apartado') || 'null')?.folio || ''
    } catch {
      return ''
    }
  })

  function reset() {
    setSlots(undefined)
    setHour('')
    setError('')
  }

  const loadSlots = useCallback(async (targetDay: string, targetGuests: number) => {
    setBusy(true)
    setError('')
    try {
      const nextSlots = await request<Slots>(
        '/api/horarios?' + new URLSearchParams({ fecha: targetDay, personas: String(targetGuests) })
      )
      setSlots(nextSlots)
    } catch (e) {
      setError(
        e instanceof Error && !/fetch|json|unexpected/i.test(e.message)
          ? e.message
          : 'No pudimos conectar con Lugano. Vuelve a intentar.'
      )
    } finally {
      setBusy(false)
    }
  }, [])

  const guestsRef = useRef(guests)
  guestsRef.current = guests

  useEffect(() => {
    if (!requestedDate?.date) return
    setFolio('')
    setDay(requestedDate.date)
    setHour('')
    setError('')
    void loadSlots(requestedDate.date, guestsRef.current)
  }, [requestedDate, loadSlots])

  function composeNotes() {
    const parts: string[] = []
    if (allergies.trim()) parts.push(`Alergias o preferencia: ${allergies.trim().slice(0, 200)}`)
    if (occasionDetail.trim()) parts.push(`Detalle de ocasión: ${occasionDetail.trim().slice(0, 200)}`)
    return parts.join(' | ').slice(0, 500)
  }

  async function submit(e: FormEvent) {
    e.preventDefault()
    if (busy) return
    if (hour && occasion === 'otra' && !occasionDetail.trim()) {
      setError('Describe lo que deseas hacer para esta ocasión especial.')
      return
    }
    setBusy(true)
    setError('')
    try {
      if (!slots) {
        setSlots(
          await request<Slots>(
            '/api/horarios?' + new URLSearchParams({ fecha: day, personas: String(guests) })
          )
        )
      } else if (hour) {
        const data = await request<Receipt>('/api/apartados', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            fecha: day,
            hora: hour,
            nombre: name,
            telefono: phone,
            personas: guests,
            ocasion: occasion,
            notas: composeNotes(),
          }),
        })
        history.replaceState(null, '', location.pathname)
        setFolio(data.folio)
        try {
          sessionStorage.setItem('lugano.apartado', JSON.stringify(data))
        } catch {}
      }
    } catch (e) {
      if (e instanceof Error && e.message.includes('disponibilidad')) reset()
      setError(
        e instanceof Error && !/fetch|json|unexpected/i.test(e.message)
          ? e.message
          : 'No pudimos conectar con Lugano. Vuelve a intentar.'
      )
    } finally {
      setBusy(false)
    }
  }

  if (folio) {
    return (
      <BookingReceipt
        folio={folio}
        onClose={() => {
          try {
            sessionStorage.removeItem('lugano.apartado')
          } catch {}
          history.replaceState(null, '', location.pathname)
          setFolio('')
          setName('')
          setPhone('')
          setAllergies('')
          setOccasion('regular')
          setOccasionDetail('')
          reset()
        }}
      />
    )
  }

  const currentStep = !slots ? 1 : !hour ? 2 : 3
  const isOther = occasion === 'otra'
  const hasSpecialOccasion = occasion !== 'regular'
  const phoneDigits = phone.replace(/\D/g, '').length
  const phoneLimit = phone.startsWith('+') ? 15 : 10

  return (
    <form onSubmit={submit} className="booking-form">
      <div className="steps-bar" aria-label="Progreso de reservación">
        <span aria-current={currentStep === 1 ? 'step' : undefined}>1. Fecha y personas</span>
        <span aria-current={currentStep === 2 ? 'step' : undefined}>2. Horario</span>
        <span aria-current={currentStep === 3 ? 'step' : undefined}>3. Datos y pago</span>
      </div>

      <fieldset disabled={busy}>
        <Calendar
          value={day}
          today={today()}
          onChange={next => {
            if (next !== day) {
              setDay(next)
              reset()
            }
          }}
        />
        <GuestPicker
          count={guests}
          onChange={n => {
            setGuests(n)
            reset()
          }}
        />

        {slots && (
          <div aria-live="polite">
            {slots.horarios.length ? (
              <>
                <p>Selecciona un horario disponible</p>
                <div className="times">
                  {slots.horarios.map(h => (
                    <button
                      type="button"
                      aria-pressed={hour === h}
                      key={h}
                      onClick={() => setHour(h)}
                    >
                      {formatSlot12(h)}
                    </button>
                  ))}
                </div>
              </>
            ) : (
              <div className="empty-slots">
                <p>Sin mesas disponibles para esta fecha y tamaño de grupo.</p>
                <button
                  type="button"
                  onClick={() => {
                    const tomorrow = nextIsoDay(day)
                    setDay(tomorrow)
                    setHour('')
                    void loadSlots(tomorrow, guests)
                  }}
                >
                  Consultar día siguiente
                </button>
              </div>
            )}
          </div>
        )}

        {hour && (
          <div className="booking-contact">
            <h2>Los detalles de tu visita</h2>
            <p>
              {new Intl.DateTimeFormat('es-MX', {
                dateStyle: 'full',
                timeZone: 'UTC',
              }).format(new Date(day + 'T12:00:00Z'))}{' '}
              · {formatSlot12(hour)} · {guests} {guests === 1 ? 'persona' : 'personas'} ·{' '}
              {slots?.mesas} {slots?.mesas === 1 ? 'mesa' : 'mesas'}
            </p>
            <label>
              Nombre para la reservación
              <input
                autoComplete="name"
                required
                maxLength={80}
                pattern=".*\S.*"
                value={name}
                onChange={e => setName(e.target.value)}
              />
            </label>
            <label>
              <span className="field-label-row">
                <span>Teléfono de WhatsApp</span>
                <span className="char-count">
                  {phoneDigits}/{phoneLimit} dígitos
                </span>
              </span>
              <input
                type="tel"
                inputMode="tel"
                autoComplete="tel"
                required
                maxLength={phone.startsWith('+') ? 20 : 14}
                placeholder="618 123 4567"
                aria-describedby="phone-help"
                value={phone}
                onChange={e => setPhone(sanitizePhoneInput(e.target.value))}
              />
            </label>
            <small id="phone-help">
              México: 10 dígitos. Otro país: inicia con + y hasta 15 dígitos. Usaremos este número para el recordatorio dos horas antes de la visita cuando los envíos estén activos.
            </small>

            <label>
              <span className="field-label-row">
                <span>Alergias o notas de preferencia (opcional)</span>
                <span className="char-count">{allergies.length}/200</span>
              </span>
              <textarea
                maxLength={200}
                placeholder="Ej. alergia a mariscos, silla para bebé o mesa junto a ventana"
                value={allergies}
                onChange={e => setAllergies(e.target.value.slice(0, 200))}
              />
            </label>

            <label>
              ¿Es una ocasión especial?
              <select
                value={occasion}
                onChange={e => {
                  const next = e.target.value
                  setOccasion(next)
                  if (next === 'regular') setOccasionDetail('')
                }}
              >
                {occasionOptions.map(opt => (
                  <option key={opt.value} value={opt.value}>
                    {opt.label}
                  </option>
                ))}
              </select>
            </label>

            {isOther && (
              <label>
                <span className="field-label-row">
                  <span>Describe lo que deseas hacer o preparar</span>
                  <span className="char-count">{occasionDetail.length}/200</span>
                </span>
                <textarea
                  required
                  maxLength={200}
                  placeholder="Cuéntanos qué tienes pensado para tu visita y cómo podemos apoyarte"
                  value={occasionDetail}
                  onChange={e => setOccasionDetail(e.target.value.slice(0, 200))}
                />
              </label>
            )}

            {hasSpecialOccasion && !isOther && (
              <label>
                <span className="field-label-row">
                  <span>
                    Detalles para tu {occasionOptions.find(o => o.value === occasion)?.label.toLowerCase()} (opcional)
                  </span>
                  <span className="char-count">{occasionDetail.length}/200</span>
                </span>
                <textarea
                  maxLength={200}
                  placeholder={
                    occasion === 'pedida_de_mano'
                      ? 'Ej. momento especial del anillo, flores o mesa discreta'
                      : 'Ej. postre con letrero, arreglo o petición especial'
                  }
                  value={occasionDetail}
                  onChange={e => setOccasionDetail(e.target.value.slice(0, 200))}
                />
              </label>
            )}

            <div className="policy-box">
              <strong>Política de apartado y cancelación</strong>
              <div>
                Apartado temporal de {config?.vigenciaMinutos ?? 15} minutos antes de confirmar con pago. Tarifa de ${config?.tarifa ?? 100} MXN por mesa ({slots?.mesas} {slots?.mesas === 1 ? 'mesa' : 'mesas'} = ${slots?.total} MXN). {config?.politica || 'El detalle de aplicación al consumo y cancelaciones se confirma con el restaurante según la vigencia del folio.'}
              </div>
            </div>
          </div>
        )}

        {error && <p role="alert">{error}</p>}

        {(!slots || hour) && (
          <button className="primary" type="submit">
            {busy
              ? 'Un momento…'
              : hour
                ? `Apartar ${slots?.mesas} ${slots?.mesas === 1 ? 'mesa' : 'mesas'} · $${slots?.total} MXN`
                : 'Ver horarios'}
            <span aria-hidden="true">→</span>
          </button>
        )}
      </fieldset>
    </form>
  )
}
