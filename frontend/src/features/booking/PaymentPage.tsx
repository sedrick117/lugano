import { useCallback, useEffect, useState } from 'react'
import { friendlyError, shortFolio } from '../../shared/api'
import { PublicFooter, PublicHeader } from './PublicChrome'
import { fetchReservation, fullDate, hourLabel, tablesLabel, type ReservationDetail } from './reservation'
import './pages.css'

function countdown(vence: string, now: number) {
  const s = Math.max(0, Math.floor((Date.parse(vence) - now) / 1000))
  return { left: s, text: `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}` }
}

/** Pantalla de pago: el cliente llega aquí en cuanto aparta su mesa. */
export function PaymentPage({ folio }: { folio: string }) {
  const [data, setData] = useState<ReservationDetail>()
  const [error, setError] = useState('')
  const [busy, setBusy] = useState<'' | 'stripe' | 'demo'>('')
  const [now, setNow] = useState(Date.now())

  const load = useCallback(async () => {
    try {
      const d = await fetchReservation(folio)
      if (d.estado === 'confirmada') {
        location.replace('/ticket/' + folio + '?nuevo=1')
        return
      }
      setData(d)
    } catch (e) {
      setError(friendlyError(e))
    }
  }, [folio])

  useEffect(() => {
    let stop = false
    ;(async () => {
      const session = new URLSearchParams(location.search).get('session_id')
      if (session && /^cs_test_[a-zA-Z0-9]+$/.test(session)) {
        await fetch(`/api/pagos/${folio}/verificar/${session}`, { method: 'POST' }).catch(() => null)
      }
      if (!stop) await load()
    })()
    const poll = setInterval(load, 5000)
    const tick = setInterval(() => setNow(Date.now()), 1000)
    return () => {
      stop = true
      clearInterval(poll)
      clearInterval(tick)
    }
  }, [folio, load])

  async function payStripe() {
    setBusy('stripe')
    setError('')
    try {
      const res = await fetch(`/api/pagos/${folio}/checkout`, { method: 'POST' })
      const body = await res.json()
      if (!res.ok) throw new Error(body.error)
      location.assign(body.url)
    } catch (e) {
      setError(friendlyError(e))
      setBusy('')
    }
  }

  async function payDemo() {
    setBusy('demo')
    setError('')
    try {
      const res = await fetch(`/api/pagos/${folio}/demo`, { method: 'POST' })
      const body = await res.json().catch(() => ({}))
      if (!res.ok) throw new Error(body.error)
      location.replace('/ticket/' + folio + '?nuevo=1')
    } catch (e) {
      setError(friendlyError(e))
      setBusy('')
    }
  }

  const timer = data ? countdown(data.vence, now) : undefined
  const open = data?.estado === 'apartado' && (timer?.left ?? 0) > 0

  return (
    <>
      <PublicHeader links={false} />
      <main className="page-narrow">
        <a className="back-link" href="/">
          Volver al inicio
        </a>
        {!data && !error && <p className="muted-line">Cargando tu reservación</p>}
        {!data && error && <p role="alert">{error}</p>}
        {data && (
          <div className="pay-layout">
            <section className="pay-card" aria-labelledby="pay-title">
              <p className="kicker">Paso final</p>
              <h1 id="pay-title" className="page-title">
                {open ? 'Confirma tu mesa' : data.estado === 'apartado' ? 'Se acabó el tiempo' : 'Este apartado ya no está activo'}
              </h1>
              <dl className="stub-lines">
                <div>
                  <dt>Nombre</dt>
                  <dd>{data.nombre}</dd>
                </div>
                <div>
                  <dt>Día</dt>
                  <dd>{fullDate(data.inicio)}</dd>
                </div>
                <div>
                  <dt>Hora</dt>
                  <dd>{hourLabel(data.inicio)}</dd>
                </div>
                <div>
                  <dt>Personas</dt>
                  <dd>{data.personas}</dd>
                </div>
                <div>
                  <dt>Lugar</dt>
                  <dd>
                    {tablesLabel(data.mesas)}
                    {data.zona ? ` · ${data.zona}` : ''}
                  </dd>
                </div>
                <div className="stub-total">
                  <dt>
                    {data.mesas.length} × ${data.tarifa} MXN
                  </dt>
                  <dd>${data.total} MXN</dd>
                </div>
              </dl>
              <p className="folio-line">Folio {shortFolio(folio)}</p>
            </section>

            <section className="pay-options" aria-label="Formas de pago">
              {open ? (
                <>
                  <div className="hold-timer" role="timer" aria-live="off">
                    <span>Tu mesa está apartada</span>
                    <strong>{timer!.text}</strong>
                    <span>minutos para pagar</span>
                  </div>

                  {data.checkout && (
                    <button className="primary" type="button" disabled={!!busy} onClick={payStripe}>
                      {busy === 'stripe' ? 'Abriendo pago seguro' : `Pagar $${data.total} MXN con tarjeta`}
                    </button>
                  )}

                  {data.demo && (
                    <div className="demo-box">
                      <strong>Pago de demostración</strong>
                      <p>
                        Confirma la reservación sin cobro real. Al instante recibes tu ticket con QR por WhatsApp y el
                        restaurante recibe el aviso.
                      </p>
                      <button className={data.checkout ? 'secondary-wide' : 'primary'} type="button" disabled={!!busy} onClick={payDemo}>
                        {busy === 'demo' ? 'Confirmando' : 'Confirmar con pago de prueba'}
                      </button>
                    </div>
                  )}

                  {!data.checkout && !data.demo && (
                    <p className="checkout-note">
                      El pago en línea aún no está activo. Llama al restaurante para confirmar tu mesa.
                    </p>
                  )}
                  <p className="fine-print">Si no completas el pago a tiempo, la mesa se libera sola y no se cobra nada.</p>
                </>
              ) : (
                <div className="closed-box">
                  <p>
                    {data.estado === 'rechazada'
                      ? 'El banco rechazó el pago y la mesa se liberó.'
                      : data.estado === 'cancelada'
                        ? 'Esta reservación fue cancelada.'
                        : 'El tiempo para pagar terminó y la mesa se liberó.'}
                  </p>
                  <a className="primary as-link" href="/#reservar">
                    Elegir otro horario
                  </a>
                </div>
              )}
              {error && <p role="alert">{error}</p>}
            </section>
          </div>
        )}
      </main>
      <PublicFooter />
    </>
  )
}
