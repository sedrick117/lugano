import { useEffect, useRef, useState } from 'react'
import type { KeyboardEvent } from 'react'

const weekdays = ['Lu', 'Ma', 'Mi', 'Ju', 'Vi', 'Sá', 'Do']
const fullDate = new Intl.DateTimeFormat('es-MX', { dateStyle: 'full', timeZone: 'UTC' })
const monthTitle = new Intl.DateTimeFormat('es-MX', { month: 'long', year: 'numeric', timeZone: 'UTC' })

function iso(date: Date) {
  return date.toISOString().slice(0, 10)
}

function addDays(day: string, amount: number) {
  const date = new Date(day + 'T12:00:00Z')
  date.setUTCDate(date.getUTCDate() + amount)
  return iso(date)
}

type Props = { value: string; today: string; onChange: (day: string) => void }

export function Calendar({ value, today, onChange }: Props) {
  const [month, setMonth] = useState(value.slice(0, 7))
  const [cursor, setCursor] = useState(value)

  useEffect(() => {
    setMonth(value.slice(0, 7))
    setCursor(value)
  }, [value])
  const calendar = useRef<HTMLDivElement>(null)
  const limit = addDays(today, 90)
  const first = new Date(month + '-01T12:00:00Z')
  const offset = (first.getUTCDay() + 6) % 7
  const count = new Date(Date.UTC(first.getUTCFullYear(), first.getUTCMonth() + 1, 0)).getUTCDate()
  const clamp = (day: string) => day < today ? today : day > limit ? limit : day

  function browse(direction: number) {
    const next = new Date(first)
    next.setUTCMonth(first.getUTCMonth() + direction)
    const nextMonth = iso(next).slice(0, 7)
    setMonth(nextMonth)
    setCursor(value.startsWith(nextMonth) ? value : clamp(iso(next)))
  }

  function move(event: KeyboardEvent<HTMLButtonElement>, day: string, index: number) {
    const step: Record<string, number> = {
      ArrowLeft: -1, ArrowRight: 1, ArrowUp: -7, ArrowDown: 7,
      Home: -index, End: 6 - index,
    }
    if (!(event.key in step)) return
    event.preventDefault()
    const next = clamp(addDays(day, step[event.key]))
    setMonth(next.slice(0, 7))
    setCursor(next)
    requestAnimationFrame(() => calendar.current?.querySelector<HTMLButtonElement>('[data-day="' + next + '"]')?.focus())
  }

  return <div className="calendar" ref={calendar} role="group" aria-label="Calendario de reservaciones">
    <div className="calendar-head">
      <h2 aria-live="polite">{monthTitle.format(first)}</h2>
      <div className="month-controls">
        <button type="button" aria-label="Mes anterior" disabled={month <= today.slice(0, 7)} onClick={() => browse(-1)}>‹</button>
        <button type="button" aria-label="Mes siguiente" disabled={month >= limit.slice(0, 7)} onClick={() => browse(1)}>›</button>
      </div>
    </div>
    <div className="calendar-grid">
      {weekdays.map(label => <span className="weekday" aria-hidden="true" key={label}>{label}</span>)}
      {Array.from({ length: offset }, (_, i) => <span aria-hidden="true" key={'blank-' + i} />)}
      {Array.from({ length: count }, (_, i) => {
        const day = addDays(iso(first), i)
        return <button type="button" key={day} data-day={day} disabled={day < today || day > limit}
          aria-label={fullDate.format(new Date(day + 'T12:00:00Z'))} aria-pressed={day === value}
          aria-current={day === today ? 'date' : undefined} tabIndex={day === cursor ? 0 : -1}
          onClick={() => { setCursor(day); onChange(day) }} onKeyDown={e => move(e, day, (offset + i) % 7)}>
          {i + 1}
        </button>
      })}
    </div>
    <p className="chosen-date" aria-live="polite">{fullDate.format(new Date(value + 'T12:00:00Z'))}</p>
  </div>
}
