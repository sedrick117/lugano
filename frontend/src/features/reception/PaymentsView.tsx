import { useMemo, useState } from 'react'
import { formatDateShort, formatMoney, formatTime12 } from '../../shared/format'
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
  expired: 'Vencido',
}

const methods: Record<string, string> = {
  stripe: 'Tarjeta',
  demo: 'Pago de prueba',
  manual: 'Manual',
  efectivo: 'Efectivo',
}

const tone: Record<string, string> = {
  approved: 'confirmada',
  pending: 'apartado',
  in_process: 'apartado',
  rejected: 'rechazada',
  refunded: 'vencido',
  expired: 'vencido',
  cancelled: 'vencido',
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
    if (!confirm(`¿Reembolsar el pago de ${cliente}? Se cancela la reservación y se liberan sus mesas.`)) {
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
      setMsg(`Reembolso emitido para ${cliente}`)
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
          <h2>Conciliación</h2>
          <p className="muted-sub">
            {items.length} movimientos · {formatMoney(items.filter(i => i.estado === 'approved').reduce((n, i) => n + i.importe, 0))} aprobados
          </p>
        </div>
      </div>

      <div className="filters">
        <label>
          Buscar
          <input type="search" placeholder="Cliente, folio o referencia" value={q} onChange={e => setQ(e.target.value)} />
        </label>
        <label>
          Estado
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
          <table className="data-table pay-table">
            <thead>
              <tr>
                <th>Cliente</th>
                <th>Servicio</th>
                <th>Estado</th>
                <th className="num">Importe</th>
                <th aria-label="Acciones" />
              </tr>
            </thead>
            <tbody>
              {items.map(item => (
                <tr key={item.id + '-' + item.folio}>
                  <td data-label="Cliente">
                    <strong>{item.cliente}</strong>
                    <div className="pay-ref" title={item.id}>
                      Folio {item.folio.slice(0, 8).toUpperCase()} · {item.id}
                    </div>
                  </td>
                  <td data-label="Servicio" className="nowrap">
                    {formatDateShort(item.inicio)}
                    <div className="muted-sub">{formatTime12(item.inicio)}</div>
                  </td>
                  <td data-label="Estado">
                    <span className={`status-pill status-${tone[item.estado] || 'vencido'}`}>
                      <span className="status-dot" aria-hidden="true" />
                      {paymentStates[item.estado] || item.estado}
                    </span>
                    <div className="muted-sub">
                      {methods[item.metodo || ''] || item.metodo || '—'}
                      {item.incidencia ? ` · ${item.incidencia}` : ''}
                    </div>
                  </td>
                  <td className="num nowrap" data-label="Importe">
                    {formatMoney(item.importe)}
                  </td>
                  <td className="num" data-label="Acciones">
                    {item.estado === 'approved' && (
                      <button
                        type="button"
                        className="quiet-danger"
                        disabled={busyId === item.id}
                        onClick={() => void refund(item.id, item.cliente)}
                      >
                        {busyId === item.id ? 'Reembolsando…' : 'Reembolsar'}
                      </button>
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
