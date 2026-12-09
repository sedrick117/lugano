import { useEffect, useState } from 'react'
import type { MenuItem } from '../booking/MenuSection'

type Row = Omit<MenuItem, 'id' | 'precio'> & { key: number; precio: string }
let seq = 0

const snapshot = (rows: Row[]) =>
  JSON.stringify(rows.map(({ categoria, nombre, descripcion, precio, activo }) => [categoria, nombre, descripcion, precio, activo]))

/** Edición de la carta que se muestra en la página de reservaciones. */
export function MenuAdmin() {
  const [rows, setRows] = useState<Row[]>([])
  const [saved, setSaved] = useState('[]')
  const [busy, setBusy] = useState(false)
  const [msg, setMsg] = useState('')
  const [err, setErr] = useState('')

  useEffect(() => {
    fetch('/api/admin/carta', { cache: 'no-store' })
      .then(r => r.json())
      .then(d => {
        const list: Row[] = (d.items || []).map((i: MenuItem) => ({
          ...i,
          key: ++seq,
          precio: i.precio ? String(i.precio) : '',
        }))
        setRows(list)
        setSaved(snapshot(list))
      })
      .catch(() => setErr('No se pudo cargar la carta'))
  }, [])

  const dirty = snapshot(rows) !== saved
  const update = (key: number, patch: Partial<Row>) =>
    setRows(list => list.map(r => (r.key === key ? { ...r, ...patch } : r)))
  const groups: { categoria: string; items: Row[] }[] = []
  for (const r of rows) {
    const last = groups[groups.length - 1]
    if (last && last.categoria === r.categoria) last.items.push(r)
    else groups.push({ categoria: r.categoria, items: [r] })
  }
  const renameGroup = (from: string, to: string) =>
    setRows(list => list.map(r => (r.categoria === from ? { ...r, categoria: to } : r)))
  const addTo = (categoria: string) =>
    setRows(list => {
      let at = -1
      list.forEach((x, i) => {
        if (x.categoria === categoria) at = i
      })
      const row = { key: ++seq, categoria, nombre: '', descripcion: '', precio: '', activo: true }
      return at < 0 ? [...list, row] : [...list.slice(0, at + 1), row, ...list.slice(at + 1)]
    })

  async function save() {
    setBusy(true)
    setErr('')
    setMsg('')
    try {
      const clean = rows.filter(r => r.nombre.trim())
      const res = await fetch('/api/admin/carta', {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          items: clean.map(r => ({
            categoria: r.categoria.trim() || 'Otros',
            nombre: r.nombre,
            descripcion: r.descripcion,
            precio: r.precio.trim() ? Number(r.precio) : null,
            activo: r.activo,
          })),
        }),
      })
      const body = await res.json().catch(() => ({}))
      if (!res.ok) throw new Error(body.error || 'No se pudo guardar')
      setRows(clean)
      setSaved(snapshot(clean))
      setMsg('Carta publicada en la página de reservaciones')
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'No se pudo guardar')
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="menu-admin">
      <div className="section-head">
        <div>
          <h2>
            {rows.length} platillos en {groups.length} categorías
          </h2>
          <p className="muted-sub">Lo que ven los clientes en «La carta». Sin precio, el platillo se muestra sin precio</p>
        </div>
        <a className="secondary-action as-link" href="/#carta" target="_blank" rel="noreferrer">
          Ver en el sitio
        </a>
      </div>
      {err && <p role="alert">{err}</p>}
      {msg && !dirty && (
        <p className="ok-note" role="status">
          {msg}
        </p>
      )}

      <div className="menu-groups">
        {groups.map((g, gi) => (
          <section key={gi} className="menu-group panel-card">
            <input
              className="menu-group-name"
              aria-label="Nombre de la categoría"
              placeholder="Nombre de la categoría"
              value={g.categoria}
              onChange={e => renameGroup(g.categoria, e.target.value)}
            />
            <div className="menu-head" aria-hidden="true">
              <span>Platillo</span>
              <span>Descripción</span>
              <span className="num">Precio</span>
              <span>En la carta</span>
              <span />
            </div>
            {g.items.map(r => (
              <div key={r.key} className={`menu-admin-row${r.activo ? '' : ' is-off'}`}>
                <input aria-label="Platillo" placeholder="Platillo" value={r.nombre} onChange={e => update(r.key, { nombre: e.target.value })} />
                <input aria-label="Descripción" placeholder="Descripción breve" value={r.descripcion} onChange={e => update(r.key, { descripcion: e.target.value })} />
                <label className="price-field">
                  <span aria-hidden="true">$</span>
                  <input aria-label="Precio en MXN" inputMode="numeric" placeholder="—" value={r.precio} onChange={e => update(r.key, { precio: e.target.value.replace(/\D/g, '') })} />
                </label>
                <label className="switch">
                  <input type="checkbox" role="switch" checked={r.activo} onChange={e => update(r.key, { activo: e.target.checked })} />
                  <span>{r.activo ? 'Visible' : 'Oculto'}</span>
                </label>
                <button
                  type="button"
                  className="icon-btn"
                  aria-label={`Quitar ${r.nombre || 'platillo'}`}
                  title="Quitar"
                  onClick={() => setRows(list => list.filter(x => x.key !== r.key))}
                >
                  <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" aria-hidden="true">
                    <path d="M6 6l12 12M18 6 6 18" />
                  </svg>
                </button>
              </div>
            ))}
            <button type="button" className="link-action" onClick={() => addTo(g.categoria)}>
              Agregar platillo
            </button>
          </section>
        ))}
      </div>
      <button
        type="button"
        className="secondary-action"
        onClick={() => setRows(list => [...list, { key: ++seq, categoria: '', nombre: '', descripcion: '', precio: '', activo: true }])}
      >
        Nueva categoría
      </button>

      {dirty && (
        <div className="save-bar" role="region" aria-label="Cambios sin guardar">
          <span>Tienes cambios sin guardar</span>
          <button type="button" className="btn-gold" onClick={save} disabled={busy}>
            {busy ? 'Guardando…' : 'Guardar carta'}
          </button>
        </div>
      )}
    </div>
  )
}
