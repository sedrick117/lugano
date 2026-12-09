import type { ReactNode } from 'react'

export function InstagramIcon() {
  return (
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <rect x="2" y="2" width="20" height="20" rx="5" ry="5" />
      <path d="M16 11.37A4 4 0 1 1 12.63 8 4 4 0 0 1 16 11.37z" />
      <line x1="17.5" y1="6.5" x2="17.51" y2="6.5" />
    </svg>
  )
}

export function Wordmark() {
  return (
    <span className="lugano-wordmark">
      <span>Lugano</span>
      <small>Desde 1994</small>
    </span>
  )
}

export function PublicHeader({ instagram = '@lugano1994', links = true }: { instagram?: string; links?: boolean }) {
  const handle = instagram.replace(/^@/, '') || 'lugano1994'
  return (
    <header>
      <div className="mast">
        <a className="brand" href="/" aria-label="Lugano, inicio">
          <Wordmark />
        </a>
        {links && (
          <nav aria-label="Principal">
            <a href="/#reservar">Reservar</a>
            <a href="/#carta">Carta</a>
            <a href="/#eventos">Eventos</a>
            <a className="nav-instagram" href={`https://www.instagram.com/${handle}/`} target="_blank" rel="noreferrer" aria-label={`Instagram ${instagram}`}>
              <InstagramIcon />
              <span className="nav-instagram-text">{instagram}</span>
            </a>
          </nav>
        )}
      </div>
    </header>
  )
}

export function PublicFooter({ instagram = '@lugano1994', children }: { instagram?: string; children?: ReactNode }) {
  const handle = instagram.replace(/^@/, '') || 'lugano1994'
  return (
    <footer className="site-footer">
      <div className="footer-inner">
        <a className="brand" href="/" aria-label="Lugano, inicio">
          <Wordmark />
        </a>
        <div className="footer-meta">
          {children}
          <a className="footer-instagram" href={`https://www.instagram.com/${handle}/`} target="_blank" rel="noreferrer">
            <InstagramIcon />
            <span>{instagram}</span>
          </a>
          <a className="footer-staff" href="/admin">
            Acceso para personal
          </a>
        </div>
      </div>
    </footer>
  )
}
