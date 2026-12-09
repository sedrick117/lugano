import { useCallback, useEffect, useState } from 'react'
import { formatDateTime12 } from '../../shared/format'
import { formatOccasion } from './occasions'

type Detail = {
  nombre: string
  telefono: string
  folio: string
  estado: string
  inicio: string
  vence: string
  personas: number
  mesas: number[]
  tarifa: number
  total: number
  ocasion?: string
  notas?: string
  checkout: boolean
}

export const states: Record<string, string> = {
  apartado: 'Pendiente de pago',
  confirmada: 'Reservación confirmada',
  incidencia: 'En revisión',
  vencido: 'Apartado vencido',
  rechazada: 'Pago rechazado',
  cancelada: 'Cancelada',
}

function remainingLabel(vence: string, nowMs: number) {
  const diff = Math.max(0, Math.floor((Date.parse(vence) - nowMs) / 1000))
  const min = Math.floor(diff / 60)
  const sec = diff % 60
  if (diff === 0) return 'Tiempo de apartado concluido'
  return `${min}:${String(sec).padStart(2, '0')} min restantes`
}

export function Receipt({ folio, onClose }: { folio: string; onClose: () => void }) {
  const [data, setData] = useState<Detail>()
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const [nowMs, setNowMs] = useState(() => Date.now())

  const read = useCallback(
    async (signal?: AbortSignal) => {
      try {
        const res = await fetch('/api/comprobantes/' + folio, { signal, cache: 'no-store' })
        if (!res.ok) throw Error('No pudimos recuperar el comprobante.')
        setData(await res.json())
        setError('')
      } catch (e) {
        if (!signal?.aborted) {
          setError(e instanceof Error ? e.message : 'No se pudo consultar el estado.')
        }
      }
    },
    [folio]
  )

  useEffect(() => {
    const ctrl = new AbortController()
    async function returned() {
      const id = new URLSearchParams(location.search).get('session_id')
      if (id && /^cs_test_[a-zA-Z0-9]+$/.test(id)) {
        try {
          const check = await fetch('/api/pagos/' + folio + '/verificar/' + id, {
            method: 'POST',
            signal: ctrl.signal,
          })
          if (!check.ok) throw Error()
        } catch {
          if (!ctrl.signal.aborted) {
            setError(
              'No se pudo verificar el retorno de Stripe. El estado se actualizará al conciliar el cobro.'
            )
          }
        }
      }
      if (!ctrl.signal.aborted) await read(ctrl.signal)
    }
    void returned()
    const timer = setInterval(() => void read(ctrl.signal), 6000)
    return () => {
      ctrl.abort()
      clearInterval(timer)
    }
  }, [folio, read])

  useEffect(() => {
    if (data?.estado !== 'apartado') return
    const tick = setInterval(() => setNowMs(Date.now()), 1000)
    return () => clearInterval(tick)
  }, [data?.estado])

  async function pay() {
    setBusy(true)
    setError('')
    try {
      const res = await fetch('/api/pagos/' + folio + '/checkout', { method: 'POST' })
      const body = await res.json()
      if (!res.ok) throw Error(body.error)
      location.assign(body.url)
    } catch (e) {
      setError(e instanceof Error ? e.message : 'No pudimos abrir el checkout.')
      setBusy(false)
    }
  }

  const occasionText = formatOccasion(data?.ocasion)

  return (
    <section className="receipt">
      <h2>{data ? states[data.estado] : 'Tu comprobante'}</h2>
      {data && (
        <>
          <p>
            <strong>{data.nombre}</strong>
            <br />
            {formatDateTime12(data.inicio)} · hora local
          </p>
          <dl className="receipt-lines">
            <div>
              <dt>Estado</dt>
              <dd>{states[data.estado] || data.estado}</dd>
            </div>
            <div>
              <dt>Comensales</dt>
              <dd>{data.personas}</dd>
            </div>
            <div>
              <dt>Mesas asignadas</dt>
              <dd>{data.mesas.join(', ')}</dd>
            </div>
            <div>
              <dt>
                {data.mesas.length} × ${data.tarifa} por mesa
              </dt>
              <dd>${data.total} MXN</dd>
            </div>
            <div>
              <dt>Teléfono</dt>
              <dd>{data.telefono || 'Sin registrar'}</dd>
            </div>
            {occasionText && (
              <div>
                <dt>Ocasión</dt>
                <dd>{occasionText}</dd>
              </div>
            )}
            {data.notas && (
              <div className="receipt-line-stack">
                <dt>Notas y detalles</dt>
                <dd>{data.notas}</dd>
              </div>
            )}
          </dl>
          <p>
            Recordatorio por WhatsApp dos horas antes de las reservaciones confirmadas. Envíos pendientes de activación.
          </p>
          {data.estado === 'apartado' && (
            <>
              <div className="policy-box">
                <strong>Vigencia del apartado: {remainingLabel(data.vence, nowMs)}</strong>
                <div>
                  Completa el pago antes del {formatDateTime12(data.vence)}.
                </div>
              </div>
              <StripePayment total={data.total} busy={busy} enabled={data.checkout && Date.parse(data.vence)>nowMs} onPay={pay} />
              {!data.checkout && <p className="checkout-note" role="status">El pago con tarjeta estará disponible próximamente.</p>}
            </>
          )}
          {data.estado === 'vencido' && (
            <p>El apartado venció. Puedes consultar otro horario disponible.</p>
          )}
        </>
      )}
      <small>Folio {folio}</small>
      {error && <p role="alert">{error}</p>}
      <div className="receipt-actions">
        <button type="button" className="secondary" onClick={() => window.print()}>
          Imprimir o guardar PDF
        </button>
      </div>
      <button className="secondary receipt-close" style={{ width: '100%', marginTop: 10 }} onClick={onClose}>
        Consultar otro horario
      </button>
    </section>
  )
}

function StripePayment({total,busy=false,enabled=false,onPay}:{total:number;busy?:boolean;enabled?:boolean;onPay?:()=>void}) {
  return <>
    <p>Pago con tarjeta en Stripe Checkout</p>
    <button className="pay-btn" type="button" onClick={onPay} disabled={busy || !enabled}>
      {busy ? 'Abriendo Stripe…' : `Pagar con Stripe · $${total} MXN`}
    </button>
  </>
}

export function PaymentPreview() {
  return <main style={{maxWidth:640,paddingBlock:40}}>
    <section className="receipt">
      <p className="kicker">Lugano · Vista previa</p>
      <h1 style={{fontSize:40}}>Apartado de mesa</h1>
      <p>1 mesa · $100 MXN</p>
      <StripePayment total={100} />
      <p className="checkout-note">Ejemplo del paso de pago. Aquí no se crea una reservación ni se realiza un cobro.</p>
      <a className="contact" href="/">Volver a Lugano</a>
    </section>
  </main>
}
