import { useMemo, useState } from 'react'
import { addMonthsIso, dayKey, formatSlot12, formatTime12 } from '../../shared/format'
import { FloorMap3D } from '../booking/FloorMap3D'
import type { FloorTable, TableShape } from '../booking/FloorMap3D'
import { formatOccasion } from '../booking/occasions'
import { DateSelector } from './DateSelector'
import { StatusBadge } from './ReservationRow'
import type { Reservation, TableBlock, TableDetail } from './types'

const inactive = new Set(['vencido', 'rechazada', 'cancelada'])

function hhmm(iso: string) {
  return new Intl.DateTimeFormat('en-GB', {
    timeZone: 'America/Mexico_City',
    hour: '2-digit',
    minute: '2-digit',
    hourCycle: 'h23',
  }).format(new Date(iso))
}

export function FloorGrid({
  reservas,
  tables,
  mesasDetalle = [],
  bloqueos = [],
  serviceHours,
  nowDay,
  nowIso,
  reservedCounts,
}: {
  reservas: Reservation[]
  tables: number[]
  mesasDetalle?: TableDetail[]
  bloqueos?: TableBlock[]
  serviceHours: string[]
  nowDay: string
  nowIso: string
  reservedCounts: Record<string, number>
}) {
  const hours = serviceHours.length ? serviceHours : ['13:00', '15:00', '17:00', '19:00', '21:00']
  const nowHour = hhmm(nowIso)
  const [day, setDay] = useState(nowDay)
  const [hour, setHour] = useState(() => [...hours].reverse().find(h => h <= nowHour) || hours[0])
  const [picked, setPicked] = useState<number>()
  const [zone, setZone] = useState<string>()

  const tableList: TableDetail[] = mesasDetalle.length
    ? mesasDetalle
    : (tables.length ? tables : [1, 2, 3, 4, 5, 6]).map(id => ({ id, zona: 'Salón principal' }))
  const totalSeats = tableList.reduce((n, t) => n + (t.sillas || 4), 0)

  const dayRes = useMemo(
    () =>
      reservas
        .filter(r => dayKey(r.inicio) === day && !inactive.has(r.estado))
        .sort((a, b) => a.inicio.localeCompare(b.inicio)),
    [reservas, day]
  )
  const dayBlocks = bloqueos.filter(b => dayKey(b.inicio) === day)

  const atHour = dayRes.filter(r => hhmm(r.inicio) === hour)
  const blocksAtHour = dayBlocks.filter(b => hhmm(b.inicio) === hour)
  const busy = new Set([...atHour.flatMap(r => r.mesas), ...blocksAtHour.flatMap(b => b.mesas)])

  const floor: FloorTable[] = tableList.map(t => ({
    id: t.id,
    zona: t.zona,
    libre: !busy.has(t.id),
    sillas: t.sillas,
    forma: t.forma as TableShape | undefined,
    x: t.x,
    y: t.y,
  }))

  const guestsAtHour = atHour.reduce((n, r) => n + r.personas, 0)
  const seatedAtHour = atHour.filter(r => r.llegada).length
  const countAt = (h: string) => {
    const ids = new Set([
      ...dayRes.filter(r => hhmm(r.inicio) === h).flatMap(r => r.mesas),
      ...dayBlocks.filter(b => hhmm(b.inicio) === h).flatMap(b => b.mesas),
    ])
    return ids.size
  }

  const pickedTable = tableList.find(t => t.id === picked)
  const pickedRes = picked ? dayRes.filter(r => r.mesas.includes(picked)) : []
  const pickedBlocks = picked ? dayBlocks.filter(b => b.mesas.includes(picked)) : []
  const pickedFree = picked
    ? hours.filter(
        h => !pickedRes.some(r => hhmm(r.inicio) === h) && !pickedBlocks.some(b => hhmm(b.inicio) === h)
      )
    : []

  return (
    <>
      <div className="section-head">
        <div>
          <h2>Ocupación por hora</h2>
          <p className="muted-sub">
            {tableList.length} mesas · {totalSeats} lugares en total
          </p>
        </div>
        <DateSelector
          value={day}
          today={nowDay}
          maxDate={addMonthsIso(nowDay, 12)}
          reservedCounts={reservedCounts}
          onChange={d => {
            setDay(d)
            setPicked(undefined)
          }}
          label="Fecha del salón"
        />
      </div>

      <div className="hour-strip" role="group" aria-label="Hora del servicio">
        {hours.map(h => {
          const n = countAt(h)
          return (
            <button key={h} type="button" aria-pressed={h === hour} onClick={() => setHour(h)}>
              <span>{formatSlot12(h)}</span>
              <small>
                {n} de {tableList.length} mesas
              </small>
            </button>
          )
        })}
      </div>

      <div className="salon-grid">
        <div className="salon-map">
          <FloorMap3D
            tables={floor}
            suggested={[]}
            readOnly
            occupancy
            zone={zone}
            onZoneChange={setZone}
            highlight={picked}
            onToggle={id => setPicked(prev => (prev === id ? undefined : id))}
          />
          <p className="muted-sub">
            {formatSlot12(hour)}: {busy.size} {busy.size === 1 ? 'mesa reservada' : 'mesas reservadas'} ·{' '}
            {guestsAtHour} comensales · {seatedAtHour} ya entraron. Toca una mesa para ver su día.
          </p>
        </div>

        <aside className="salon-side panel-card">
          {pickedTable ? (
            <>
              <div className="salon-side-head">
                <span className="table-chip table-chip-lg">{pickedTable.id}</span>
                <div>
                  <strong>Mesa {pickedTable.id}</strong>
                  <p className="muted-sub">
                    {pickedTable.zona} · {pickedTable.sillas || 4} sillas
                  </p>
                </div>
              </div>
              <ul className="salon-day">
                {pickedBlocks.map(b => (
                  <li key={'b' + b.id}>
                    <time>{formatTime12(b.inicio)}</time>
                    <span>
                      <b>Bloqueo</b>
                      <small>{b.titulo}</small>
                    </span>
                  </li>
                ))}
                {pickedRes.map(r => {
                  const occ = formatOccasion(r.ocasion)
                  return (
                    <li key={r.folio}>
                      <time>{formatTime12(r.inicio)}</time>
                      <span>
                        <b>{r.nombre}</b>
                        <small>
                          {r.personas} personas{occ ? ' · ' + occ : ''}
                          {r.llegada ? ' · Entró ' + formatTime12(r.llegada) : ''}
                        </small>
                      </span>
                      <StatusBadge estado={r.estado} />
                    </li>
                  )
                })}
                {!pickedRes.length && !pickedBlocks.length && (
                  <li className="salon-empty">Sin reservaciones este día</li>
                )}
              </ul>
              <div>
                <p className="muted-sub">Horarios libres</p>
                <div className="slot-chips">
                  {pickedFree.length ? (
                    pickedFree.map(h => (
                      <span key={h} className="slot-chip">
                        {formatSlot12(h)}
                      </span>
                    ))
                  ) : (
                    <span className="muted-sub">Ninguno</span>
                  )}
                </div>
              </div>
            </>
          ) : (
            <>
              <strong>Reservas a las {formatSlot12(hour)}</strong>
              <ul className="salon-day">
                {blocksAtHour.map(b => (
                  <li key={'b' + b.id}>
                    <span className="table-chips">
                      {b.mesas.map(id => (
                        <span key={id} className="table-chip">
                          {id}
                        </span>
                      ))}
                    </span>
                    <span>
                      <b>Bloqueo</b>
                      <small>{b.titulo}</small>
                    </span>
                  </li>
                ))}
                {atHour.map(r => (
                  <li key={r.folio}>
                    <span className="table-chips">
                      {r.mesas.map(id => (
                        <span key={id} className="table-chip">
                          {id}
                        </span>
                      ))}
                    </span>
                    <span>
                      <b>{r.nombre}</b>
                      <small>
                        {r.personas} personas{r.llegada ? ' · Entró ' + formatTime12(r.llegada) : ''}
                      </small>
                    </span>
                    <StatusBadge estado={r.estado} />
                  </li>
                ))}
                {!atHour.length && !blocksAtHour.length && (
                  <li className="salon-empty">Todas las mesas están libres a esta hora</li>
                )}
              </ul>
            </>
          )}
        </aside>
      </div>
    </>
  )
}
