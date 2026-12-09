export function BrandMark({
  subtitle,
  tone = 'dark',
}: {
  subtitle?: string
  tone?: 'dark' | 'light'
}) {
  return (
    <a className={`sidebar-brand sidebar-brand-${tone}`} href="/" aria-label="Lugano, inicio">
      <span className="lugano-wordmark lugano-wordmark-compact">
        <span>Lugano</span>
        <small>EST. 1994</small>
      </span>
      {subtitle && <span className="brand-subtitle">{subtitle}</span>}
    </a>
  )
}
