import { useEffect, useState } from 'react'

type UpcomingEvent = {
  id: string
  isoDate: string
  image: string
  imageAlt: string
  dateLabel: string
  timeLabel: string
  title: string
  zone: string
  capacity: string
  description: string
  details: string[]
  recommendation: string
}

export function EventsCarousel({ onReserveDate }: { onReserveDate: (isoDate: string) => void }) {
  const [index, setIndex] = useState(0)
  const [expanded, setExpanded] = useState(false)
  const [paused, setPaused] = useState(false)
  const [upcomingEvents,setEvents]=useState<UpcomingEvent[]>([])
  const [error,setError]=useState(false)
  useEffect(()=>{fetch('/api/eventos').then(r=>{if(!r.ok)throw Error();return r.json()}).then(setEvents).catch(()=>setError(true))},[])
  const total = upcomingEvents.length
  const current = upcomingEvents[index]

  useEffect(() => {
    if (total < 2 || paused || expanded) return
    const timer = setInterval(() => {
      setIndex(prev => (prev + 1) % total)
    }, 5500)
    return () => clearInterval(timer)
  }, [paused, expanded, total])

  function go(nextIndex: number) {
    setIndex((nextIndex + total) % total)
    setExpanded(false)
  }

  if(!current) return <div><h2>Próximos eventos</h2><p>{error?"No se pudieron cargar los eventos.":"Por el momento no hay eventos publicados."}</p></div>
  return (
    <div
      className="events-carousel"
      aria-roledescription="carrusel"
      aria-label="Próximos eventos en Lugano"
      onMouseEnter={() => setPaused(true)}
      onMouseLeave={() => setPaused(false)}
      onFocus={() => setPaused(true)}
      onBlur={() => setPaused(false)}
    >
      <div className="carousel-head">
        <div>
          <h2>Próximos eventos</h2>
          <p className="extra-meta">
            Haz clic en el evento para desplegar la información · Horario de Ciudad de México
          </p>
        </div>
        <div className="carousel-controls">
          <button
            type="button"
            className="carousel-btn"
            aria-label="Evento anterior"
            onClick={() => go(index - 1)}
          >
            ‹
          </button>
          <span className="carousel-count">
            {index + 1} / {total}
          </span>
          <button
            type="button"
            className="carousel-btn"
            aria-label="Siguiente evento"
            onClick={() => go(index + 1)}
          >
            ›
          </button>
        </div>
      </div>

      <article className="event-slide" key={current.id}>
        <button
          type="button"
          className="event-slide-trigger"
          aria-expanded={expanded}
          onClick={() => setExpanded(prev => !prev)}
        >
          <div className="event-cover-wrap">
            <img className="event-cover" src={current.image} alt={current.imageAlt} />
          </div>
          <div className="event-date-row">
            <span className="event-date">{current.dateLabel}</span>
            <span className="event-time">{current.timeLabel}</span>
          </div>
          <h3>{current.title}</h3>
          <p className="extra-copy">{current.description}</p>
          <div className="event-meta">
            <span>{current.zone}</span>
            <span>{current.capacity}</span>
            <span className="event-toggle-label">
              {expanded ? 'Ocultar detalles ⌃' : 'Ver más información ⌄'}
            </span>
          </div>
        </button>

        {expanded && (
          <div className="event-details">
            <strong>Lo que incluye esta fecha</strong>
            <ul>
              {current.details.map(item => (
                <li key={item}>{item}</li>
              ))}
            </ul>
            <p className="extra-meta">{current.recommendation}</p>
            <div className="event-slide-foot">
              <button
                type="button"
                className="secondary-btn"
                onClick={() => {
                  onReserveDate(current.isoDate)
                  document.getElementById('reservar')?.scrollIntoView({ behavior: 'smooth' })
                }}
              >
                Reservar mesa para esta fecha
              </button>
            </div>
          </div>
        )}
      </article>

      <div className="carousel-dots" role="tablist" aria-label="Elegir evento">
        {upcomingEvents.map((ev, i) => (
          <button
            key={ev.id}
            type="button"
            role="tab"
            aria-selected={i === index}
            aria-label={`Ver ${ev.title}`}
            onClick={() => go(i)}
          />
        ))}
      </div>
    </div>
  )
}
