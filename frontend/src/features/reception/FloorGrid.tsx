import { useState } from 'react'
import { addMonthsIso, dayKey, formatSlot12, formatTime12 } from '../../shared/format'
import { formatOccasion } from '../booking/occasions'
import { DateSelector } from './DateSelector'
import type { Reservation, TableBlock, TableDetail } from './types'

export function FloorGrid({
  reservas,
  tables,
  mesasDetalle = [],
  bloqueos = [],
  serviceHours,
  nowDay,
  reservedCounts,
}: {
  reservas: Reservation[]
  tables: number[]
  mesasDetalle?: TableDetail[]
  bloqueos?: TableBlock[]
  serviceHours: string[]
  nowDay: string
  reservedCounts: Record<string, number>
}) {
  const [day, setDay] = useState(nowDay)
  const tableList: TableDetail[] = mesasDetalle.length
    ? mesasDetalle
    : (tables.length ? tables : [1, 2, 3, 4, 5, 6]).map(id => ({ id, zona: 'Salón principal' }))
  const activeHours = serviceHours.length
    ? serviceHours
    : ['13:00', '15:00', '17:00', '19:00', '21:00']
  const dayRes = reservas.filter(r => dayKey(r.inicio) === day)
  const dayBlocks = bloqueos.filter(b => dayKey(b.inicio) === day)
  const maxDate = addMonthsIso(nowDay, 12)

  return (
    <>
      <div className="section-head">
        <div>
          <h2>Salón y disponibilidad por mesa</h2>
          <p className="muted-sub">
            {tableList.length} mesas configuradas en base de datos · Capacidad total{' '}
            {tableList.length * 4} personas
          </p>
        </div>
        <DateSelector
          value={day}
          today={nowDay}
          maxDate={maxDate}
          reservedCounts={reservedCounts}
          onChange={setDay}
          label="Fecha del salón"
        />
      </div>

      <div className="tables-grid">
        {tableList.map(table => {
          const tableId = table.id
          const tableReservations = dayRes
            .filter(
              r =>
                r.mesas.includes(tableId) &&
                r.estado !== 'vencido' &&
                r.estado !== 'rechazada' &&
                r.estado !== 'cancelada'
            )
            .sort((a, b) => a.inicio.localeCompare(b.inicio))
          const tableBlocks = dayBlocks
            .filter(b => b.mesas.includes(tableId))
            .sort((a, b) => a.inicio.localeCompare(b.inicio))

          const occupiedLabels = new Set([
            ...tableReservations.map(r => formatTime12(r.inicio)),
            ...tableBlocks.map(b => formatTime12(b.inicio)),
          ])
          const freeHours = activeHours.filter(h => !occupiedLabels.has(formatSlot12(h)))
          const availability =
            freeHours.length === activeHours.length
              ? 'table-availability-available'
              : freeHours.length === 0
                ? 'table-availability-full'
                : 'table-availability-partial'
          const primary =
            tableReservations.find(r => r.estado === 'incidencia') ||
            tableReservations.find(r => r.estado === 'confirmada') ||
            tableReservations[0]

          return (
            <article key={tableId} className={'table-card ' + availability}>
              <div className="table-card-head">
                <strong>Mesa {tableId}</strong>
                <span>{table.zona} · 4 personas</span>
              </div>

              {primary || tableBlocks.length > 0 ? (
                <div className="table-status-row">
                  <span className={'status-pill table-availability-badge ' + availability}>
                    <span className="status-dot" aria-hidden="true" />
                    {freeHours.length === 0
                      ? 'Sin horarios disponibles'
                      : freeHours.length === activeHours.length
                        ? 'Disponible'
                        : 'Disponibilidad parcial'}
                  </span>
                  <span className="table-turn-count">
                    {freeHours.length} de {activeHours.length} turnos libres
                  </span>
                </div>
              ) : (
                <div className="table-status-row">
                  <span className="status-pill status-libre table-availability-badge">
                    <span className="status-dot" aria-hidden="true" />
                    <span>Disponible</span>
                  </span>
                  <span className={'table-turn-count ' + availability}>
                    {freeHours.length} de {activeHours.length} turnos libres
                  </span>
                </div>
              )}

              {(tableReservations.length > 0 || tableBlocks.length > 0) && (
                <ul className="table-bookings">
                  {tableBlocks.map(b => (
                    <li key={'blk-' + b.id}>
                      <span className="slot-hour">{formatTime12(b.inicio)}</span>
                      <span className="slot-guest">
                        Bloqueo · {b.titulo}
                      </span>
                    </li>
                  ))}
                  {tableReservations.map(r => {
                    const occ = formatOccasion(r.ocasion)
                    const allergy = r.notas?.match(/Alergias o preferencia:\s*([^|]+)/i)?.[1]?.trim()
                    return (
                      <li key={r.folio}>
                        <span className="slot-hour">{formatTime12(r.inicio)}</span>
                        <span className="slot-guest">
                          {r.nombre} ({r.personas} pers.)
                          {occ ? ` · ${occ}` : ''}
                          {r.llegada && <span className="attention-flag flag-arrived">Llegó</span>}
                          {allergy && <span className="attention-flag flag-allergy">Alergia</span>}
                          {occ && <span className="attention-flag flag-occasion">Ocasión especial</span>}
                        </span>
                      </li>
                    )
                  })}
                </ul>
              )}

              <div className="table-slots-free">
                <span className={'slots-label ' + availability}>
                  {freeHours.length ? 'Horarios libres' : 'Sin horarios libres'}
                </span>
                {freeHours.length > 0 && (
                  <div className="slot-chips">
                    {freeHours.map(h => (
                      <span key={h} className="slot-chip">
                        {formatSlot12(h)}
                      </span>
                    ))}
                  </div>
                )}
              </div>
            </article>
          )
        })}
      </div>
    </>
  )
}
