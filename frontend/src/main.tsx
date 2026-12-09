import { Suspense, lazy, useEffect, useState } from 'react'
import { createRoot } from 'react-dom/client'
import { Booking, type PublicServiceConfig } from './features/booking/Booking'
import { EventsCarousel } from './features/booking/EventsCarousel'
import { MenuSection } from './features/booking/MenuSection'
import { PaymentPage } from './features/booking/PaymentPage'
import { InstagramIcon, PublicFooter, PublicHeader } from './features/booking/PublicChrome'
import { TicketPage } from './features/booking/TicketPage'
import { folioFromPath } from './features/booking/reservation'
import { QuoteRequest } from './features/events-quotes/Quotes'
import './features/reception/dashboard.css'
import './style.css'

const Dashboard = lazy(() => import('./features/reception/Dashboard').then(m => ({ default: m.Dashboard })))

const defaultConfig: PublicServiceConfig = {
  tarifa: 100,
  vigenciaMinutos: 15,
  horarios: ['13:00', '15:00', '17:00', '19:00', '21:00'],
  politica: 'El apartado se confirma al completar el pago.',
  direccion: 'Blvd. Guadiana L18 y L19, Fracc. Lomas del Parque',
  telefonos: '618 130 1040 · 618 130 1548 · 618 832 9823',
  instagram: '@lugano1994',
}

function Home() {
  const [requestedDate, setRequestedDate] = useState<{ date: string; seq: number }>()
  const [config, setConfig] = useState<PublicServiceConfig>(defaultConfig)

  useEffect(() => {
    fetch('/api/configuracion', { cache: 'no-store' })
      .then(r => (r.ok ? r.json() : null))
      .then((d: PublicServiceConfig | null) => {
        if (d && typeof d.tarifa === 'number') setConfig(d)
      })
      .catch(() => {})
  }, [])

  const igUrl = `https://www.instagram.com/${config.instagram.replace(/^@/, '') || 'lugano1994'}/`
  const phoneParts = config.telefonos
    .split(/[·,]/)
    .map(p => p.trim())
    .filter(Boolean)

  return (
    <>
      <PublicHeader instagram={config.instagram} />
      <main>
        <section className="spread" id="reservar" aria-labelledby="title">
          <article>
            <h1 id="title">Reserva tu mesa</h1>
            <p className="intro">
              Elige día, personas y horario. Te mostramos la mesa en el salón, pagas ${config.tarifa} MXN por mesa y
              recibes tu ticket con QR por WhatsApp.
            </p>
            <Booking requestedDate={requestedDate} config={config} />
          </article>
          <figure>
            <img
              src="/lugano-salon.jpg"
              alt="Salón en piedra natural y madera nogal de Restaurante Lugano con mesas vestidas para la sobremesa"
            />
            <figcaption>
              <span>Lugano</span>
              <span>Desde 1994 · Durango</span>
            </figcaption>
            <div className="restaurant-story">
              <p className="story-intro">
                Con más de 30 años de trayectoria, Lugano fusiona la gastronomía italiana con un toque mexicano. Inspirado en
                los recuerdos de Suiza de su fundadora, es un lugar para disfrutar un buen vino y sabores mediterráneos.
              </p>
              <address>
                {config.direccion}
                <br />
                {phoneParts.map((tel, idx) => (
                  <span key={tel}>
                    {idx > 0 && <span aria-hidden="true"> · </span>}
                    <a href={'tel:' + tel.replace(/\s+/g, '')}>{tel}</a>
                  </span>
                ))}
              </address>
            </div>
          </figure>
        </section>

        <MenuSection />

        <section id="eventos" className="public-extra">
          <div className="extra-grid">
            <EventsCarousel
              onReserveDate={isoDate => {
                setRequestedDate(prev => ({ date: isoDate, seq: (prev?.seq || 0) + 1 }))
                document.getElementById('reservar')?.scrollIntoView({ behavior: 'smooth' })
              }}
            />
            <div className="extra-block private-quote-box">
              <h2>Cotizar un evento privado</h2>
              <p className="extra-copy">
                ¿Planeas una celebración, pedida de mano, cena corporativa o reunión privada? Escríbenos para revisar fechas,
                zonas y mesas disponibles.
              </p>
              <QuoteRequest horarios={config.horarios} />
              <div className="extra-actions">
                <a className="secondary-btn" href={igUrl} target="_blank" rel="noreferrer">
                  <InstagramIcon />
                  <span>Cotizar por Instagram</span>
                </a>
              </div>
            </div>
          </div>
        </section>
      </main>
      <PublicFooter instagram={config.instagram}>
        <span>{config.direccion}</span>
      </PublicFooter>
    </>
  )
}

function App() {
  const path = location.pathname.replace(/\/$/, '')
  if (path === '/admin' || path.startsWith('/admin/')) return (
      <Suspense fallback={null}>
        <Dashboard />
      </Suspense>
    )
  const payFolio = folioFromPath('pago')
  if (payFolio) return <PaymentPage folio={payFolio} />
  const ticketFolio = folioFromPath('ticket')
  if (ticketFolio) return <TicketPage folio={ticketFolio} />
  // Enlaces anteriores de Stripe: /?reserva=<folio>&session_id=...
  const legacy = new URLSearchParams(location.search).get('reserva')
  if (legacy && /^[0-9a-f-]{36}$/i.test(legacy)) {
    location.replace('/pago/' + legacy + location.search.replace(/reserva=[^&]+&?/, ''))
    return null
  }
  return <Home />
}

createRoot(document.getElementById('root')!).render(<App />)
