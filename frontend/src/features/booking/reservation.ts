import { request } from '../../shared/api'

/** Datos públicos de un folio, tal como los devuelve /api/comprobantes/{folio}. */
export type ReservationDetail = {
  folio: string
  nombre: string
  telefono: string
  estado: 'apartado' | 'confirmada' | 'vencido' | 'rechazada' | 'cancelada' | 'incidencia' | string
  inicio: string
  vence: string
  personas: number
  mesas: number[]
  zona: string
  tarifa: number
  total: number
  ocasion?: string
  notas?: string
  llegada?: string | null
  checkout: boolean
  demo: boolean
  /** Estado del ticket enviado por WhatsApp: '', 'pending', 'sent' o 'failed'. */
  whatsapp?: string
  whatsappError?: string
}

export const fetchReservation = (folio: string) =>
  request<ReservationDetail>('/api/comprobantes/' + folio)

const TZ = 'America/Mexico_City'

export function fullDate(iso: string) {
  const s = new Intl.DateTimeFormat('es-MX', { timeZone: TZ, weekday: 'long', day: 'numeric', month: 'long' }).format(new Date(iso))
  return s.charAt(0).toUpperCase() + s.slice(1)
}

export function hourLabel(iso: string) {
  return new Intl.DateTimeFormat('es-MX', { timeZone: TZ, hour: 'numeric', minute: '2-digit', hour12: true }).format(new Date(iso))
}

export function tablesLabel(ids: number[]) {
  return `${ids.length === 1 ? 'Mesa' : 'Mesas'} ${ids.join(', ')}`
}

export function folioFromPath(prefix: string) {
  const m = location.pathname.match(new RegExp(`^/${prefix}/([0-9a-f-]{36})/?$`, 'i'))
  return m ? m[1].toLowerCase() : ''
}

export function prettyPhone(phone: string) {
  const d = phone.replace(/\D/g, '').slice(-10)
  return d.length === 10 ? `${d.slice(0, 3)} ${d.slice(3, 6)} ${d.slice(6)}` : phone
}
