import { exportCsv, exportExcel, type DailyRow } from './reportExport'
import { useMemo, useState } from 'react'
import {
  addDaysIso,
  addMonthsIso,
  dayKey,
  formatMoney,
  formatTime12,
  shortIsoDay,
} from '../../shared/format'
import { states } from '../booking/Receipt'
import { DateSelector } from './DateSelector'
import type { Payload } from './types'

type Period = 'hoy' | '7d' | '30d' | 'todo'

export function RevenueChart({
  series,
}: {
  series: { dia: string; ingresos: number; reservas: number }[]
}) {
  const [hoverIdx, setHoverIdx] = useState<number | null>(null)
  if (!series.length) {
    return <p className="empty">Aún no hay movimientos en el periodo seleccionado</p>
  }
  const width = 760
  const height = 280
  const padL = 64
  const padR = 20
  const padT = 20
  const padB = 36
  const plotW = width - padL - padR
  const plotH = height - padT - padB
  const maxVal = Math.max(100, ...series.map(d => d.ingresos))
  const stepX = series.length > 1 ? plotW / (series.length - 1) : plotW / 2

  const points = series.map((d, i) => {
    const x = series.length > 1 ? padL + i * stepX : padL + plotW / 2
    const y = padT + plotH - (d.ingresos / maxVal) * plotH
    return { x, y, ...d }
  })

  const linePath = points
    .map((p, i) => `${i === 0 ? 'M' : 'L'} ${p.x.toFixed(1)} ${p.y.toFixed(1)}`)
    .join(' ')
  const areaPath =
    points.length > 1
      ? `${linePath} L ${points[points.length - 1].x.toFixed(1)} ${padT + plotH} L ${points[0].x.toFixed(1)} ${padT + plotH} Z`
      : ''

  const active = hoverIdx !== null ? points[hoverIdx] : points[points.length - 1]
  const yTicks = [0, 0.5, 1]

  return (
    <div className="chart-card">
      <div className="chart-head">
        <div>
          <h3>Tendencia de ingresos</h3>
          <p className="chart-sub">Cobros aprobados en MXN por día</p>
        </div>
        {active && (
          <div className="chart-readout">
            <span>{shortIsoDay(active.dia)}</span>
            <strong>{formatMoney(active.ingresos)}</strong>
            <small>
              {active.reservas} {active.reservas === 1 ? 'reserva' : 'reservas'}
            </small>
          </div>
        )}
      </div>
      <svg
        className="chart-svg"
        viewBox={`0 0 ${width} ${height}`}
        role="img"
        aria-label="Gráfica de ingresos por día en MXN"
        onMouseLeave={() => setHoverIdx(null)}
      >
        {yTicks.map(t => {
          const y = padT + plotH - t * plotH
          const val = Math.round(maxVal * t)
          return (
            <g key={t}>
              <line x1={padL} y1={y} x2={width - padR} y2={y} className="chart-grid" />
              <text x={padL - 10} y={y + 4} textAnchor="end" className="chart-axis">
                ${val.toLocaleString('es-MX')}
              </text>
            </g>
          )
        })}
        {areaPath && <path d={areaPath} className="chart-area" />}
        {points.length > 1 && <path d={linePath} className="chart-line" />}
        {points.map((p, i) => {
          const showLabel =
            series.length <= 8 ||
            i === 0 ||
            i === series.length - 1 ||
            i % Math.ceil(series.length / 6) === 0
          return (
            <g key={p.dia} onMouseEnter={() => setHoverIdx(i)} style={{ cursor: 'pointer' }}>
              <circle
                cx={p.x}
                cy={p.y}
                r={hoverIdx === i ? 5 : 3.5}
                className={hoverIdx === i ? 'chart-dot-active' : 'chart-dot'}
              />
              {showLabel && (
                <text x={p.x} y={height - 10} textAnchor="middle" className="chart-axis">
                  {shortIsoDay(p.dia)}
                </text>
              )}
              <rect
                x={p.x - Math.max(14, stepX / 2)}
                y={padT}
                width={Math.max(28, stepX)}
                height={plotH}
                fill="transparent"
              />
            </g>
          )
        })}
      </svg>
    </div>
  )
}

export function AnalyticsPair({
  series,
  peakHours,
  reservas,
}: {
  series: { dia: string; ingresos: number; reservas: number }[]
  peakHours: [string, number][]
  reservas: Payload['reservas']
}) {
  return (
    <div className="analytics-grid">
      <RevenueChart series={series} />
      <div className="panel-card">
        <h3>Horas pico de servicio</h3>
        {peakHours.length ? (
          <div className="bars">
            {peakHours.map(([hour, n]) => (
              <div key={hour}>
                <span>{hour}</span>
                <meter min={0} max={Math.max(1, peakHours[0][1])} value={n} aria-label={hour} />
                <b>{n}</b>
              </div>
            ))}
          </div>
        ) : (
          <p className="muted-sub">Sin reservas activas en este periodo</p>
        )}

        <h3 className="panel-divider">Reservaciones por estado</h3>
        <div className="bars">
          {Object.entries(states).map(([key, label]) => {
            const n = reservas.filter(r => r.estado === key).length
            return (
              <div key={key}>
                <span>{label}</span>
                <meter min={0} max={Math.max(1, reservas.length)} value={n} aria-label={label} />
                <b>{n}</b>
              </div>
            )
          })}
        </div>
      </div>
    </div>
  )
}

export function Statistics({
  data,
  reservedCounts,
}: {
  data: Payload
  reservedCounts: Record<string, number>
}) {
  const todayStr = dayKey(data.ahora)
  const maxDate = addMonthsIso(todayStr, 12)
  const [period, setPeriod] = useState<Period>('7d')
  const [selectedDay, setSelectedDay] = useState(todayStr)

  const filteredRes = useMemo(() => {
    if (period === 'hoy') return data.reservas.filter(r => dayKey(r.inicio) === selectedDay)
    if (period === '7d') {
      const min = addDaysIso(todayStr, -6)
      return data.reservas.filter(r => dayKey(r.inicio) >= min && dayKey(r.inicio) <= todayStr)
    }
    if (period === '30d') {
      const min = addDaysIso(todayStr, -29)
      return data.reservas.filter(r => dayKey(r.inicio) >= min && dayKey(r.inicio) <= todayStr)
    }
    return data.reservas
  }, [data.reservas, period, selectedDay, todayStr, maxDate])

  const filteredCash = useMemo(() => {
    if (period === 'hoy') return data.cobros.filter(c => c.dia === selectedDay)
    if (period === '7d') {
      const min = addDaysIso(todayStr, -6)
      return data.cobros.filter(c => c.dia >= min && c.dia <= todayStr)
    }
    if (period === '30d') {
      const min = addDaysIso(todayStr, -29)
      return data.cobros.filter(c => c.dia >= min && c.dia <= todayStr)
    }
    return data.cobros
  }, [data.cobros, period, selectedDay, todayStr])

  const confirmed = filteredRes.filter(r => r.estado === 'confirmada')
  const attended = confirmed.filter(r => Boolean(r.llegada))
  const attendedGuests = attended.reduce((n, r) => n + r.personas, 0)
  const confirmedGuests = confirmed.reduce((n, r) => n + r.personas, 0)
  const minutes = confirmed.reduce((n, r) => n + r.mesas.length * data.minutosTurno, 0)
  const dates = [...filteredCash.map(c=>c.dia),...filteredRes.map(r=>dayKey(r.inicio))].sort()
  const end = period==='hoy' ? selectedDay : period==='todo' ? dates[dates.length-1] || todayStr : todayStr
  const start = period==='hoy' ? selectedDay : period==='todo' ? dates[0] || todayStr : addDaysIso(end,period==='7d'?-6:-29)
  const daysSpan = 1 + Math.round((Date.parse(end)-Date.parse(start))/86400000)
  const totalCapacityMinutes = data.capacidadMinutos * daysSpan
  const zoneRows = (() => {
    const detail = data.mesasDetalle || []
    const slots = Math.max(1, data.horarios.length) * daysSpan
    const zones = new Map<string, { tables: number; used: number }>()
    for (const t of detail) {
      const z = zones.get(t.zona) || { tables: 0, used: 0 }
      z.tables++
      zones.set(t.zona, z)
    }
    for (const r of confirmed) {
      for (const id of r.mesas) {
        const zona = detail.find(t => t.id === id)?.zona
        const z = zona ? zones.get(zona) : undefined
        if (z) z.used++
      }
    }
    return Array.from(zones.entries()).map(([zona, z]) => ({ zona, pct: (100 * z.used) / (z.tables * slots) }))
  })()
  const occupancy = totalCapacityMinutes ? (100 * minutes) / totalCapacityMinutes : 0
  const totalCash = filteredCash.reduce((n, c) => n + c.total, 0)
  const totalPayments = filteredCash.reduce((n, c) => n + c.cantidad, 0)

  const chartSeries = useMemo(() => {
    const map = new Map<string, { ingresos: number; reservas: number }>()
    for (const c of filteredCash) {
      const cur = map.get(c.dia) || { ingresos: 0, reservas: 0 }
      cur.ingresos += c.total
      map.set(c.dia, cur)
    }
    for (const r of filteredRes) {
      const d = dayKey(r.inicio)
      const cur = map.get(d) || { ingresos: 0, reservas: 0 }
      cur.reservas += 1
      map.set(d, cur)
    }
    if (period === '7d') {
      for (let i = 6; i >= 0; i--) {
        const d = addDaysIso(todayStr, -i)
        if (!map.has(d)) map.set(d, { ingresos: 0, reservas: 0 })
      }
    }
    return Array.from(map.entries())
      .sort(([a], [b]) => a.localeCompare(b))
      .map(([dia, v]) => ({ dia, ...v }))
  }, [filteredCash, filteredRes, period, todayStr])

  const peakHours = useMemo(() => {
    const counts = new Map<string, number>()
    for (const r of filteredRes) {
      if (r.estado === 'vencido' || r.estado === 'rechazada' || r.estado === 'cancelada') continue
      const h = formatTime12(r.inicio)
      counts.set(h, (counts.get(h) || 0) + 1)
    }
    return Array.from(counts.entries())
      .sort((a, b) => b[1] - a[1])
      .slice(0, 6)
  }, [filteredRes])

  const reportRows=useMemo(()=>{
    const days=new Map<string,DailyRow>()
    for(let i=0;i<daysSpan;i++){
      const d=addDaysIso(start,i)
      days.set(d,[d,0,0,0,0,0,data.capacidadMinutos,0,0,0])
    }
    for(const cash of filteredCash){const row=days.get(cash.dia);if(row){row[8]+=cash.cantidad;row[9]+=cash.total}}
    for(const r of filteredRes){
      const row=days.get(dayKey(r.inicio));if(!row)continue
      row[1]++
      if(r.estado==='confirmada'){row[2]++;row[3]+=r.personas;if(r.llegada){row[4]+=r.personas};row[5]+=r.mesas.length*data.minutosTurno;row[7]=row[6]?row[5]/row[6]:0}
    }
    return Array.from(days.values())
  },[filteredCash,filteredRes,start,daysSpan,data.capacidadMinutos,data.minutosTurno])
  const periodLabel=start===end?start:start+' al '+end
  const [exportError,setExportError]=useState('')
  async function excel(){try{setExportError('');await exportExcel(reportRows,periodLabel)}catch{setExportError('No se pudo generar el Excel. Intenta de nuevo.')}}
  return (
    <>
      <div className="section-head">
        <div>
          <h2>{period === 'hoy' ? 'Un día' : period === '7d' ? 'Últimos 7 días' : period === '30d' ? 'Últimos 30 días' : 'Todo el historial'}</h2>
          <p className="muted-sub">Ingresos por fecha de cobro; visitas por fecha de servicio</p>
        </div>
        <div className="period-controls">
          <div className="segmented" role="group" aria-label="Periodo del reporte">
            {([
              ['hoy', 'Día'],
              ['7d', '7 días'],
              ['30d', '30 días'],
              ['todo', 'Todo'],
            ] as [Period, string][]).map(([key, label]) => (
              <button
                key={key}
                type="button"
                aria-pressed={period === key}
                onClick={() => setPeriod(key)}
              >
                {label}
              </button>
            ))}
          </div>
          {period === 'hoy' && (
            <DateSelector
              value={selectedDay}
              today={todayStr}
              maxDate={maxDate}
              reservedCounts={reservedCounts}
              onChange={setSelectedDay}
              label="Fecha del reporte"
            />
          )}
          {exportError && <span role="alert">{exportError}</span>}
          <button type="button" className="secondary-action" onClick={excel}>Descargar Excel</button>
          <button type="button" className="secondary-action" onClick={()=>exportCsv(reportRows,periodLabel)}>
            CSV por día
          </button>
        </div>
      </div>

      <dl className="kpi-grid">
        <div className="kpi-card">
          <dt>Ingresos aprobados</dt>
          <dd>{formatMoney(totalCash)}</dd>
          <span className="kpi-meta">{totalPayments} cobros</span>
        </div>
        <div className="kpi-card">
          <dt>Reservaciones confirmadas</dt>
          <dd>{confirmed.length}</dd>
          <span className="kpi-meta">de {filteredRes.length} solicitadas</span>
        </div>
        <div className="kpi-card">
          <dt>Comensales que llegaron</dt>
          <dd>{attendedGuests}</dd>
          <span className="kpi-meta">
            de {confirmedGuests} esperados
          </span>
        </div>
        <div className="kpi-card">
          <dt>Ocupación del salón</dt>
          <dd>{occupancy.toLocaleString('es-MX', { maximumFractionDigits: 1 })}%</dd>
          <span className="kpi-meta">
            {Math.round(minutes / 60).toLocaleString('es-MX')} de {Math.round(totalCapacityMinutes / 60).toLocaleString('es-MX')} horas-mesa
          </span>
        </div>
      </dl>

      <AnalyticsPair series={chartSeries} peakHours={peakHours} reservas={filteredRes} />

      {zoneRows.length > 1 && (
        <div className="panel-card zone-usage">
          <h3>Ocupación por zona</h3>
          <div className="bars">
            {zoneRows.map(z => (
              <div key={z.zona}>
                <span>{z.zona}</span>
                <meter min={0} max={100} value={z.pct} aria-label={z.zona} />
                <b>{z.pct.toLocaleString('es-MX', { maximumFractionDigits: 0 })}%</b>
              </div>
            ))}
          </div>
          <p className="muted-sub">Turnos reservados entre turnos disponibles de cada zona en el periodo</p>
        </div>
      )}
    </>
  )
}
