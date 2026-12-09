import { useEffect, useRef, useState } from 'react'
import { addDaysIso, capitalizeFirst } from '../../shared/format'

const weekdays = ['Lu', 'Ma', 'Mi', 'Ju', 'Vi', 'Sá', 'Do']
const monthLabel = new Intl.DateTimeFormat('es-MX', {
  month: 'long',
  year: 'numeric',
  timeZone: 'UTC',
})
const buttonLabel = new Intl.DateTimeFormat('es-MX', {
  weekday: 'short',
  day: 'numeric',
  month: 'short',
  year: 'numeric',
  timeZone: 'UTC',
})

function addMonths(monthIso: string, delta: number) {
  const d = new Date(monthIso + '-01T12:00:00Z')
  d.setUTCMonth(d.getUTCMonth() + delta)
  return d.toISOString().slice(0, 7)
}

export function DateSelector({
  value,
  today,
  onChange,
  label = 'Seleccionar fecha',
  maxDate,
  reservedCounts,
}: {
  value: string
  today: string
  onChange: (next: string) => void
  label?: string
  maxDate?: string
  reservedCounts?: Record<string, number>
}) {
  const [open, setOpen] = useState(false)
  const [month, setMonth] = useState(value.slice(0, 7))
  const wrapRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    setMonth(value.slice(0, 7))
  }, [value])

  useEffect(() => {
    if (!open) return
    function onDocClick(e: MouseEvent) {
      if (wrapRef.current && !wrapRef.current.contains(e.target as Node)) {
        setOpen(false)
      }
    }
    function onKey(e: KeyboardEvent) {
      if (e.key === 'Escape') setOpen(false)
    }
    document.addEventListener('mousedown', onDocClick)
    document.addEventListener('keydown', onKey)
    return () => {
      document.removeEventListener('mousedown', onDocClick)
      document.removeEventListener('keydown', onKey)
    }
  }, [open])

  const first = new Date(month + '-01T12:00:00Z')
  const offset = (first.getUTCDay() + 6) % 7
  const daysInMonth = new Date(
    Date.UTC(first.getUTCFullYear(), first.getUTCMonth() + 1, 0)
  ).getUTCDate()

  const maxMonth = maxDate ? maxDate.slice(0, 7) : ''
  const selectedCount = reservedCounts?.[value] || 0

  return (
    <div className="date-picker" ref={wrapRef}>
      <div className="date-stepper" role="group" aria-label={label}>
        <button
          type="button"
          className="date-nav-btn"
          aria-label="Día anterior"
          onClick={() => onChange(addDaysIso(value, -1))}
        >
          ‹
        </button>
        <button
          type="button"
          className="date-trigger"
          aria-expanded={open}
          onClick={() => setOpen(o => !o)}
        >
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
            <rect x="3" y="4" width="18" height="18" rx="2" />
            <path d="M16 2v4M8 2v4M3 10h18" />
          </svg>
          <span>{capitalizeFirst(buttonLabel.format(new Date(value + 'T12:00:00Z')))}</span>
          {reservedCounts && selectedCount > 0 && (
            <span className="date-count-pill">{selectedCount}</span>
          )}
        </button>
        <button
          type="button"
          className="date-nav-btn"
          aria-label="Día siguiente"
          disabled={Boolean(maxDate && addDaysIso(value, 1) > maxDate)}
          onClick={() => onChange(addDaysIso(value, 1))}
        >
          ›
        </button>
      </div>

      {value !== today && (
        <button type="button" className="secondary-action" onClick={() => onChange(today)}>
          Hoy
        </button>
      )}

      {open && (
        <div className="date-popover" role="dialog" aria-label="Calendario de reservaciones">
          <div className="date-popover-head">
            <strong className="date-month-title">{capitalizeFirst(monthLabel.format(first))}</strong>
            <div className="date-popover-nav">
              <button
                type="button"
                aria-label="Mes anterior"
                onClick={() => setMonth(m => addMonths(m, -1))}
              >
                ‹
              </button>
              <button
                type="button"
                aria-label="Mes siguiente"
                disabled={Boolean(maxMonth && month >= maxMonth)}
                onClick={() => setMonth(m => addMonths(m, 1))}
              >
                ›
              </button>
            </div>
          </div>
          <div className="date-popover-grid">
            {weekdays.map(w => (
              <span key={w} className="date-weekday">
                {w}
              </span>
            ))}
            {Array.from({ length: offset }, (_, i) => (
              <span key={'b-' + i} />
            ))}
            {Array.from({ length: daysInMonth }, (_, i) => {
              const iso = `${month}-${String(i + 1).padStart(2, '0')}`
              const count = reservedCounts?.[iso] || 0
              const disabled = Boolean(maxDate && iso > maxDate)
              return (
                <button
                  key={iso}
                  type="button"
                  disabled={disabled}
                  title={count > 0 ? `${count} ${count === 1 ? 'reservación' : 'reservaciones'}` : undefined}
                  data-has-res={count > 0 ? 'true' : undefined}
                  aria-pressed={iso === value}
                  aria-current={iso === today ? 'date' : undefined}
                  onClick={() => {
                    onChange(iso)
                    setOpen(false)
                  }}
                >
                  {i + 1}
                </button>
              )
            })}
          </div>
          <div className="date-popover-foot">
            <span className="date-legend">
              <span className="legend-dot" aria-hidden="true" /> Con reservas
            </span>
            <button
              type="button"
              onClick={() => {
                onChange(today)
                setOpen(false)
              }}
            >
              Ir a hoy
            </button>
          </div>
        </div>
      )}
    </div>
  )
}
