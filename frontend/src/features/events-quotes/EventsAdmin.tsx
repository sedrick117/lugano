import { useEffect, useState } from 'react'
import type { FormEvent } from 'react'
import { formatDateShort, formatSlot12, formatTime12 } from '../../shared/format'
import type { TableBlock, TableDetail } from '../reception/types'

type EventContent = {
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

type AdminEvent = {
  id: string
  published: boolean
  content: EventContent
}

const galleryImages = [
  { value: '/lugano-maridaje.jpg', label: 'Maridaje y pasta fresca' },
  { value: '/lugano-acustica.jpg', label: 'Salón acústico con velas' },
  { value: '/lugano-brindis.jpg', label: 'Brindis y mesa de gala' },
  { value: '/lugano-cocina.jpg', label: 'Pizza artesanal y vinos' },
  { value: '/lugano-salon.jpg', label: 'Salón principal Lugano' },
  { value: '/sobremesa.webp', label: 'Sobremesa' },
]

export function EventsAdmin({
  today,
  horarios,
  mesasDetalle,
  onChanged,
}: {
  today: string
  horarios: string[]
  mesasDetalle: TableDetail[]
  onChanged?: () => Promise<void>
}) {
  const [events, setEvents] = useState<AdminEvent[]>([])
  const [blocks, setBlocks] = useState<TableBlock[]>([])
  const [editingId, setEditingId] = useState('')
  const [showForm, setShowForm] = useState(false)
  const [busy, setBusy] = useState(false)
  const [msg, setMsg] = useState('')
  const [err, setErr] = useState('')

  // Event form state
  const [title, setTitle] = useState('')
  const [isoDate, setIsoDate] = useState(today)
  const [dateLabel, setDateLabel] = useState('')
  const [timeLabel, setTimeLabel] = useState('7:30 p. m. – 10:30 p. m.')
  const [zone, setZone] = useState('Salón principal')
  const [capacity, setCapacity] = useState('Cupo limitado')
  const [image, setImage] = useState('/lugano-maridaje.jpg')
  const [description, setDescription] = useState('')
  const [detailsText, setDetailsText] = useState('')
  const [recommendation, setRecommendation] = useState('')
  const [published, setPublished] = useState(true)

  // Block form state
  const [blockTitle, setBlockTitle] = useState('')
  const [blockDate, setBlockDate] = useState(today)
  const [blockHour, setBlockHour] = useState(horarios[0] || '19:00')
  const [blockZone, setBlockZone] = useState('')
  const [blockTables, setBlockTables] = useState<number[]>([])
  const [blockNotes, setBlockNotes] = useState('')

  const zones = Array.from(new Set(mesasDetalle.map(m => m.zona)))

  async function load() {
    try {
      const r = await fetch('/api/admin/eventos', { cache: 'no-store' })
      if (!r.ok) throw Error('No se pudieron cargar los eventos.')
      const d = await r.json()
      setEvents(d.eventos || [])
      setBlocks(d.bloqueos || [])
      setErr('')
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'Error al cargar eventos.')
    }
  }

  useEffect(() => {
    void load()
  }, [])

  function resetForm() {
    setEditingId('')
    setTitle('')
    setIsoDate(today)
    setDateLabel('')
    setTimeLabel('7:30 p. m. – 10:30 p. m.')
    setZone(zones[0] || 'Salón principal')
    setCapacity('Cupo limitado')
    setImage('/lugano-maridaje.jpg')
    setDescription('')
    setDetailsText('')
    setRecommendation('')
    setPublished(true)
  }

  function startEdit(ev: AdminEvent) {
    setEditingId(ev.id)
    setTitle(ev.content.title)
    setIsoDate(ev.content.isoDate)
    setDateLabel(ev.content.dateLabel)
    setTimeLabel(ev.content.timeLabel)
    setZone(ev.content.zone)
    setCapacity(ev.content.capacity)
    setImage(ev.content.image)
    setDescription(ev.content.description)
    setDetailsText((ev.content.details || []).join('\n'))
    setRecommendation(ev.content.recommendation)
    setPublished(ev.published)
    setShowForm(true)
  }

  async function saveEvent(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setMsg('')
    setErr('')
    try {
      const url = editingId ? `/api/admin/eventos/${editingId}` : '/api/admin/eventos'
      const method = editingId ? 'PUT' : 'POST'
      const res = await fetch(url, {
        method,
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          title,
          isoDate,
          dateLabel,
          timeLabel,
          zone,
          capacity,
          image,
          imageAlt: `${title} en Restaurante Lugano`,
          description,
          details: detailsText.split('\n').map(s => s.trim()).filter(Boolean),
          recommendation,
          published,
        }),
      })
      const body = await res.json().catch(() => ({}))
      if (!res.ok) throw new Error(body.error || 'No se pudo guardar el evento.')
      setMsg(editingId ? 'Evento actualizado.' : 'Evento creado.')
      setShowForm(false)
      resetForm()
      await load()
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'No se pudo guardar el evento.')
    } finally {
      setBusy(false)
    }
  }

  async function togglePublish(ev: AdminEvent) {
    setBusy(true)
    setErr('')
    try {
      const res = await fetch(`/api/admin/eventos/${ev.id}/publicar`, {
        method: 'PATCH',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ published: !ev.published }),
      })
      if (!res.ok) throw Error('No se pudo cambiar la visibilidad del evento.')
      await load()
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'Error al actualizar.')
    } finally {
      setBusy(false)
    }
  }

  async function deleteEvent(id: string, titleText: string) {
    if (!confirm(`¿Eliminar el evento "${titleText}" del carrusel?`)) return
    setBusy(true)
    setErr('')
    try {
      const res = await fetch(`/api/admin/eventos/${id}`, { method: 'DELETE' })
      if (!res.ok) throw Error('No se pudo eliminar el evento.')
      await load()
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'Error al eliminar.')
    } finally {
      setBusy(false)
    }
  }

  async function saveBlock(e: FormEvent) {
    e.preventDefault()
    if (!blockZone && !blockTables.length) {
      setErr('Selecciona una zona completa o al menos una mesa para bloquear.')
      return
    }
    setBusy(true)
    setMsg('')
    setErr('')
    try {
      const res = await fetch('/api/admin/bloqueos', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          titulo: blockTitle,
          fecha: blockDate,
          hora: blockHour,
          zona: blockZone,
          mesas: blockZone ? [] : blockTables,
          notas: blockNotes,
        }),
      })
      const body = await res.json().catch(() => ({}))
      if (!res.ok) throw new Error(body.error || 'No se pudo crear el bloqueo.')
      setMsg('Bloqueo de salón registrado.')
      setBlockTitle('')
      setBlockTables([])
      setBlockNotes('')
      await load()
      await onChanged?.()
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'No se pudo crear el bloqueo.')
    } finally {
      setBusy(false)
    }
  }

  async function removeBlock(id: string) {
    if (!confirm('¿Liberar este bloqueo de salón?')) return
    setBusy(true)
    setErr('')
    try {
      const res = await fetch(`/api/admin/bloqueos/${id}`, { method: 'DELETE' })
      if (!res.ok) throw Error('No se pudo eliminar el bloqueo.')
      await load()
      await onChanged?.()
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'Error al eliminar bloqueo.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="admin-stack">
      <div className="section-head">
        <div>
          <h2>Eventos del carrusel público</h2>
          <p className="muted-sub">
            Los eventos publicados se muestran en el carrusel de la página principal
          </p>
        </div>
        <button
          type="button"
          className="btn-gold"
          onClick={() => {
            if (showForm) {
              setShowForm(false)
              resetForm()
            } else {
              resetForm()
              setShowForm(true)
            }
          }}
        >
          {showForm ? 'Cancelar edición' : '+ Nuevo evento'}
        </button>
      </div>

      {msg && <p role="status">{msg}</p>}
      {err && <p role="alert" className="incident-note">{err}</p>}

      {showForm && (
        <form className="panel-card admin-grid-form" onSubmit={saveEvent}>
          <h3 className="full-span">{editingId ? 'Editar evento' : 'Crear evento público'}</h3>
          <label>
            Título del evento
            <input required maxLength={140} value={title} onChange={e => setTitle(e.target.value)} />
          </label>
          <label>
            Fecha (para ordenar y botón Reservar)
            <input type="date" required value={isoDate} onChange={e => setIsoDate(e.target.value)} />
          </label>
          <label>
            Etiqueta de fecha (opcional)
            <input
              placeholder="Ej. Viernes 18 de diciembre de 2026"
              value={dateLabel}
              onChange={e => setDateLabel(e.target.value)}
            />
          </label>
          <label>
            Horario mostrado
            <input
              placeholder="7:30 p. m. – 10:30 p. m."
              value={timeLabel}
              onChange={e => setTimeLabel(e.target.value)}
            />
          </label>
          <label>
            Zona
            <input value={zone} onChange={e => setZone(e.target.value)} />
          </label>
          <label>
            Capacidad / cupo
            <input value={capacity} onChange={e => setCapacity(e.target.value)} />
          </label>
          <label className="full-span">
            Imagen del evento
            <select value={image} onChange={e => setImage(e.target.value)}>
              {galleryImages.map(img => (
                <option key={img.value} value={img.value}>
                  {img.label} ({img.value})
                </option>
              ))}
            </select>
          </label>
          <label className="full-span">
            Descripción corta
            <textarea
              required
              maxLength={400}
              value={description}
              onChange={e => setDescription(e.target.value)}
            />
          </label>
          <label className="full-span">
            Lo que incluye (un punto por línea)
            <textarea
              placeholder={'Entrada de carpaccio\nPlato fuerte a elegir\nCopa de vino'}
              value={detailsText}
              onChange={e => setDetailsText(e.target.value)}
            />
          </label>
          <label className="full-span">
            Recomendación (opcional)
            <input
              placeholder="Sugerimos llegar 15 minutos antes."
              value={recommendation}
              onChange={e => setRecommendation(e.target.value)}
            />
          </label>
          <label className="inline-check full-span">
            <input
              type="checkbox"
              checked={published}
              onChange={e => setPublished(e.target.checked)}
            />
            <span>Publicar inmediatamente en el carrusel público</span>
          </label>
          <div className="full-span admin-inline-row">
            <button type="submit" className="btn-gold" disabled={busy}>
              {busy ? 'Guardando…' : editingId ? 'Guardar cambios' : 'Crear evento'}
            </button>
          </div>
        </form>
      )}

      <div className="modules-list">
        {events.map(ev => (
          <div key={ev.id} className="module-row">
            <div>
              <strong>{ev.content.title}</strong>
              <p className="muted-sub">
                {ev.content.dateLabel} · {ev.content.timeLabel} · {ev.content.zone} · {ev.content.capacity}
              </p>
              <p className="muted-sub">{ev.content.description}</p>
            </div>
            <div className="admin-inline-row">
              <span
                className={
                  ev.published ? 'status-pill status-confirmada' : 'status-pill status-apartado'
                }
              >
                <span className="status-dot" aria-hidden="true" />
                <span>{ev.published ? 'Publicado' : 'Oculto'}</span>
              </span>
              <button
                type="button"
                className="secondary-action"
                disabled={busy}
                onClick={() => startEdit(ev)}
              >
                Editar
              </button>
              <button
                type="button"
                className="link-action"
                disabled={busy}
                onClick={() => void togglePublish(ev)}
              >
                {ev.published ? 'Ocultar' : 'Publicar'}
              </button>
              <button
                type="button"
                className="quiet-danger"
                disabled={busy}
                onClick={() => void deleteEvent(ev.id, ev.content.title)}
              >
                Eliminar
              </button>
            </div>
          </div>
        ))}
        {!events.length && <p className="empty-state">Todavía no hay eventos. Los que publiques aparecen en el carrusel de la página principal</p>}
      </div>

      <div className="section-head">
        <div>
          <h2>Bloquear mesas</h2>
          <p className="muted-sub">
            Aparta mesas o una zona completa en un turno, sin cobro, para un evento privado
          </p>
        </div>
      </div>

      <form className="panel-card admin-grid-form" onSubmit={saveBlock}>
        <label>
          Motivo / nombre del bloqueo
          <input
            required
            maxLength={140}
            placeholder="Ej. Cena privada corporativa"
            value={blockTitle}
            onChange={e => setBlockTitle(e.target.value)}
          />
        </label>
        <label>
          Fecha
          <input
            type="date"
            min={today}
            required
            value={blockDate}
            onChange={e => setBlockDate(e.target.value)}
          />
        </label>
        <label>
          Turno
          <select value={blockHour} onChange={e => setBlockHour(e.target.value)}>
            {(horarios.length ? horarios : ['13:00', '15:00', '17:00', '19:00', '21:00']).map(h => (
              <option key={h} value={h}>
                {formatSlot12(h)}
              </option>
            ))}
          </select>
        </label>
        <label>
          Bloquear zona completa (opcional)
          <select value={blockZone} onChange={e => setBlockZone(e.target.value)}>
            <option value="">Elegir mesas individuales</option>
            {zones.map(z => (
              <option key={z} value={z}>
                Toda la zona: {z}
              </option>
            ))}
          </select>
        </label>
        {!blockZone && (
          <div className="full-span">
            <span className="field-sub-label">Mesas a bloquear</span>
            <div className="zone-pick">
              {Array.from(new Set(mesasDetalle.map(m => m.zona))).map(zona => (
                <div key={zona} className="zone-pick-row">
                  <span>{zona}</span>
                  <div className="table-chips-row">
                    {mesasDetalle
                      .filter(m => m.zona === zona)
                      .map(m => {
                        const picked = blockTables.includes(m.id)
                        return (
                          <button
                            key={m.id}
                            type="button"
                            aria-pressed={picked}
                            aria-label={`Mesa ${m.id}`}
                            className={picked ? 'chip-btn chip-active' : 'chip-btn'}
                            onClick={() =>
                              setBlockTables(prev =>
                                prev.includes(m.id) ? prev.filter(x => x !== m.id) : [...prev, m.id]
                              )
                            }
                          >
                            {m.id}
                          </button>
                        )
                      })}
                  </div>
                </div>
              ))}
            </div>
          </div>
        )}
        <label className="full-span">
          Notas (opcional)
          <input
            maxLength={400}
            placeholder="Detalle operativo para recepción"
            value={blockNotes}
            onChange={e => setBlockNotes(e.target.value)}
          />
        </label>
        <div className="full-span">
          <button type="submit" className="btn-gold" disabled={busy}>
            {busy ? 'Bloqueando…' : 'Crear bloqueo en salón'}
          </button>
        </div>
      </form>

      <div className="modules-list">
        {blocks.map(b => (
          <div key={b.id} className="module-row">
            <div>
              <strong>{b.titulo}</strong>
              <p className="muted-sub">
                {formatDateShort(b.inicio)} · {formatTime12(b.inicio)} · Mesas {b.mesas.join(', ')}
                {b.notas ? ` · ${b.notas}` : ''}
              </p>
            </div>
            <button
              type="button"
              className="danger-action"
              disabled={busy}
              onClick={() => void removeBlock(b.id)}
            >
              Liberar bloqueo
            </button>
          </div>
        ))}
        {!blocks.length && <p className="empty">No hay bloqueos independientes activos.</p>}
      </div>
    </div>
  )
}
