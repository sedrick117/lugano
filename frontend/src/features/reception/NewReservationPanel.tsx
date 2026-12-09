import { useEffect, useState } from 'react'
import type { FormEvent } from 'react'
import { formatSlot12 } from '../../shared/format'
import { occasionOptions } from '../booking/occasions'
import type { TableDetail } from './types'

type Props = {
  today: string
  horarios: string[]
  mesasDetalle: TableDetail[]
  canManualPayment: boolean
  onCreated: () => Promise<void>
  onClose: () => void
}

export function NewReservationPanel({
  today,
  horarios,
  mesasDetalle,
  canManualPayment,
  onCreated,
  onClose,
}: Props) {
  const [fecha, setFecha] = useState(today)
  const [personas, setPersonas] = useState(2)
  const [availableHours, setAvailableHours] = useState<string[]>([])
  const [hora, setHora] = useState('')
  const [nombre, setNombre] = useState('')
  const [telefono, setTelefono] = useState('')
  const [ocasion, setOcasion] = useState('regular')
  const [notas, setNotas] = useState('')
  const [manualTables, setManualTables] = useState<number[]>([])
  const [cobroManual, setCobroManual] = useState(false)
  const [metodo, setMetodo] = useState('efectivo')
  const [referencia, setReferencia] = useState('')
  const [busy, setBusy] = useState(false)
  const [loadingHours, setLoadingHours] = useState(false)
  const [error, setError] = useState('')
  const [createdFolio, setCreatedFolio] = useState('')
  const [createdPaid, setCreatedPaid] = useState(false)

  const neededTables = Math.ceil(personas / 4)

  useEffect(() => {
    let active = true
    setLoadingHours(true)
    fetch('/api/horarios?' + new URLSearchParams({ fecha, personas: String(personas) }), {
      cache: 'no-store',
    })
      .then(r => r.json())
      .then(d => {
        if (!active) return
        const list: string[] = Array.isArray(d?.horarios) ? d.horarios : []
        setAvailableHours(list)
        setHora(prev => (list.includes(prev) ? prev : list[0] || ''))
      })
      .catch(() => {
        if (active) setAvailableHours(horarios)
      })
      .finally(() => {
        if (active) setLoadingHours(false)
      })
    return () => {
      active = false
    }
  }, [fecha, personas, horarios])

  function toggleTable(id: number) {
    setManualTables(prev => {
      if (prev.includes(id)) return prev.filter(x => x !== id)
      if (prev.length >= neededTables) return [...prev.slice(1), id]
      return [...prev, id]
    })
  }

  async function submit(e: FormEvent) {
    e.preventDefault()
    if (busy || !hora) return
    if (manualTables.length > 0 && manualTables.length !== neededTables) {
      setError(`Selecciona exactamente ${neededTables} ${neededTables === 1 ? 'mesa' : 'mesas'} o deja la asignación automática.`)
      return
    }
    setBusy(true)
    setError('')
    try {
      const r = await fetch('/api/admin/reservaciones', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          fecha,
          hora,
          personas,
          nombre,
          telefono,
          ocasion,
          notas,
          mesas: manualTables,
          cobroManual: canManualPayment ? cobroManual : false,
          metodo,
          referencia,
        }),
      })
      const body = await r.json().catch(() => ({}))
      if (!r.ok) throw new Error(body.error || 'No se pudo registrar la reservación.')
      setCreatedFolio(body.folio)
      setCreatedPaid(Boolean(canManualPayment && cobroManual))
      setNombre('')
      setTelefono('')
      setNotas('')
      setManualTables([])
      setReferencia('')
      await onCreated()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'No se pudo registrar la reservación.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <section className="panel-card admin-form-card" aria-label="Nueva reservación">
      <div className="section-head" style={{ marginTop: 0 }}>
        <div>
          <h3>Nueva reservación desde recepción</h3>
          <p className="muted-sub">
            Comparte disponibilidad en tiempo real con la web pública · {neededTables}{' '}
            {neededTables === 1 ? 'mesa requerida' : 'mesas requeridas'}
          </p>
        </div>
        <button type="button" className="secondary-action" onClick={onClose}>
          Cerrar
        </button>
      </div>

      {createdFolio && (
        <div className="policy-box" role="status" style={{ marginBottom: 16 }}>
          <strong>
            Reservación {createdPaid ? 'confirmada con cobro manual' : 'registrada en apartado'}
          </strong>
          <div>
            Folio <code>{createdFolio}</code>
            {!createdPaid && (
              <>
                {' '}·{' '}
                <a href={`/?reserva=${createdFolio}`} target="_blank" rel="noreferrer">
                  Abrir comprobante y enlace de pago
                </a>
              </>
            )}
          </div>
        </div>
      )}

      <form onSubmit={submit} className="admin-grid-form">
        <label>
          Fecha
          <input
            type="date"
            min={today}
            required
            value={fecha}
            onChange={e => setFecha(e.target.value)}
          />
        </label>
        <label>
          Comensales (1 a 12)
          <input
            type="number"
            min={1}
            max={12}
            required
            value={personas}
            onChange={e => {
              const next = Math.max(1, Math.min(12, Number(e.target.value) || 1))
              setPersonas(next)
              setManualTables([])
            }}
          />
        </label>
        <label>
          Turno disponible
          <select
            required
            disabled={loadingHours || !availableHours.length}
            value={hora}
            onChange={e => setHora(e.target.value)}
          >
            {!availableHours.length ? (
              <option value="">Sin turnos disponibles</option>
            ) : (
              availableHours.map(h => (
                <option key={h} value={h}>
                  {formatSlot12(h)}
                </option>
              ))
            )}
          </select>
        </label>
        <label>
          Nombre del cliente
          <input
            required
            maxLength={80}
            placeholder="Nombre completo"
            value={nombre}
            onChange={e => setNombre(e.target.value)}
          />
        </label>
        <label>
          Teléfono (10 dígitos o +código)
          <input
            type="tel"
            required
            placeholder="6181234567"
            value={telefono}
            onChange={e => setTelefono(e.target.value)}
          />
        </label>
        <label>
          Ocasión
          <select value={ocasion} onChange={e => setOcasion(e.target.value)}>
            {occasionOptions.map(o => (
              <option key={o.value} value={o.value}>
                {o.label}
              </option>
            ))}
          </select>
        </label>
        <label className="full-span">
          Notas o alergias {ocasion === 'otra' ? '(obligatorio)' : '(opcional)'}
          <input
            maxLength={500}
            required={ocasion === 'otra'}
            placeholder="Alergias, silla para bebé o petición especial"
            value={notas}
            onChange={e => setNotas(e.target.value)}
          />
        </label>

        {mesasDetalle.length > 0 && (
          <div className="full-span">
            <span className="field-sub-label">
              Mesas específicas (opcional; vacío = asignación automática de {neededTables}):
            </span>
            <div className="table-chips-row">
              {mesasDetalle.map(m => {
                const picked = manualTables.includes(m.id)
                return (
                  <button
                    key={m.id}
                    type="button"
                    className={picked ? 'chip-btn chip-active' : 'chip-btn'}
                    onClick={() => toggleTable(m.id)}
                  >
                    Mesa {m.id} · {m.zona}
                  </button>
                )
              })}
            </div>
          </div>
        )}

        {canManualPayment && (
          <div className="full-span manual-pay-box">
            <label className="inline-check">
              <input
                type="checkbox"
                checked={cobroManual}
                onChange={e => setCobroManual(e.target.checked)}
              />
              <span>Confirmar inmediatamente con cobro manual</span>
            </label>
            {cobroManual && (
              <div className="admin-inline-row">
                <label>
                  Método
                  <select value={metodo} onChange={e => setMetodo(e.target.value)}>
                    <option value="efectivo">Efectivo</option>
                    <option value="terminal">Terminal bancaria</option>
                    <option value="transferencia">Transferencia</option>
                  </select>
                </label>
                <label>
                  Referencia (opcional)
                  <input
                    maxLength={80}
                    placeholder="Folio de terminal o nota"
                    value={referencia}
                    onChange={e => setReferencia(e.target.value)}
                  />
                </label>
              </div>
            )}
          </div>
        )}

        {error && (
          <p role="alert" className="full-span incident-note">
            {error}
          </p>
        )}

        <div className="full-span admin-inline-row">
          <button type="submit" className="btn-gold" disabled={busy || !hora}>
            {busy ? 'Guardando…' : 'Guardar reservación'}
          </button>
        </div>
      </form>
    </section>
  )
}
