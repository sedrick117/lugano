import { useCallback, useEffect, useRef, useState } from 'react'
import type { FormEvent } from 'react'
import jsQR from 'jsqr'
import { formatDateShort, formatTime12 } from '../../shared/format'

type Result = {
  resultado: 'ok' | 'usado' | 'otro_dia' | 'no_valido' | 'no_existe'
  folio?: string
  nombre?: string
  personas?: number
  mesas?: number[]
  inicio?: string
  estado?: string
  llegada?: string
  registradoPor?: string
  ocasion?: string
  notas?: string
}

const copy: Record<Result['resultado'], { title: string; tone: string }> = {
  ok: { title: 'Entrada registrada', tone: 'ok' },
  usado: { title: 'Este QR ya se usó', tone: 'warn' },
  otro_dia: { title: 'El ticket es de otro día', tone: 'warn' },
  no_valido: { title: 'Ticket sin validez', tone: 'bad' },
  no_existe: { title: 'Código no reconocido', tone: 'bad' },
}

/** Escanea el QR del ticket con la cámara (o recibe el folio escrito) y registra la entrada una sola vez. */
export function Scanner({ onChecked }: { onChecked?: () => void }) {
  const videoRef = useRef<HTMLVideoElement>(null)
  const canvasRef = useRef<HTMLCanvasElement>(null)
  const streamRef = useRef<MediaStream | null>(null)
  const lockRef = useRef(false)
  const [camera, setCamera] = useState<'off' | 'starting' | 'on' | 'denied'>('off')
  const [result, setResult] = useState<Result>()
  const [lastCode, setLastCode] = useState('')
  const [manual, setManual] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  const stop = useCallback(() => {
    streamRef.current?.getTracks().forEach(t => t.stop())
    streamRef.current = null
    setCamera('off')
  }, [])

  useEffect(() => stop, [stop])

  const submit = useCallback(
    async (code: string, force = false) => {
      if (!code.trim()) return
      setBusy(true)
      setError('')
      try {
        const res = await fetch('/api/admin/entrada', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ codigo: code, forzar: force }),
        })
        const body = await res.json()
        if (!res.ok) throw new Error(body.error || 'No se pudo validar el ticket')
        setLastCode(code)
        setResult(body)
        if (body.resultado === 'ok') {
          navigator.vibrate?.(80)
          onChecked?.()
        } else {
          navigator.vibrate?.([60, 60, 60])
        }
      } catch (e) {
        setError(e instanceof Error ? e.message : 'No se pudo validar el ticket')
      } finally {
        setBusy(false)
      }
    },
    [onChecked]
  )

  async function start() {
    setError('')
    setResult(undefined)
    lockRef.current = false
    if (!navigator.mediaDevices?.getUserMedia) {
      setCamera('denied')
      setError('Este navegador no permite usar la cámara aquí. Abre el panel con https o escribe el folio.')
      return
    }
    setCamera('starting')
    try {
      const stream = await navigator.mediaDevices.getUserMedia({ video: { facingMode: 'environment' }, audio: false })
      streamRef.current = stream
      const video = videoRef.current!
      video.srcObject = stream
      await video.play()
      setCamera('on')
      scan()
    } catch {
      setCamera('denied')
      setError('No se pudo abrir la cámara. Revisa el permiso del navegador o escribe el folio.')
    }
  }

  function scan() {
    const video = videoRef.current
    const canvas = canvasRef.current
    if (!video || !canvas || !streamRef.current) return
    if (video.readyState >= 2 && !lockRef.current) {
      const w = (canvas.width = Math.min(640, video.videoWidth))
      const h = (canvas.height = Math.round((video.videoHeight / video.videoWidth) * w))
      const ctx = canvas.getContext('2d', { willReadFrequently: true })!
      ctx.drawImage(video, 0, 0, w, h)
      const found = jsQR(ctx.getImageData(0, 0, w, h).data, w, h, { inversionAttempts: 'dontInvert' })
      if (found?.data) {
        lockRef.current = true
        void submit(found.data)
      }
    }
    requestAnimationFrame(scan)
  }

  function next() {
    setResult(undefined)
    setError('')
    lockRef.current = false
  }

  function onManual(e: FormEvent) {
    e.preventDefault()
    void submit(manual)
  }

  const info = result ? copy[result.resultado] : undefined

  return (
    <div className="scanner">
      <div className="section-head">
        <div>
          <h2>Escanear entrada</h2>
          <p className="muted-sub">Apunta la cámara al QR del ticket. Cada código entra una sola vez</p>
        </div>
      </div>

      <div className="scanner-grid">
        <div className="scanner-camera">
          <video ref={videoRef} playsInline muted className={camera === 'on' ? 'is-on' : ''} />
          <canvas ref={canvasRef} hidden />
          {camera === 'on' && <span className="scan-frame" aria-hidden="true" />}
          {camera !== 'on' && (
            <div className="scanner-idle">
              <button type="button" className="btn-gold" onClick={start} disabled={camera === 'starting'}>
                {camera === 'starting' ? 'Abriendo cámara' : 'Abrir cámara'}
              </button>
              <p className="muted-sub">Funciona en el celular o la computadora de recepción</p>
            </div>
          )}
          {camera === 'on' && (
            <button type="button" className="secondary-action scanner-stop" onClick={stop}>
              Cerrar cámara
            </button>
          )}
        </div>

        <div className="scanner-side">
          {info && result ? (
            <div className={`scan-result tone-${info.tone}`} role="status">
              <strong>{info.title}</strong>
              {result.nombre && (
                <p className="scan-name">
                  {result.nombre} · {result.personas} {result.personas === 1 ? 'persona' : 'personas'}
                </p>
              )}
              {result.mesas && result.mesas.length > 0 && (
                <p>
                  {result.mesas.length === 1 ? 'Mesa' : 'Mesas'} {result.mesas.join(', ')}
                  {result.inicio ? ` · ${formatDateShort(result.inicio)} ${formatTime12(result.inicio)}` : ''}
                </p>
              )}
              {result.resultado === 'usado' && result.llegada && (
                <p>
                  No permitas otra entrada con este código. Entró a las {formatTime12(result.llegada)}
                  {result.registradoPor ? ` (registró @${result.registradoPor})` : ''}
                </p>
              )}
              {result.resultado === 'no_valido' && <p>Estado: {result.estado}. Pide al cliente que hable con el encargado.</p>}
              {result.resultado === 'no_existe' && <p>El código no pertenece a ninguna reservación de Lugano.</p>}
              {result.notas && <p className="scan-notes">Notas: {result.notas}</p>}
              <div className="row-actions-bar">
                {result.resultado === 'otro_dia' && (
                  <button type="button" className="btn-gold-sm" disabled={busy} onClick={() => submit(lastCode, true)}>
                    Registrar de todos modos
                  </button>
                )}
                <button type="button" className="secondary-action" onClick={next}>
                  Escanear siguiente
                </button>
              </div>
            </div>
          ) : (
            <div className="scan-placeholder">
              <p>El resultado aparece aquí: verde si puede entrar, ámbar si el QR ya se usó.</p>
            </div>
          )}

          <form className="scan-manual" onSubmit={onManual}>
            <label>
              ¿Sin cámara? Escribe el folio del ticket
              <input value={manual} onChange={e => setManual(e.target.value)} placeholder="Ej. 0B4C2A5E" />
            </label>
            <button type="submit" className={manual.trim() ? "btn-gold" : "secondary-action"} disabled={busy || !manual.trim()}>
              Validar
            </button>
          </form>
          {error && <p role="alert">{error}</p>}
        </div>
      </div>
    </div>
  )
}
