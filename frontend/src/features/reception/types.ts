export type PaymentItem = {
  id: string
  estado: string
  importe: number
  moneda: string
  aprobado: string | null
  metodo?: string
  referencia?: string
}

export type Reservation = {
  folio: string
  inicio: string
  vence: string
  llegada?: string | null
  registradoPor?: string
  nombre: string
  telefono: string | null
  personas: number
  mesas: number[]
  tarifa?: number
  total?: number
  ocasion?: string
  notas?: string
  estado: string
  incidencia?: string
  pagos?: PaymentItem[]
}

export type TableDetail = {
  id: number
  zona: string
  sillas?: number
  forma?: 'cuadrada' | 'redonda' | 'larga'
  x?: number | null
  y?: number | null
}

export type TableBlock = {
  id: string
  titulo: string
  inicio: string
  mesas: number[]
  notas: string
}

export type CashDay = { dia: string; total: number; cantidad: number }

export type Payload = {
  minutosTurno: number
  capacidadMinutos: number
  mesas: number[]
  mesasDetalle?: TableDetail[]
  bloqueos?: TableBlock[]
  horarios: string[]
  reservas: Reservation[]
  cobros: CashDay[]
  ahora: string
}
