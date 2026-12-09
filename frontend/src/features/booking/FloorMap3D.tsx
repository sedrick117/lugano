import { useEffect, useMemo, useRef, useState } from 'react'
import type { CSSProperties, PointerEvent as ReactPointerEvent } from 'react'
import './floormap.css'

export type TableShape = 'cuadrada' | 'redonda' | 'larga'
export type FloorTable = {
  id: number
  zona: string
  libre: boolean
  sillas?: number
  forma?: TableShape | string
  x?: number | null
  y?: number | null
}

type Props = {
  tables: FloorTable[]
  suggested: number[]
  /** Mesas elegidas a mano por el cliente; si está vacío se usan las sugeridas. */
  selected?: number[]
  onToggle?: (id: number) => void
  /** En el panel muestra la distribución sin selección. */
  readOnly?: boolean
  /** Zona que se muestra al abrir; si falta, la de las mesas sugeridas. */
  zone?: string
  onZoneChange?: (zone: string) => void
  /** Mesa resaltada (por ejemplo, la que se edita en el panel). */
  highlight?: number
  caption?: string
  /** Panel: muestra libres y reservadas a una hora, y deja tocar cualquier mesa. */
  occupancy?: boolean
}

export const CELL = 124 // tamaño de cada casilla del plano, en px
const PAD = 44 // margen interior del salón
const TABLE_H = 26
const CHAIR = 16
const CHAIR_H = 13
const SEAT_GAP = 36 // separación entre sillas en un mismo lado

export type ZoneKind = 'hall' | 'terrace' | 'private'
export function zoneKind(zona: string): ZoneKind {
  if (/terraza|jard[ií]n|patio/i.test(zona)) return 'terrace'
  if (/privad|reservad|vip/i.test(zona)) return 'private'
  return 'hall'
}

const seatsOf = (t: Pick<FloorTable, "sillas">) => (t.sillas && t.sillas > 0 ? t.sillas : 4)
const shapeOf = (t: Pick<FloorTable, "forma">): TableShape =>
  t.forma === 'redonda' || t.forma === 'larga' ? t.forma : 'cuadrada'

/** Medidas de la cubierta de la mesa según forma y sillas. */
export function tableSize(t: Pick<FloorTable, "sillas" | "forma">) {
  const seats = seatsOf(t)
  const shape = shapeOf(t)
  if (shape === 'larga') {
    const perSide = Math.max(1, Math.ceil((seats - (seats >= 6 ? 2 : 0)) / 2))
    return { w: perSide * SEAT_GAP + 16, d: 52, cells: perSide > 2 ? 2 : 1 }
  }
  if (shape === 'redonda') {
    const size = seats <= 2 ? 44 : seats <= 4 ? 56 : 68
    return { w: size, d: size, cells: 1 }
  }
  const size = seats <= 2 ? 44 : seats <= 4 ? 52 : 64
  return { w: size, d: size, cells: 1 }
}

type Chair = { x: number; y: number }

/** Reparte las sillas alrededor de la mesa: px relativos a la esquina de la cubierta. */
function chairsFor(t: FloorTable, w: number, d: number): Chair[] {
  const seats = seatsOf(t)
  const shape = shapeOf(t)
  const out: Chair[] = []
  const off = 8 // distancia de la silla a la mesa
  if (shape === 'redonda') {
    const r = w / 2 + off + CHAIR / 2
    for (let i = 0; i < seats; i++) {
      const a = (i / seats) * Math.PI * 2 - Math.PI / 2
      out.push({ x: w / 2 + Math.cos(a) * r - CHAIR / 2, y: d / 2 + Math.sin(a) * r - CHAIR / 2 })
    }
    return out
  }
  const sides: Record<'n' | 's' | 'e' | 'w', number> = { n: 0, s: 0, e: 0, w: 0 }
  if (shape === 'larga') {
    let rest = seats
    if (seats >= 6) {
      sides.e = 1
      sides.w = 1
      rest -= 2
    }
    sides.n = Math.ceil(rest / 2)
    sides.s = rest - sides.n
  } else {
    const order: Array<keyof typeof sides> = ['n', 's', 'e', 'w']
    for (let i = 0; i < seats; i++) sides[order[i % 4]]++
  }
  const along = (count: number, len: number) =>
    Array.from({ length: count }, (_, i) => (len / (count + 1)) * (i + 1) - CHAIR / 2)
  along(sides.n, w).forEach(x => out.push({ x, y: -off - CHAIR }))
  along(sides.s, w).forEach(x => out.push({ x, y: d + off }))
  along(sides.w, d).forEach(y => out.push({ x: -off - CHAIR, y }))
  along(sides.e, d).forEach(y => out.push({ x: w + off, y }))
  return out
}

type Placed = FloorTable & { px: number; py: number; w: number; d: number }

/** Coloca las mesas de una zona en su casilla; las que no tienen posición se acomodan solas. */
export function placeZone(tables: FloorTable[]) {
  const taken = new Set<string>()
  const placed: Placed[] = []
  const sorted = tables.slice().sort((a, b) => a.id - b.id)
  const mark = (x: number, y: number, cells: number) => {
    for (let i = 0; i < cells; i++) taken.add(`${x + i},${y}`)
  }
  const fixed = sorted.filter(t => t.x != null && t.y != null)
  const loose = sorted.filter(t => t.x == null || t.y == null)
  const put = (t: FloorTable, x: number, y: number) => {
    const s = tableSize(t)
    mark(x, y, s.cells)
    const slotW = s.cells * CELL
    placed.push({ ...t, x, y, w: s.w, d: s.d, px: PAD + x * CELL + (slotW - s.w) / 2 - (CELL - 64) / 2, py: PAD + y * CELL + (64 - s.d) / 2 })
  }
  fixed.forEach(t => put(t, t.x!, t.y!))
  loose.forEach(t => {
    const cells = tableSize(t).cells
    for (let i = 0; i < 48; i++) {
      const x = i % 4
      const y = Math.floor(i / 4)
      const free = Array.from({ length: cells }, (_, k) => !taken.has(`${x + k},${y}`)).every(Boolean)
      if (free && x + cells <= 8) {
        put(t, x, y)
        return
      }
    }
  })
  const cols = Math.max(2, ...placed.map(p => p.x! + tableSize(p).cells))
  const rows = Math.max(1, ...placed.map(p => p.y! + 1))
  return { placed, width: PAD * 2 + cols * CELL - (CELL - 64), height: PAD * 2 + rows * CELL - (CELL - 64) }
}

/** Caja 3D: cara superior y cuatro costados, de w × d con altura h. */
function Box({ w, d, h, className, style }: { w: number; d: number; h: number; className: string; style?: CSSProperties }) {
  const vars = { '--w': `${w}px`, '--d': `${d}px`, '--h': `${h}px`, ...style } as CSSProperties
  return (
    <div className={`box ${className}`} style={vars} aria-hidden="true">
      <i className="face top" />
      <i className="face front" />
      <i className="face back" />
      <i className="face left" />
      <i className="face right" />
    </div>
  )
}

function TableModel({ t }: { t: Placed }) {
  const shape = shapeOf(t)
  return (
    <>
      {chairsFor(t, t.w, t.d).map((c, i) => (
        <Box key={i} w={CHAIR} d={CHAIR} h={CHAIR_H} className="chair-box" style={{ left: c.x, top: c.y }} />
      ))}
      {shape === 'redonda' ? (
        <div className="round-table" style={{ width: t.w, height: t.d }} aria-hidden="true">
          <Box w={14} d={14} h={TABLE_H} className="leg-box" style={{ left: t.w / 2 - 7, top: t.d / 2 - 7 }} />
          <i className="disc rim" />
          <i className="disc top-disc" />
        </div>
      ) : (
        <Box w={t.w} d={t.d} h={TABLE_H} className="table-box" />
      )}
    </>
  )
}

function RoomShell({ kind, label }: { kind: ZoneKind; label: string }) {
  return (
    <>
      <i className="room-floor" aria-hidden="true" />
      {kind === 'hall' && (
        <>
          <i className="wall wall-back" aria-hidden="true">
            <span className="window" />
            <span className="window" />
            <span className="window" />
          </i>
          <i className="wall wall-left" aria-hidden="true" />
          <span className="entry" aria-hidden="true">Entrada</span>
        </>
      )}
      {kind === 'private' && (
        <>
          <i className="wall wall-back" aria-hidden="true">
            <span className="sconce" />
            <span className="sconce" />
          </i>
          <i className="wall wall-left" aria-hidden="true" />
          <i className="wall wall-right" aria-hidden="true" />
          <span className="entry" aria-hidden="true">Puerta · {label}</span>
        </>
      )}
      {kind === 'terrace' && (
        <>
          <i className="rail rail-back" aria-hidden="true" />
          <i className="rail rail-left" aria-hidden="true" />
          <i className="rail rail-right" aria-hidden="true" />
          <Box w={26} d={26} h={22} className="planter" style={{ left: 8, top: 8 }} />
          <Box w={26} d={26} h={22} className="planter planter-tr" />
          <span className="entry" aria-hidden="true">Acceso desde el salón</span>
        </>
      )}
    </>
  )
}

export function FloorMap3D({ tables, suggested, selected, onToggle, readOnly, zone, onZoneChange, highlight, caption, occupancy }: Props) {
  const zones = useMemo(() => {
    const list: string[] = []
    for (const t of tables) if (!list.includes(t.zona)) list.push(t.zona)
    return list
  }, [tables])
  const chosen = selected && selected.length ? selected : suggested
  const chosenSet = new Set(chosen)
  const recommended = tables.find(t => suggested.includes(t.id))?.zona
  const chosenZone = tables.find(t => chosenSet.has(t.id))?.zona
  const [active, setActive] = useState(zone || chosenZone || zones[0] || '')
  useEffect(() => {
    if (zone) setActive(zone)
  }, [zone])
  useEffect(() => {
    if (!zone && chosenZone) setActive(chosenZone)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [chosenZone])
  const current = zones.includes(active) ? active : zones[0] || ''
  const kind = zoneKind(current)
  const { placed, width, height } = useMemo(() => placeZone(tables.filter(t => t.zona === current)), [tables, current])

  const wrapRef = useRef<HTMLDivElement>(null)
  const [scale, setScale] = useState(1)
  const [spin, setSpin] = useState(-24)
  const [flat, setFlat] = useState(false)
  const drag = useRef<{ x: number; spin: number; moved: boolean } | null>(null)

  useEffect(() => {
    const el = wrapRef.current
    if (!el) return
    const fit = () => {
      const diag = Math.hypot(width, height)
      setScale(Math.min(1.3, (el.clientWidth - 32) / (diag * 0.95), (el.clientHeight - 24) / (height * 0.95)))
    }
    fit()
    const ro = new ResizeObserver(fit)
    ro.observe(el)
    return () => ro.disconnect()
  }, [width, height])

  function pick(z: string) {
    setActive(z)
    onZoneChange?.(z)
  }

  function onPointerDown(e: ReactPointerEvent) {
    drag.current = { x: e.clientX, spin, moved: false }
  }
  function onPointerMove(e: ReactPointerEvent) {
    if (!drag.current) return
    const dx = e.clientX - drag.current.x
    if (Math.abs(dx) > 4) {
      drag.current.moved = true
      ;(e.currentTarget as HTMLElement).setPointerCapture?.(e.pointerId)
    }
    if (drag.current.moved) setSpin(drag.current.spin + dx * 0.35)
  }
  function onPointerUp() {
    setTimeout(() => (drag.current = null), 0)
  }

  const stageStyle = {
    width: `${width}px`,
    height: `${height}px`,
    '--tilt': flat ? '0deg' : '54deg',
    '--spin': `${flat ? 0 : spin}deg`,
    '--scale': String(scale),
  } as CSSProperties

  const zoneStats = (z: string) => {
    const list = tables.filter(t => t.zona === z)
    return { free: list.filter(t => t.libre).length, seats: list.reduce((s, t) => s + seatsOf(t), 0) }
  }

  return (
    <figure className="floor3d">
      {zones.length > 1 && (
        <div className="zone-tabs" role="tablist" aria-label="Zonas del restaurante">
          {zones.map(z => {
            const st = zoneStats(z)
            return (
              <button key={z} type="button" role="tab" aria-selected={z === current} onClick={() => pick(z)}>
                <span className="zone-name">
                  {z}
                  {!readOnly && z === recommended && <em className="zone-badge">Recomendado</em>}
                </span>
                <small>{readOnly && !occupancy ? `${st.seats} lugares` : `${st.free} ${st.free === 1 ? 'mesa libre' : 'mesas libres'}`}</small>
              </button>
            )
          })}
        </div>
      )}
      <div
        ref={wrapRef}
        className={`floor3d-view kind-${kind}${flat ? ' is-flat' : ''}`}
        onPointerDown={onPointerDown}
        onPointerMove={onPointerMove}
        onPointerUp={onPointerUp}
        onPointerLeave={onPointerUp}
      >
        <div className="floor3d-stage" style={stageStyle}>
          <div className={`room kind-${kind}`} style={{ width, height }}>
            <RoomShell kind={kind} label={current} />
            {placed.map(t => {
              const isChosen = chosenSet.has(t.id) && !readOnly
              const state = !t.libre ? 'busy' : isChosen ? 'chosen' : 'free'
              const seats = seatsOf(t)
              const label = `Mesa ${t.id}, ${seats} sillas, ${t.zona}: ${!t.libre ? (occupancy ? 'reservada' : 'ocupada') : isChosen ? 'elegida para tu grupo' : 'libre'}`
              return (
                <button
                  key={t.id}
                  type="button"
                  className={`table3d is-${state}${highlight === t.id ? ' is-highlight' : ''} shape-${shapeOf(t)}`}
                  style={{ left: t.px, top: t.py, width: t.w, height: t.d }}
                  aria-pressed={readOnly ? undefined : isChosen}
                  aria-label={label}
                  title={label}
                  disabled={!onToggle || (!readOnly && !occupancy && !t.libre)}
                  onClick={() => {
                    if (drag.current?.moved) return
                    onToggle?.(t.id)
                  }}
                >
                  <TableModel t={t} />
                  <span className="table-num">
                    {t.id}
                    <small>{seats}p</small>
                  </span>
                </button>
              )
            })}
          </div>
        </div>
        <div className="floor3d-tools">
          {!flat && (
            <button type="button" onClick={() => setSpin(s => s - 45)} aria-label="Girar el salón">
              <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                <path d="M21 12a9 9 0 1 1-3-6.7L21 8" />
                <path d="M21 3v5h-5" />
              </svg>
              Girar
            </button>
          )}
          <button type="button" onClick={() => setFlat(f => !f)} aria-pressed={flat}>
            {flat ? '3D' : 'Plano'}
          </button>
        </div>
      </div>
      <figcaption className="floor3d-bar">
        <ul className="floor3d-legend">
          {!readOnly && (
            <li>
              <i className="sw sw-chosen" /> {selected && selected.length ? 'Tu elección' : 'Sugerida'}
            </li>
          )}
          <li>
            <i className="sw sw-free" /> Libre
          </li>
          {(!readOnly || occupancy) && (
            <li>
              <i className="sw sw-busy" /> {occupancy ? 'Reservada' : 'Ocupada'}
            </li>
          )}
          <li className="legend-note">Arrastra para girar</li>
        </ul>
      </figcaption>
      {caption && <p className="floor3d-caption">{caption}</p>}
    </figure>
  )
}
