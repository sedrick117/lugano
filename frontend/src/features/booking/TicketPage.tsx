import { useCallback, useEffect, useState } from 'react'
import QRCode from 'qrcode'
import { friendlyError, shortFolio } from '../../shared/api'
import { PublicFooter, PublicHeader } from './PublicChrome'
import { fetchReservation, fullDate, hourLabel, prettyPhone, tablesLabel, type ReservationDetail } from './reservation'
import { formatOccasion } from './occasions'
import './pages.css'

type Staff = { usuario: string; nombre: string }
type CheckinResult = { resultado: string; llegada?: string; registradoPor?: string }

const INK = '#141925'
const PAPER = '#fbf8f1'
const GOLD = '#d2ae65'

function ticketUrl(folio: string) {
  return `${location.origin}/ticket/${folio}`
}

/** Dibuja el ticket completo en un canvas para descargarlo como imagen. */
async function drawTicket(d: ReservationDetail, qr: string) {
  await document.fonts.ready
  const W = 1080
  const H = 1720
  const c = document.createElement('canvas')
  c.width = W
  c.height = H
  const g = c.getContext('2d')!
  g.fillStyle = '#efe7d8'
  g.fillRect(0, 0, W, H)
  const x = 60
  const w = W - 120
  g.fillStyle = PAPER
  g.beginPath()
  g.roundRect(x, 60, w, H - 120, 36)
  g.fill()
  g.fillStyle = INK
  g.beginPath()
  g.roundRect(x, 60, w, 240, [36, 36, 0, 0])
  g.fill()
  g.fillStyle = GOLD
  g.textAlign = 'center'
  g.font = '120px "Great Vibes", Baskervville, serif'
  g.fillText('Lugano', W / 2, 210)
  g.font = '28px Inter, sans-serif'
  g.fillStyle = 'rgba(246,241,231,0.8)'
  g.fillText('Ticket de reservación', W / 2, 262)

  g.textAlign = 'left'
  let y = 380
  g.fillStyle = INK
  g.font = '64px Baskervville, Georgia, serif'
  g.fillText(d.nombre.slice(0, 26), x + 60, y)
  y += 70
  g.font = '34px Inter, sans-serif'
  g.fillStyle = '#45433e'
  g.fillText(`${fullDate(d.inicio)} · ${hourLabel(d.inicio)}`, x + 60, y)
  y += 56
  g.fillText(`${d.personas} ${d.personas === 1 ? 'persona' : 'personas'} · ${tablesLabel(d.mesas)}${d.zona ? ' · ' + d.zona : ''}`, x + 60, y)

  // Línea de corte con muescas
  y += 70
  g.fillStyle = '#efe7d8'
  g.beginPath()
  g.arc(x, y, 30, 0, Math.PI * 2)
  g.arc(x + w, y, 30, 0, Math.PI * 2)
  g.fill()
  g.strokeStyle = 'rgba(112,80,53,0.45)'
  g.setLineDash([14, 12])
  g.lineWidth = 3
  g.beginPath()
  g.moveTo(x + 50, y)
  g.lineTo(x + w - 50, y)
  g.stroke()
  g.setLineDash([])

  const img = new Image()
  img.src = qr
  await img.decode()
  const size = 640
  g.drawImage(img, (W - size) / 2, y + 60, size, size)
  y += 60 + size + 70
  g.textAlign = 'center'
  g.fillStyle = INK
  g.font = '600 52px Inter, sans-serif'
  g.fillText(shortFolio(d.folio), W / 2, y)
  g.font = '30px Inter, sans-serif'
  g.fillStyle = '#45433e'
  g.fillText('Muestra este código en recepción. Sirve para una sola entrada', W / 2, y + 60)
  return c
}

function downloadIcs(d: ReservationDetail) {
  const start = new Date(d.inicio)
  const end = new Date(start.getTime() + 2 * 3600 * 1000)
  const fmt = (t: Date) => t.toISOString().replace(/[-:]/g, '').replace(/\.\d{3}/, '')
  const ics = [
    'BEGIN:VCALENDAR',
    'VERSION:2.0',
    'PRODID:-//Lugano//Reservaciones//ES',
    'BEGIN:VEVENT',
    `UID:${d.folio}@lugano`,
    `DTSTAMP:${fmt(new Date())}`,
    `DTSTART:${fmt(start)}`,
    `DTEND:${fmt(end)}`,
    `SUMMARY:Reservación en Lugano (${d.personas} personas)`,
    `DESCRIPTION:Folio ${shortFolio(d.folio)}. Ticket: ${ticketUrl(d.folio)}`,
    'LOCATION:Lugano\\, Blvd. Guadiana\\, Durango',
    'END:VEVENT',
    'END:VCALENDAR',
  ].join('\r\n')
  const a = document.createElement('a')
  a.href = URL.createObjectURL(new Blob([ics], { type: 'text/calendar' }))
  a.download = `lugano-${shortFolio(d.folio)}.ics`
  a.click()
}

export function TicketPage({ folio }: { folio: string }) {
  const [data, setData] = useState<ReservationDetail>()
  const [qr, setQr] = useState('')
  const [error, setError] = useState('')
  const [note, setNote] = useState('')
  const [staff, setStaff] = useState<Staff>()
  const [checkin, setCheckin] = useState<CheckinResult>()
  const isNew = new URLSearchParams(location.search).has('nuevo')

  const load = useCallback(async () => {
    try {
      const d = await fetchReservation(folio)
      if (d.estado === 'apartado') {
        location.replace('/pago/' + folio)
        return
      }
      setData(d)
    } catch (e) {
      setError(friendlyError(e))
    }
  }, [folio])

  // Recién pagado, el ticket sale por WhatsApp en segundos: se consulta unas veces más.
  const waPending = isNew && data?.estado === 'confirmada' && !!data.telefono && (!data.whatsapp || data.whatsapp === 'pending')
  const [waTries, setWaTries] = useState(0)
  useEffect(() => {
    if (!waPending || waTries >= 8) return
    const t = setTimeout(() => {
      setWaTries(n => n + 1)
      void load()
    }, 2500)
    return () => clearTimeout(t)
  }, [waPending, waTries, load])

  useEffect(() => {
    void load()
    QRCode.toDataURL(ticketUrl(folio), { margin: 1, width: 640, color: { dark: INK, light: PAPER }, errorCorrectionLevel: 'M' }).then(setQr)
    fetch('/api/admin/me', { cache: 'no-store' })
      .then(r => (r.ok ? r.json() : null))
      .then(u => u && setStaff(u))
      .catch(() => {})
    const t = setInterval(load, 15000)
    return () => clearInterval(t)
  }, [folio, load])

  async function download() {
    if (!data || !qr) return
    const canvas = await drawTicket(data, qr)
    const a = document.createElement('a')
    a.href = canvas.toDataURL('image/png')
    a.download = `ticket-lugano-${shortFolio(folio)}.png`
    a.click()
    setNote('Ticket guardado en tus descargas')
  }

  async function share() {
    const url = ticketUrl(folio)
    if (navigator.share) {
      await navigator.share({ title: 'Mi reservación en Lugano', url }).catch(() => {})
      return
    }
    await navigator.clipboard.writeText(url)
    setNote('Enlace copiado')
  }

  async function registerEntry(force = false) {
    setError('')
    try {
      const res = await fetch('/api/admin/entrada', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ codigo: folio, forzar: force }),
      })
      const body = await res.json()
      if (!res.ok) throw new Error(body.error)
      setCheckin(body)
      await load()
    } catch (e) {
      setError(friendlyError(e))
    }
  }

  const used = Boolean(data?.llegada)
  const valid = data?.estado === 'confirmada'
  const occasion = formatOccasion(data?.ocasion)

  return (
    <>
      <PublicHeader links={false} />
      <main className="page-narrow ticket-page">
        {!data && !error && <p className="muted-line">Cargando tu ticket</p>}
        {!data && error && <p role="alert">{error}</p>}
        {data && (
          <>
            {isNew && valid && !used && (
              <div className="ticket-intro">
                <h1 className="page-title">Tu mesa está confirmada</h1>
                {!data.telefono ? (
                  <p>Guarda o descarga este ticket: el código QR es tu entrada.</p>
                ) : data.whatsapp === 'sent' ? (
                  <p className="wa-state wa-sent">
                    Te enviamos este ticket por WhatsApp al {prettyPhone(data.telefono)}. El día de tu visita te llega un recordatorio 2 horas antes.
                  </p>
                ) : data.whatsapp === 'failed' ? (
                  <p className="wa-state wa-failed">
                    {data.whatsappError
                      ? `El ${prettyPhone(data.telefono)} no tiene WhatsApp, así que no pudimos enviarte el ticket.`
                      : 'No pudimos enviarte el ticket por WhatsApp en este momento; el restaurante ya lo sabe.'}{' '}
                    Descárgalo aquí: el código QR es tu entrada.
                  </p>
                ) : (
                  <p className="wa-state">
                    Enviando tu ticket por WhatsApp al {prettyPhone(data.telefono)}… Mientras, guárdalo o descárgalo: el código QR es tu entrada.
                  </p>
                )}
              </div>
            )}
            <article className={`ticket${used ? ' is-used' : ''}${!valid ? ' is-void' : ''}`} aria-label="Ticket de reservación">
              <header className="ticket-head">
                <span className="ticket-brand">Lugano</span>
                <span>Ticket de reservación</span>
              </header>
              <div className="ticket-body">
                <p className={`ticket-state state-${used ? 'used' : valid ? 'valid' : 'void'}`}>
                  {used
                    ? `Entrada registrada a las ${hourLabel(data.llegada!)}`
                    : valid
                      ? 'Válido para una entrada'
                      : data.estado === 'cancelada'
                        ? 'Reservación cancelada'
                        : 'Sin validez'}
                </p>
                <h2 className="ticket-name">{data.nombre}</h2>
                <dl className="ticket-facts">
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
                    <dt>{data.mesas.length === 1 ? 'Mesa' : 'Mesas'}</dt>
                    <dd>
                      {data.mesas.join(', ')}
                      {data.zona ? <small> · {data.zona}</small> : null}
                    </dd>
                  </div>
                  {occasion && (
                    <div>
                      <dt>Ocasión</dt>
                      <dd>{occasion}</dd>
                    </div>
                  )}
                </dl>
              </div>
              <div className="ticket-cut" aria-hidden="true" />
              <div className="ticket-stub">
                <div className="qr-wrap">
                  {qr && <img src={qr} alt={`Código QR del folio ${shortFolio(folio)}`} width={240} height={240} />}
                  {(used || !valid) && <span className="qr-void">{used ? 'Ya utilizado' : 'Sin validez'}</span>}
                </div>
                <p className="ticket-folio">{shortFolio(folio)}</p>
                <p className="ticket-help">
                  {used ? 'Este código ya se usó y no permite otra entrada' : 'Muestra este código en recepción. Sirve para una sola entrada'}
                </p>
              </div>
            </article>

            <div className="ticket-actions">
              <button type="button" className="primary" onClick={download}>
                Descargar ticket
              </button>
              <div className="ticket-actions-row">
                <button type="button" onClick={share}>
                  Compartir
                </button>
                <button type="button" onClick={() => downloadIcs(data)}>
                  Agregar al calendario
                </button>
                <button type="button" onClick={() => window.print()}>
                  Imprimir o PDF
                </button>
              </div>
              {note && (
                <p className="muted-line" role="status">
                  {note}
                </p>
              )}
            </div>

            {staff && (
              <section className="staff-box" aria-label="Recepción">
                <strong>Recepción · {staff.nombre}</strong>
                {checkin?.resultado === 'otro_dia' ? (
                  <>
                    <p>Este ticket es de otro día ({fullDate(data.inicio)}). ¿Registrar la entrada de todos modos?</p>
                    <button type="button" className="secondary-wide" onClick={() => registerEntry(true)}>
                      Registrar de todos modos
                    </button>
                  </>
                ) : used ? (
                  <p>
                    El QR ya no permite otra entrada. Se registró a las {hourLabel(data.llegada!)}
                    {checkin?.registradoPor ? ` (@${checkin.registradoPor})` : ''}
                  </p>
                ) : valid ? (
                  <button type="button" className="primary" onClick={() => registerEntry(false)}>
                    Registrar entrada
                  </button>
                ) : (
                  <p>Este ticket no es válido para entrar.</p>
                )}
              </section>
            )}
            {error && <p role="alert">{error}</p>}
            <a className="back-link" href="/">
              Volver a Lugano
            </a>
          </>
        )}
      </main>
      <PublicFooter />
    </>
  )
}
