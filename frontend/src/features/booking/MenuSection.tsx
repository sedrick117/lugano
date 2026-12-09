import { useEffect, useState } from 'react'

export type MenuItem = { id: number; categoria: string; nombre: string; descripcion: string; precio: number | null; activo: boolean }

/** Muestra de la carta en la página pública, agrupada por categoría. */
export function MenuSection() {
  const [items, setItems] = useState<MenuItem[]>([])
  const [active, setActive] = useState('')

  useEffect(() => {
    fetch('/api/carta')
      .then(r => (r.ok ? r.json() : { items: [] }))
      .then(d => setItems(d.items || []))
      .catch(() => {})
  }, [])

  const categories = Array.from(new Set(items.map(i => i.categoria)))
  const current = active && categories.includes(active) ? active : categories[0]
  if (!items.length) return null

  return (
    <section id="carta" className="menu-section" aria-labelledby="carta-title">
      <div className="menu-head">
        <div>
          <h2 id="carta-title">La carta</h2>
          <p className="extra-copy">Cocina italiana con toque mexicano, pastas y pizzas de horno de ladrillo. Una muestra de lo que te espera</p>
        </div>
        <div className="menu-tabs" role="tablist" aria-label="Categorías de la carta">
          {categories.map(c => (
            <button key={c} type="button" role="tab" aria-selected={c === current} onClick={() => setActive(c)}>
              {c}
            </button>
          ))}
        </div>
      </div>
      <ul className="menu-list" role="tabpanel" aria-label={current}>
        {items
          .filter(i => i.categoria === current)
          .map(i => (
            <li key={i.id}>
              <div className="menu-line">
                <span className="menu-name">{i.nombre}</span>
                {i.precio ? (
                  <>
                    <span className="menu-dots" aria-hidden="true" />
                    <span className="menu-price">${i.precio}</span>
                  </>
                ) : null}
              </div>
              {i.descripcion && <p>{i.descripcion}</p>}
            </li>
          ))}
      </ul>
      <p className="menu-note">Precios en MXN. La carta completa y la disponibilidad se confirman en el restaurante</p>
    </section>
  )
}
