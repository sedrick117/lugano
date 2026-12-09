import { useCallback, useEffect, useMemo, useState } from 'react'
import { FloorMap3D, placeZone, tableSize, zoneKind, type FloorTable, type TableShape } from '../booking/FloorMap3D'

type Mesa = { id: number; zona: string; sillas: number; forma: TableShape; x: number | null; y: number | null }

const COLS = 8
const ROWS = 6
const shapes: { value: TableShape; label: string }[] = [
  { value: 'cuadrada', label: 'Cuadrada' },
  { value: 'redonda', label: 'Redonda' },
  { value: 'larga', label: 'Larga' },
]
const kindLabel = { hall: 'Salón con ventanales', terrace: 'Terraza al aire libre', private: 'Salón privado' }

async function call<T>(url: string, method = 'GET', body?: unknown): Promise<T> {
  const res = await fetch(url, {
    method,
    cache: 'no-store',
    headers: body ? { 'Content-Type': 'application/json' } : undefined,
    body: body ? JSON.stringify(body) : undefined,
  })
  const data = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error(data.error || 'No se pudo completar la operación')
  return data as T
}

/** Editor del plano: zonas, mesas, sillas, forma y posición, con vista 3D en vivo. */
export function FloorAdmin() {
  const [mesas, setMesas] = useState<Mesa[]>([])
  const [zone, setZone] = useState('')
  const [selected, setSelected] = useState<number>()
  const [draft, setDraft] = useState<Mesa>()
  const [isNew, setIsNew] = useState(false)
  const [newZone, setNewZone] = useState('')
  const [busy, setBusy] = useState(false)
  const [msg, setMsg] = useState('')
  const [err, setErr] = useState('')

  const load = useCallback(async () => {
    try {
      const d = await call<{ mesas: Mesa[] }>('/api/admin/configuracion')
      setMesas(d.mesas)
      setZone(z => z || d.mesas[0]?.zona || '')
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'No se pudo cargar el plano')
    }
  }, [])
  useEffect(() => {
    void load()
  }, [load])

  const zones = useMemo(() => Array.from(new Set(mesas.map(m => m.zona))), [mesas])

  // La vista 3D muestra los cambios sin guardar.
  const preview: FloorTable[] = useMemo(() => {
    const list = mesas.filter(m => m.id !== draft?.id).concat(draft ? [draft] : [])
    return list.map(m => ({ ...m, libre: true }))
  }, [mesas, draft])

  const inZone = preview.filter(t => t.zona === zone)
  const { placed } = useMemo(() => placeZone(inZone), [inZone])
  const occupied = new Map<string, number>()
  for (const p of placed) {
    const cells = tableSize(p).cells
    for (let i = 0; i < cells; i++) occupied.set(`${(p.x ?? 0) + i},${p.y ?? 0}`, p.id)
  }

  function select(id: number) {
    const m = mesas.find(x => x.id === id)
    if (!m) return
    setSelected(id)
    setIsNew(false)
    // Fija la posición actual para que el editor la muestre.
    const pos = placed.find(p => p.id === id)
    setDraft({ ...m, x: m.x ?? pos?.x ?? 0, y: m.y ?? pos?.y ?? 0 })
    setMsg('')
    setErr('')
  }

  function firstFreeCell(cells: number) {
    for (let y = 0; y < ROWS; y++)
      for (let x = 0; x + cells <= COLS; x++)
        if (Array.from({ length: cells }, (_, k) => !occupied.has(`${x + k},${y}`)).every(Boolean)) return { x, y }
    return { x: 0, y: 0 }
  }

  function addTable(targetZone = zone) {
    const id = Math.max(0, ...mesas.map(m => m.id)) + 1
    const pos = targetZone === zone ? firstFreeCell(1) : { x: 0, y: 0 }
    setZone(targetZone)
    setSelected(id)
    setIsNew(true)
    setDraft({ id, zona: targetZone, sillas: 4, forma: 'cuadrada', ...pos })
    setMsg('')
  }

  function update(patch: Partial<Mesa>) {
    setDraft(d => (d ? { ...d, ...patch } : d))
  }

  function moveTo(x: number, y: number) {
    if (!draft) return
    const cells = tableSize(draft).cells
    const clampedX = Math.min(x, COLS - cells)
    const hit = Array.from({ length: cells }, (_, k) => occupied.get(`${clampedX + k},${y}`)).find(id => id && id !== draft.id)
    if (hit) {
      setErr(`Ese lugar lo ocupa la mesa ${hit}`)
      return
    }
    setErr('')
    update({ x: clampedX, y })
  }

  async function save() {
    if (!draft) return
    setBusy(true)
    setErr('')
    try {
      const body = { ...draft, zona: draft.zona.trim() }
      if (isNew) await call('/api/admin/mesas', 'POST', body)
      else await call(`/api/admin/mesas/${draft.id}`, 'PUT', body)
      setMsg(`Mesa ${draft.id} guardada. El mapa de reservaciones ya la muestra así`)
      setZone(body.zona)
      setIsNew(false)
      setDraft(undefined)
      setSelected(undefined)
      await load()
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'No se pudo guardar')
    } finally {
      setBusy(false)
    }
  }

  async function remove() {
    if (!draft) return
    if (isNew) {
      setDraft(undefined)
      setSelected(undefined)
      setIsNew(false)
      return
    }
    if (!confirm(`¿Eliminar la mesa ${draft.id}? Solo se puede si no tiene reservaciones vigentes.`)) return
    setBusy(true)
    setErr('')
    try {
      await call(`/api/admin/mesas/${draft.id}`, 'DELETE')
      setMsg(`Mesa ${draft.id} eliminada`)
      setDraft(undefined)
      setSelected(undefined)
      await load()
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'No se pudo eliminar')
    } finally {
      setBusy(false)
    }
  }

  const zoneSeats = inZone.reduce((s, t) => s + (t.sillas || 4), 0)
  const totalSeats = preview.reduce((s, t) => s + (t.sillas || 4), 0)

  return (
    <div className="floor-admin">
      <div className="section-head">
        <div>
          <h2>Plano del salón</h2>
          <p className="muted-sub">
            {mesas.length} mesas · {totalSeats} lugares en {zones.length} {zones.length === 1 ? 'zona' : 'zonas'}. Toca una mesa para
            editarla; los cambios se ven al momento en el mapa de reservaciones
          </p>
        </div>
      </div>
      {err && <p role="alert">{err}</p>}
      {msg && (
        <p className="ok-note" role="status">
          {msg}
        </p>
      )}

      <div className="floor-admin-grid">
        <div className="floor-admin-map">
          <FloorMap3D
            tables={preview}
            suggested={[]}
            readOnly
            zone={zone}
            onZoneChange={z => {
              setZone(z)
              if (draft && draft.zona !== z) {
                setDraft(undefined)
                setSelected(undefined)
              }
            }}
            onToggle={select}
            highlight={selected}
          />
          <div className="zone-summary">
            <span>
              <strong>{zone}</strong> · {kindLabel[zoneKind(zone)]} · {inZone.length} mesas · {zoneSeats} lugares
            </span>
            <button type="button" className="btn-gold-sm" onClick={() => addTable()}>
              Agregar mesa aquí
            </button>
          </div>
          <form
            className="new-zone"
            onSubmit={e => {
              e.preventDefault()
              const z = newZone.trim()
              if (!z) return
              setNewZone('')
              addTable(z)
            }}
          >
            <label>
              Nueva zona
              <input placeholder="Ej. Terraza norte, Privado Vinos" maxLength={60} value={newZone} onChange={e => setNewZone(e.target.value)} />
            </label>
            <button type="submit" className="secondary-action" disabled={!newZone.trim()}>
              Crear con una mesa
            </button>
          </form>
          <p className="muted-sub">
            Un nombre con «Terraza» se dibuja al aire libre y uno con «Privado» como salón cerrado.
          </p>
        </div>

        <aside className="admin-card table-editor" aria-label="Editar mesa">
          {!draft ? (
            <div className="editor-empty">
              <h3>Elige una mesa</h3>
              <p className="muted-sub">Toca una mesa en el mapa o agrega una nueva para cambiar sus sillas, forma y lugar.</p>
            </div>
          ) : (
            <>
              <h3>
                {isNew ? 'Nueva mesa' : 'Mesa'} {draft.id}
              </h3>
              <label>
                Zona
                <select value={draft.zona} onChange={e => update({ zona: e.target.value })}>
                  {Array.from(new Set([...zones, draft.zona])).map(z => (
                    <option key={z} value={z}>
                      {z}
                    </option>
                  ))}
                </select>
              </label>

              <div className="editor-field">
                <span>Sillas</span>
                <div className="stepper">
                  <button type="button" aria-label="Quitar una silla" disabled={draft.sillas <= 1} onClick={() => update({ sillas: draft.sillas - 1 })}>
                    −
                  </button>
                  <output aria-live="polite">{draft.sillas}</output>
                  <button type="button" aria-label="Agregar una silla" disabled={draft.sillas >= 12} onClick={() => update({ sillas: draft.sillas + 1 })}>
                    +
                  </button>
                </div>
              </div>

              <div className="editor-field">
                <span>Forma</span>
                <div className="choice-seg" role="radiogroup" aria-label="Forma de la mesa">
                  {shapes.map(s => (
                    <button
                      key={s.value}
                      type="button"
                      role="radio"
                      aria-checked={draft.forma === s.value}
                      onClick={() => update({ forma: s.value })}
                    >
                      {s.label}
                    </button>
                  ))}
                </div>
              </div>

              <div className="editor-field">
                <span>Lugar en el plano · toca una casilla</span>
                <div className="pos-grid" style={{ gridTemplateColumns: `repeat(${COLS}, 1fr)` }}>
                  {Array.from({ length: ROWS * COLS }, (_, i) => {
                    const x = i % COLS
                    const y = Math.floor(i / COLS)
                    const who = occupied.get(`${x},${y}`)
                    const mine = who === draft.id
                    return (
                      <button
                        key={i}
                        type="button"
                        className={mine ? 'is-mine' : who ? 'is-taken' : ''}
                        aria-label={who ? `Casilla ocupada por la mesa ${who}` : `Mover a columna ${x + 1}, fila ${y + 1}`}
                        onClick={() => (who && !mine ? select(who) : moveTo(x, y))}
                      >
                        {who ?? ''}
                      </button>
                    )
                  })}
                </div>
              </div>

              <div className="editor-actions">
                <button type="button" className="btn-gold" disabled={busy || !draft.zona.trim()} onClick={save}>
                  {busy ? 'Guardando' : isNew ? 'Agregar mesa' : 'Guardar cambios'}
                </button>
                <button
                  type="button"
                  className="secondary-action"
                  onClick={() => {
                    setDraft(undefined)
                    setSelected(undefined)
                    setIsNew(false)
                  }}
                >
                  Cancelar
                </button>
                <button type="button" className="danger-action" disabled={busy || (!isNew && mesas.length <= 1)} onClick={remove}>
                  {isNew ? 'Descartar' : 'Eliminar mesa'}
                </button>
              </div>
            </>
          )}
        </aside>
      </div>
    </div>
  )
}
