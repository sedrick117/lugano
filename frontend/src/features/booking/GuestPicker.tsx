export function GuestPicker({ count, unit = 100, onChange }: { count?: number; unit?: number; onChange: (n: number) => void }) {
  return (
    <fieldset className="guest-picker">
      <legend className="sr-only">Número de personas</legend>
      <div className="guest-numbers">
        {Array.from({ length: 12 }, (_, i) => i + 1).map(n => (
          <label key={n}>
            <input
              type="radio"
              name="personas"
              checked={count === n}
              value={n}
              onChange={() => onChange(n)}
              onClick={() => count === n && onChange(n)}
              aria-label={n + ' ' + (n === 1 ? 'persona' : 'personas')}
            />
            <span>{n}</span>
          </label>
        ))}
      </div>
      <p className="guest-note">
        ${unit} MXN por mesa. ¿Más de 12? <a href="#eventos">Cotiza un evento privado</a>
      </p>
    </fieldset>
  )
}
