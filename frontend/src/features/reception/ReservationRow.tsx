import { useState } from 'react'
import { dayKey, formatDateShort, formatMoney, formatSlot12, formatTime12 } from '../../shared/format'
import { states } from '../booking/Receipt'
import { formatOccasion, occasionOptions } from '../booking/occasions'
import type { Reservation, TableDetail } from './types'

const paymentStates: Record<string, string> = {
  approved: 'Aprobado',
  pending: 'Pendiente',
  in_process: 'En proceso',
  authorized: 'Autorizado',
  rejected: 'Rechazado',
  cancelled: 'Cancelado',
  refunded: 'Reembolsado',
  charged_back: 'Contracargo',
  in_mediation: 'En mediación',
}

export function TableChips({ ids }: { ids: number[] }) {
  return (
    <span className="table-chips" aria-label={(ids.length === 1 ? 'Mesa ' : 'Mesas ') + ids.join(', ')}>
      {ids.map(id => (
        <span key={id} className="table-chip" aria-hidden="true">
          {id}
        </span>
      ))}
    </span>
  )
}

export function StatusBadge({ estado, incidencia }: { estado: string; incidencia?: string }) {
  return (
    <span className={`status-pill status-${estado}`}>
      <span className="status-dot" aria-hidden="true" />
      <span>
        {states[estado] || estado}
        {incidencia ? ' · Incidencia' : ''}
      </span>
    </span>
  )
}

export function ReservationRow({
  r,
  horarios = [],
  mesasDetalle = [],
  canManualPayment = false,
  isOwner = false,
  onUpdated,
}: {
  r: Reservation
  horarios?: string[]
  mesasDetalle?: TableDetail[]
  canManualPayment?: boolean
  isOwner?: boolean
  onUpdated?: () => Promise<void>
}) {
  const [busy, setBusy] = useState(false)
  const [msg, setMsg] = useState('')
  const [err, setErr] = useState('')
  const [mode, setMode] = useState<'none' | 'mesas' | 'reprogramar' | 'cobro' | 'editar'>('none')
  const [edit, setEdit] = useState({
    nombre: r.nombre,
    telefono: r.telefono || '',
    personas: r.personas,
    ocasion: r.ocasion || 'regular',
    notas: r.notas || '',
  })
  const [pickedTables, setPickedTables] = useState<number[]>(r.mesas)
  const [newDay, setNewDay] = useState(() => dayKey(r.inicio))
  const [newHour, setNewHour] = useState(() => {
    const match = r.inicio.match(/T(\d{2}:\d{2})/)
    return horarios[0] || match?.[1] || '19:00'
  })
  const [metodo, setMetodo] = useState('efectivo')
  const [notifyClient, setNotifyClient] = useState(true)
  const changeDone = (what: string) =>
    r.estado !== 'confirmada' ? what + '.' : notifyClient && r.telefono ? what + ' y avisamos al cliente.' : what + '. El cliente no recibió aviso.'
  const [referencia, setReferencia] = useState('')

  const occasionText = formatOccasion(r.ocasion)
  const allergyNote = r.notas?.match(/Alergias o preferencia:\s*([^|]+)/i)?.[1]?.trim()
  const otherNotes = r.notas?.replace(/Alergias o preferencia:\s*[^|]+\s*\|?\s*/i, '').trim()
  const pagos = r.pagos || []
  const hasFinance = typeof r.total === 'number' && typeof r.tarifa === 'number'
  const canOperate = r.estado === 'apartado' || r.estado === 'confirmada'
  const canPayManually =
    canManualPayment && (r.estado === 'apartado' || r.estado === 'vencido' || r.estado === 'rechazada')

  async function runAction(url: string, method: string, body?: unknown, okMessage?: string) {
    setBusy(true)
    setErr('')
    setMsg('')
    try {
      const res = await fetch(url, {
        method,
        headers: body ? { 'Content-Type': 'application/json' } : undefined,
        body: body ? JSON.stringify(body) : undefined,
      })
      const payload = await res.json().catch(() => ({}))
      if (!res.ok) throw new Error(payload.error || 'No se pudo completar la operación.')
      setMode('none')
      if (okMessage) setMsg(okMessage)
      await onUpdated?.()
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'Error al procesar la acción.')
    } finally {
      setBusy(false)
    }
  }

  function toggleTable(id: number) {
    setPickedTables(prev => {
      if (prev.includes(id)) return prev.filter(x => x !== id)
      if (prev.length >= r.mesas.length) return [...prev.slice(1), id]
      return [...prev, id]
    })
  }

  return (
    <details className="agenda-row">
      <summary>
        <time>
          {formatTime12(r.inicio)}
          <small>{formatDateShort(r.inicio)}</small>
        </time>
        <span>
          <b>{r.nombre}</b>
          <small>
            <TableChips ids={r.mesas} />
            {r.personas} {r.personas === 1 ? 'persona' : 'personas'}
            {hasFinance ? ` · ${formatMoney(r.total!)}` : ''}
            {occasionText ? ` · ${occasionText}` : ''}
          </small>
        </span>
        <span className="row-status">
          <StatusBadge estado={r.estado} incidencia={r.incidencia} />
          <span className="attention-flags">
            {r.llegada && (
              <span className="attention-flag flag-arrived" title="El código QR ya se usó y no sirve para otra entrada">
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d="m5 12 5 5L20 7" /></svg>
                Entró {formatTime12(r.llegada)}
              </span>
            )}
            {allergyNote && <span className="attention-flag flag-allergy">Alergia</span>}
          </span>
        </span>
      </summary>
      <div className="row-detail">
        <p>
          Folio <code>{r.folio.slice(0, 8).toUpperCase()}</code>{' '}
          <a className="row-link" href={`/ticket/${r.folio}`} target="_blank" rel="noreferrer">
            Ver ticket
          </a>
        </p>
        <p>
          Contacto{' '}
          {r.telefono ? <a href={'tel:' + r.telefono}>{r.telefono}</a> : 'sin teléfono registrado'}
        </p>
        {r.llegada && (
          <p>
            <strong>Entrada:</strong> registrada el {formatDateShort(r.llegada)} a las{' '}
            {formatTime12(r.llegada)}
            {r.registradoPor ? ` por @${r.registradoPor}` : ''}. El QR ya no permite otra entrada.
          </p>
        )}
        {occasionText && (
          <p>
            <strong>Ocasión:</strong> {occasionText}
          </p>
        )}
        {allergyNote && (
          <p className="attention-detail allergy-detail">
            <strong>Alergias o preferencias:</strong> {allergyNote}
          </p>
        )}
        {occasionText && (
          <p className="attention-detail occasion-detail">
            <strong>Ocasión especial:</strong> {occasionText}
          </p>
        )}
        {otherNotes && (
          <p>
            <strong>Detalles del cliente:</strong> {otherNotes}
          </p>
        )}
        {hasFinance && (
          <p>
            {r.mesas.length} × {formatMoney(r.tarifa!)} por mesa · Total {formatMoney(r.total!)}
          </p>
        )}
        {r.estado === 'apartado' && (
          <p>
            Vence el {formatDateShort(r.vence)} a las {formatTime12(r.vence)} ·{' '}
            <a href={`/?reserva=${r.folio}`} target="_blank" rel="noreferrer">
              Enlace de comprobante/pago
            </a>
          </p>
        )}
        {hasFinance && (
          pagos.length ? (
            pagos.map(p => (
              <p key={p.id}>
                Pago <code>{p.id}</code> · {paymentStates[p.estado] || 'En revisión'}
                {p.metodo ? ` (${p.metodo})` : ''} · {p.importe.toLocaleString('es-MX')} {p.moneda}
                {p.aprobado ? ' · ' + formatDateShort(p.aprobado) + ' ' + formatTime12(p.aprobado) : ''}
              </p>
            ))
          ) : (
            <p>Sin pagos registrados</p>
          )
        )}
        {r.incidencia && <p className="incident-note">Incidencia: {r.incidencia}</p>}

        {onUpdated && (
          <div className="row-actions-bar">
            {r.estado === 'confirmada' && !r.llegada && (
              <button
                type="button"
                className="btn-gold-sm"
                disabled={busy}
                onClick={() =>
                  void runAction(
                    `/api/admin/reservaciones/${r.folio}/llegada`,
                    'POST',
                    undefined,
                    'Entrada registrada. El QR queda usado.'
                  )
                }
              >
                Registrar entrada
              </button>
            )}
            {canOperate && !r.llegada && (
              <>
                <button
                  type="button"
                  className="secondary-action"
                  disabled={busy}
                  onClick={() => {
                    setPickedTables(r.mesas)
                    setMode(mode === 'mesas' ? 'none' : 'mesas')
                  }}
                >
                  Cambiar mesa(s)
                </button>
                <button
                  type="button"
                  className="secondary-action"
                  disabled={busy}
                  onClick={() => setMode(mode === 'reprogramar' ? 'none' : 'reprogramar')}
                >
                  Reprogramar
                </button>
              </>
            )}
            {canPayManually && (
              <button
                type="button"
                className="secondary-action"
                disabled={busy}
                onClick={() => setMode(mode === 'cobro' ? 'none' : 'cobro')}
              >
                Cobro manual
              </button>
            )}
            <button
              type="button"
              className="secondary-action"
              disabled={busy}
              onClick={() => setMode(mode === 'editar' ? 'none' : 'editar')}
            >
              Editar datos
            </button>
            {(canOperate || r.estado === 'incidencia') && (
              <button
                type="button"
                className="danger-action"
                disabled={busy}
                onClick={() => {
                  if (confirm(`¿Cancelar la reservación de ${r.nombre} y liberar sus mesas?`)) {
                    void runAction(
                      `/api/admin/reservaciones/${r.folio}/cancelar`,
                      'POST',
                      undefined,
                      'Reservación cancelada.'
                    )
                  }
                }}
              >
                Cancelar
              </button>
            )}
            {isOwner && (
              <button
                type="button"
                className="danger-action"
                disabled={busy}
                onClick={() => {
                  if (
                    confirm(
                      `¿Eliminar para siempre la reservación de ${r.nombre}? Se borran también sus pagos y avisos. Esta acción no se puede deshacer.`
                    )
                  ) {
                    void runAction(`/api/admin/reservaciones/${r.folio}`, 'DELETE', undefined)
                  }
                }}
              >
                Eliminar
              </button>
            )}
          </div>
        )}

        {mode === 'editar' && (
          <form
            className="inline-editor edit-panel"
            onSubmit={e => {
              e.preventDefault()
              void runAction(`/api/admin/reservaciones/${r.folio}`, 'PATCH', edit, 'Datos actualizados.')
            }}
          >
            <label>
              Nombre
              <input required maxLength={80} value={edit.nombre} onChange={e => setEdit({ ...edit, nombre: e.target.value })} />
            </label>
            <label>
              WhatsApp
              <input required inputMode="tel" value={edit.telefono} onChange={e => setEdit({ ...edit, telefono: e.target.value })} />
            </label>
            <label>
              Personas
              <input
                type="number"
                min={1}
                max={24}
                value={edit.personas}
                onChange={e => setEdit({ ...edit, personas: Number(e.target.value) })}
              />
              <small className="muted-sub">Debe caber en {r.mesas.length === 1 ? 'la misma mesa' : `las mismas ${r.mesas.length} mesas`}</small>
            </label>
            <label>
              Ocasión
              <select value={edit.ocasion} onChange={e => setEdit({ ...edit, ocasion: e.target.value })}>
                {occasionOptions.map(o => (
                  <option key={o.value} value={o.value}>
                    {o.label}
                  </option>
                ))}
              </select>
            </label>
            <label className="span-2">
              Notas
              <textarea maxLength={500} value={edit.notas} onChange={e => setEdit({ ...edit, notas: e.target.value })} />
            </label>
            <div className="span-2 row-actions-bar">
              <button type="submit" className="btn-gold-sm" disabled={busy}>
                Guardar cambios
              </button>
              <button type="button" className="secondary-action" onClick={() => setMode('none')}>
                Descartar
              </button>
            </div>
          </form>
        )}

        {mode === 'mesas' && (
          <div className="inline-editor">
            <p>
              Elige {r.mesas.length} {r.mesas.length === 1 ? 'mesa' : 'mesas'}:
            </p>
            <div className="table-chips-row">
              {(mesasDetalle.length
                ? mesasDetalle
                : [1, 2, 3, 4, 5, 6].map(id => ({ id, zona: 'Salón principal' }))
              ).map(m => (
                <button
                  key={m.id}
                  type="button"
                  className={pickedTables.includes(m.id) ? 'chip-btn chip-active' : 'chip-btn'}
                  onClick={() => toggleTable(m.id)}
                >
                  Mesa {m.id} · {m.zona}
                </button>
              ))}
            </div>
            {r.estado === 'confirmada' && (
              <label className="notify-check">
                <input type="checkbox" checked={notifyClient} onChange={e => setNotifyClient(e.target.checked)} />
                <span>
                  Avisar al cliente por WhatsApp
                  <small>{r.telefono ? 'Le llega el cambio con su mismo ticket' : 'No dejó WhatsApp: solo se avisa al restaurante'}</small>
                </span>
              </label>
            )}
            <div className="admin-inline-row">
              <button
                type="button"
                className="btn-gold-sm"
                disabled={busy || pickedTables.length !== r.mesas.length}
                onClick={() =>
                  void runAction(
                    `/api/admin/reservaciones/${r.folio}/mesas`,
                    'PATCH',
                    { mesas: pickedTables, avisarCliente: notifyClient },
                    changeDone('Mesas actualizadas')
                  )
                }
              >
                Guardar mesas
              </button>
            </div>
          </div>
        )}

        {mode === 'reprogramar' && (
          <div className="inline-editor">
            {r.estado === 'confirmada' && (
              <label className="notify-check">
                <input type="checkbox" checked={notifyClient} onChange={e => setNotifyClient(e.target.checked)} />
                <span>
                  Avisar al cliente por WhatsApp
                  <small>{r.telefono ? 'Le llega el cambio con su mismo ticket' : 'No dejó WhatsApp: solo se avisa al restaurante'}</small>
                </span>
              </label>
            )}
            <div className="admin-inline-row">
              <label>
                Nueva fecha
                <input type="date" value={newDay} onChange={e => setNewDay(e.target.value)} />
              </label>
              <label>
                Nuevo turno
                <select value={newHour} onChange={e => setNewHour(e.target.value)}>
                  {(horarios.length ? horarios : ['13:00', '15:00', '17:00', '19:00', '21:00']).map(
                    h => (
                      <option key={h} value={h}>
                        {formatSlot12(h)}
                      </option>
                    )
                  )}
                </select>
              </label>
              <button
                type="button"
                className="btn-gold-sm"
                disabled={busy}
                onClick={() =>
                  void runAction(
                    `/api/admin/reservaciones/${r.folio}/reprogramar`,
                    'PATCH',
                    { fecha: newDay, hora: newHour, avisarCliente: notifyClient },
                    changeDone('Horario reprogramado')
                  )
                }
              >
                Confirmar cambio
              </button>
            </div>

          </div>
        )}

        {mode === 'cobro' && (
          <div className="inline-editor">
            <div className="admin-inline-row">
              <label>
                Método de cobro
                <select value={metodo} onChange={e => setMetodo(e.target.value)}>
                  <option value="efectivo">Efectivo</option>
                  <option value="terminal">Terminal bancaria</option>
                  <option value="transferencia">Transferencia</option>
                </select>
              </label>
              <label>
                Referencia
                <input
                  maxLength={80}
                  placeholder="Opcional"
                  value={referencia}
                  onChange={e => setReferencia(e.target.value)}
                />
              </label>
              <button
                type="button"
                className="btn-gold-sm"
                disabled={busy}
                onClick={() =>
                  void runAction(
                    `/api/admin/pagos/${r.folio}/manual`,
                    'POST',
                    { metodo, referencia },
                    'Cobro manual registrado y reserva confirmada.'
                  )
                }
              >
                Confirmar cobro
              </button>
            </div>
          </div>
        )}

        {msg && <p role="status">{msg}</p>}
        {err && (
          <p role="alert" className="incident-note">
            {err}
          </p>
        )}
      </div>
    </details>
  )
}
