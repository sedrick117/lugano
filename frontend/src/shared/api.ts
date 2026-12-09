/** Llama a la API y lanza un Error con el mensaje del servidor si falla. */
export async function request<T>(url: string, options?: RequestInit): Promise<T> {
  const res = await fetch(url, { cache: 'no-store', ...options })
  const body = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error(body.error || 'No se pudo completar la solicitud.')
  return body as T
}

/** Convierte errores de red en un mensaje que una persona entiende. */
export function friendlyError(e: unknown) {
  if (e instanceof Error && !/fetch|json|unexpected|network/i.test(e.message)) return e.message
  return 'No pudimos conectar con Lugano. Revisa tu conexión y vuelve a intentar.'
}

export function shortFolio(folio: string) {
  return folio.slice(0, 8).toUpperCase()
}
