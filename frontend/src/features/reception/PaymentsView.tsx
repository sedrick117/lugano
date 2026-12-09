import { useMemo, useState } from 'react'
import { formatDateShort, formatTime12 } from '../../shared/format'
import type { PaymentItem, Reservation } from './types'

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

export function PaymentsView({
  reservas,
  onUpdated,
}: {
  reservas: Reservation[]
  onUpdated?: () => Promise<void>
}) {
  const [statusFilter, setStatusFilter] = useState('')
  const [q, setQ] = useState('')
  const [busyId, setBusyId] = useState('')
  const [msg, setMsg] = useState('')
  const [err, setErr] = useState('')

  const items = useMemo(() => {
    const flat: (PaymentItem & { folio: string; cliente: string; inicio: string; incidencia: string })[] = []
    for (const r of reservas) {
      for (const p of r.pagos || []) {
        flat.push({
          ...p,
          folio: r.folio,
          cliente: r.nombre,
          inicio: r.inicio,
          incidencia: r.incidencia || '',
        })
      }
    }
    return flat.filter(item => {
      if (statusFilter && item.estado !== statusFilter) return false
      if (q.trim()) {
        const needle = q.trim().toLocaleLowerCase()
        return (
          item.cliente.toLocaleLowerCase().includes(needle) ||
          item.folio.toLocaleLowerCase().includes(needle) ||
          item.id.toLocaleLowerCase().includes(needle)
        )
      }
      return true
    })
  }, [reservas, statusFilter, q])

  async function refund(paymentId: string, cliente: string) {
    if (!confirm(`¿Emitir reembolso para el pago ${paymentId} de ${cliente}? Se cancelará la reservación y se liberarán las mesas.`)) {
      return
    }
    setBusyId(paymentId)
    setMsg('')
    setErr('')
    try {
      const res = await fetch(`/api/admin/pagos/${encodeURIComponent(paymentId)}/reembolso`, {
        method: 'POST',
      })
      const body = await res.json().catch(() => ({}))
      if (!res.ok) throw new Error(body.error || 'No se pudo emitir el reembolso.')
      setMsg(`Reembolso emitido para ${paymentId}.`)
      await onUpdated?.()
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'No se pudo emitir el reembolso.')
    } finally {
      setBusyId('')
    }
  }

  return (
    <>
      <div className="section-head">
        <div>
          <h2>Pagos y conciliación</h2>
          <p className="muted-sub">{items.length} movimientos registrados</p>
        </div>
      </div>

      <div className="filters">
        <label>
          Buscar por cliente, folio o referencia
          <input type="search" placeholder="Nombre, folio o ID" value={q} onChange={e => setQ(e.target.value)} />
        </label>
        <label>
          Estado del pago
          <select value={statusFilter} onChange={e => setStatusFilter(e.target.value)}>
            <option value="">Todos los estados</option>
            {Object.entries(paymentStates).map(([k, v]) => (
              <option key={k} value={k}>
                {v}
              </option>
            ))}
          </select>
        </label>
      </div>

      {msg && <p role="status">{msg}</p>}
      {err && <p role="alert" className="incident-note">{err}</p>}

      {items.length ? (
        <div className="table-wrap">
          <table className="data-table">
            <thead>
              <tr>
                <th>Referencia</th>
                <th>Cliente</th>
                <th>Fecha servicio</th>
                <th>Estado / Método</th>
                <th className="num">Importe</th>
                <th>Acciones</th>
              </tr>
            </thead>
            <tbody>
              {items.map(item => (
                <tr key={item.id + '-' + item.folio}>
                  <td data-label="Referencia">
                    <code>{item.id}</code>
                    {item.referencia && <div className="muted-sub">Ref: {item.referencia}</div>}
                  </td>
                  <td data-label="Cliente">
                    <strong>{item.cliente}</strong>
                    <div className="muted-sub">Folio {item.folio.slice(0, 8)}…</div>
                  </td>
                  <td data-label="Fecha de servicio">
                    {formatDateShort(item.inicio)} · {formatTime12(item.inicio)}
                  </td>
                  <td data-label="Estado">
                    {paymentStates[item.estado] || item.estado}
                    {item.metodo ? ` · ${item.metodo}` : ''}
                    {item.incidencia ? ` · ${item.incidencia}` : ''}
                  </td>
                  <td className="num" data-label="Importe">
                    {item.importe.toLocaleString('es-MX')} {item.moneda}
                  </td>
                  <td data-label="Acciones">
                    {item.estado === 'approved' ? (
                      <button
                        type="button"
                        className="danger-action"
                        disabled={busyId === item.id}
                        onClick={() => void refund(item.id, item.cliente)}
                      >
                        {busyId === item.id ? 'Reembolsando…' : 'Emitir reembolso'}
                      </button>
                    ) : (
                      <span className="muted-sub">—</span>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      ) : (
        <p className="empty">No hay pagos registrados con los filtros actuales</p>
      )}
    </>
  )
}
