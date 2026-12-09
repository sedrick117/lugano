/** Nombre visible de cada estado de una reservación (también lo usa el panel). */
export const states: Record<string, string> = {
  apartado: 'Pendiente de pago',
  confirmada: 'Confirmada',
  incidencia: 'En revisión',
  vencido: 'Apartado vencido',
  rechazada: 'Pago rechazado',
  cancelada: 'Cancelada',
}
