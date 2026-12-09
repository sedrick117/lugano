import { QuoteRequest } from './features/events-quotes/Quotes'
import { PaymentPreview } from './features/booking/Receipt'
import { useEffect, useState } from 'react'
import { createRoot } from 'react-dom/client'
import { Booking, type PublicServiceConfig } from './features/booking/Booking'
import { EventsCarousel } from './features/booking/EventsCarousel'
import './style.css'
import { Dashboard } from './features/reception/Dashboard'

function InstagramIcon() {
  return (
    <svg
      width="16"
      height="16"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.5"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <rect x="2" y="2" width="20" height="20" rx="5" ry="5" />
      <path d="M16 11.37A4 4 0 1 1 12.63 8 4 4 0 0 1 16 11.37z" />
      <line x1="17.5" y1="6.5" x2="17.51" y2="6.5" />
    </svg>
  )
}

function Wordmark() {
  return (
    <span className="lugano-wordmark">
      <span>Lugano</span>
      <small>EST. 1994</small>
    </span>
  )
}

const defaultConfig: PublicServiceConfig = {
  tarifa: 100,
  vigenciaMinutos: 15,
  horarios: ['13:00', '15:00', '17:00', '19:00', '21:00'],
  politica: 'El apartado se confirma al completar el pago.',
  direccion: 'Blvd. Guadiana L18 y L19, Fracc. Lomas del Parque',
  telefonos: '618 130 1040 · 618 130 1548 · 618 832 9823',
  instagram: '@lugano1994',
}

function App() {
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

  const handleClean = config.instagram.replace(/^@/, '') || 'lugano1994'
  const igUrl = `https://www.instagram.com/${handleClean}/`
  const phoneParts = config.telefonos
    .split(/[·,]/)
    .map(p => p.trim())
    .filter(Boolean)

  return (
    <>
      <header>
        <div className="mast">
          <a className="brand" href="./" aria-label="Lugano, inicio">
            <Wordmark />
          </a>
          <nav aria-label="Principal">
            <a href="#reservar">Reservaciones</a>
            <a href="#detalles">Detalles</a>
            <a href="#eventos">Eventos</a>
            <a className="nav-admin" href="/admin">Administración</a>
            <a
              className="nav-instagram"
              href={igUrl}
              target="_blank"
              rel="noreferrer"
              aria-label={`Instagram de Lugano ${config.instagram}`}
            >
              <InstagramIcon />
              <span>{config.instagram}</span>
            </a>
          </nav>
        </div>
      </header>
      <main>
        <section className="spread" id="reservar" aria-labelledby="title">
          <article>
            <div className="kicker">Reservaciones en línea</div>
            <h1 id="title">
              Reserva <br />
              <em>tu mesa</em>
            </h1>
            <p className="intro">
              Elige el día, el número de personas y el horario disponible para tu visita.
            </p>
            <p className="price">
              <strong>${config.tarifa} MXN por mesa</strong> · Hasta 4 comensales por mesa · Vigencia de apartado de {config.vigenciaMinutos} minutos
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
              <i>Desde 1994 · Durango</i>
            </figcaption>
            <div className="restaurant-story">
              <p className="story-intro">
                Con más de 30 años de trayectoria, Lugano fusiona la gastronomía italiana con un toque mexicano para crear una experiencia única en Durango. Inspirado en los recuerdos de Suiza de su fundadora, es un lugar para disfrutar un buen vino y auténticos sabores mediterráneos.
              </p>
              <h2>Especialidades que enamoran</h2>
              <dl className="story-specialties">
                <div><dt>Filete Lugano</dt><dd>Filete de res con queso, pesto, jamón serrano y salsa de champiñones al vino tinto.</dd></div>
                <div><dt>Salmón Real</dt><dd>Salmón en salsa de camarones con reducción de vino espumoso.</dd></div>
                <div><dt>Tiramisú</dt><dd>El postre clásico italiano con licor de café y mascarpone.</dd></div>
              </dl>
              <address>
                {config.direccion}<br />
                {phoneParts.map((tel, idx) => (
                  <span key={tel}>
                    {idx > 0 && <span aria-hidden="true"> · </span>}
                    <a href={'tel:' + tel.replace(/\s+/g, '')}>{tel}</a>
                  </span>
                ))}
              </address>
              <p className="story-tag">#LoQueTodosQueremosProbar</p>
            </div>
          </figure>
        </section>

        <section id="detalles">
          <h2>Detalles de la reservación</h2>
          <dl>
            <div>
              <dt>Tarifa por mesa</dt>
              <dd>${config.tarifa} MXN</dd>
            </div>
            <div>
              <dt>Capacidad por mesa</dt>
              <dd>4 personas</dd>
            </div>
            <div>
              <dt>Vigencia del apartado</dt>
              <dd>Hasta {config.vigenciaMinutos} minutos</dd>
            </div>
          </dl>
        </section>

        <section id="eventos" className="public-extra">
          <div className="extra-grid">
            <EventsCarousel
              onReserveDate={isoDate =>
                setRequestedDate(prev => ({ date: isoDate, seq: (prev?.seq || 0) + 1 }))
              }
            />
            <div className="extra-block private-quote-box">
              <h2>Cotizar un evento privado</h2>
              <p className="extra-copy">
                ¿Planeas una celebración, pedida de mano, cena corporativa o reunión privada? Escríbenos para revisar fechas, zonas y mesas disponibles.
              </p>
              <QuoteRequest horarios={config.horarios} />
              <div className="extra-actions">
                <a
                  className="secondary-btn"
                  href={igUrl}
                  target="_blank"
                  rel="noreferrer"
                >
                  <InstagramIcon />
                  <span>Cotizar por Instagram</span>
                </a>
                <span className="extra-meta">
                  Atención directa en {config.instagram} · Horario de Ciudad de México
                </span>
              </div>
            </div>
          </div>
        </section>
      </main>
      <footer className="site-footer">
        <div className="footer-inner">
          <a className="brand" href="./" aria-label="Lugano, inicio">
            <Wordmark />
          </a>
          <div className="footer-meta">
            <a
              className="footer-instagram"
              href={igUrl}
              target="_blank"
              rel="noreferrer"
            >
              <InstagramIcon />
              <span>Instagram · {config.instagram}</span>
            </a>
            <span>Lugano · Reservaciones en horario de Ciudad de México</span>
          </div>
        </div>
      </footer>
    </>
  )
}

createRoot(document.getElementById('root')!).render(
  location.pathname.replace(/\/$/, '') === '/admin' ? <Dashboard /> : location.search === '?vista=pago' ? <PaymentPreview /> : <App />
)
