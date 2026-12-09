export const occasionOptions = [
  { value: 'regular', label: 'Visita o cena regular' },
  { value: 'cumpleanos', label: 'Cumpleaños' },
  { value: 'aniversario', label: 'Aniversario' },
  { value: 'pedida_de_mano', label: 'Pedida de mano' },
  { value: 'cena_romantica', label: 'Cena romántica' },
  { value: 'negocios', label: 'Reunión de negocios' },
  { value: 'graduacion', label: 'Graduación o celebración' },
  { value: 'otra', label: 'Otra ocasión' },
] as const

export const occasionLabels: Record<string, string> = Object.fromEntries(
  occasionOptions.map(o => [o.value, o.label])
)

export function formatOccasion(value?: string) {
  if (!value || value === 'regular') return ''
  return occasionLabels[value] || value
}
