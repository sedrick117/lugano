export const TZ = 'America/Mexico_City'

export function dayKey(value: string) {
  return new Intl.DateTimeFormat('sv-SE', {
    timeZone: TZ,
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  }).format(new Date(value))
}

export function formatTime12(value: string) {
  const hhmm = new Intl.DateTimeFormat('en-GB', {
    timeZone: TZ,
    hour: '2-digit',
    minute: '2-digit',
    hourCycle: 'h23',
  }).format(new Date(value))
  return formatSlot12(hhmm)
}

export function formatSlot12(hhmm: string) {
  const [hRaw, mRaw] = hhmm.split(':')
  const h = Number(hRaw)
  if (Number.isNaN(h)) return hhmm
  const period = h >= 12 ? 'p. m.' : 'a. m.'
  const h12 = h % 12 === 0 ? 12 : h % 12
  return `${h12}:${mRaw || '00'} ${period}`
}

export function formatDateShort(value: string) {
  return new Intl.DateTimeFormat('es-MX', {
    timeZone: TZ,
    day: 'numeric',
    month: 'short',
    year: 'numeric',
  }).format(new Date(value))
}

export function formatDateTime12(value: string) {
  return new Intl.DateTimeFormat('es-MX', {
    timeZone: TZ,
    dateStyle: 'long',
    timeStyle: 'short',
    hour12: true,
  }).format(new Date(value))
}

export function shortIsoDay(iso: string) {
  return new Intl.DateTimeFormat('es-MX', {
    timeZone: 'UTC',
    day: 'numeric',
    month: 'short',
  }).format(new Date(iso + 'T12:00:00Z'))
}

export function shortIsoDayYear(iso: string) {
  return new Intl.DateTimeFormat('es-MX', {
    timeZone: 'UTC',
    day: 'numeric',
    month: 'short',
    year: 'numeric',
  }).format(new Date(iso + 'T12:00:00Z'))
}

export function capitalizeFirst(text: string) {
  if (!text) return text
  return text.charAt(0).toLocaleUpperCase('es-MX') + text.slice(1)
}

export function formatMoney(n: number) {
  return (
    new Intl.NumberFormat('es-MX', {
      style: 'currency',
      currency: 'MXN',
      maximumFractionDigits: 0,
    }).format(n) + ' MXN'
  )
}

export function addDaysIso(iso: string, delta: number) {
  const d = new Date(iso + 'T12:00:00Z')
  d.setUTCDate(d.getUTCDate() + delta)
  return d.toISOString().slice(0, 10)
}

export function addMonthsIso(iso: string, months: number) {
  const d = new Date(iso + 'T12:00:00Z')
  d.setUTCMonth(d.getUTCMonth() + months)
  return d.toISOString().slice(0, 10)
}
