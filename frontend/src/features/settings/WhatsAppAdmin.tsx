import { useCallback, useEffect, useState } from 'react'
import type { FormEvent } from 'react'
import { formatDateShort, formatTime12 } from '../../shared/format'

type Bot = { estado: string; numero: string; nombre: string; qr?: string; enLinea: boolean }
type Config = { destinatarios: string[]; numeroBot: string; pagoDemo: boolean }
type Log = {
  id: number
  folio: string
  nombre: string
  kind: string
  recipient: string
  messageBody: string
  status: 'pending' | 'sent' | 'failed'
  errorMessage: string
  attempts: number
  createdAt: string
}

const kinds: Record<string, string> = {
  owner_alert: 'Aviso a dueño o recepción',
  client_confirmation: 'Ticket al cliente',
  client_reminder: 'Recordatorio 2 h antes',
  client_change: 'Cambio avisado al cliente',
  owner_change: 'Cambio avisado al restaurante',
  client_pending: 'Pago pendiente al cliente',
}
const statuses: Record<string, string> = { sent: 'Enviado', failed: 'Falló', pending: 'Enviando' }
const botStates: Record<string, string> = {
  connected: 'Conectado',
  qr_ready: 'Esperando vinculación',
  connecting: 'Conectando',
  reconnecting: 'Reconectando',
  logged_out: 'Sin número vinculado',
  sin_conexion: 'Puente apagado',
}

function pretty(phone: string) {
  let d = phone.replace(/\D/g, '')
  if (d.startsWith('521') && d.length === 13) d = '52' + d.slice(3)
  if (d.startsWith('52') && d.length === 12) return `+52 ${d.slice(2, 5)} ${d.slice(5, 8)} ${d.slice(8)}`
  return phone
}

async function call<T>(url: string, method = 'GET', body?: unknown): Promise<T> {
  const res = await fetch(url, {
    method,
    cache: 'no-store',
    headers: body ? { 'Content-Type': 'application/json' } : undefined,
    body: body ? JSON.stringify(body) : undefined,
  })
  const data = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error(data.error || 'No se pudo completar la operación')
  return data as T
}

/** Bot de WhatsApp: número que envía, números que reciben avisos, pago de prueba y bitácora. */
export function WhatsAppAdmin() {
  const [bot, setBot] = useState<Bot>()
  const [config, setConfig] = useState<Config>()
  const [recipients, setRecipients] = useState<string[]>([''])
  const [logs, setLogs] = useState<Log[]>([])
  const [logFilter, setLogFilter] = useState<'todos' | 'fallidos' | 'cliente' | 'dueno'>('todos')
  const [logLimit, setLogLimit] = useState(20)
  const [fallback, setFallback] = useState('')
  const [newBot, setNewBot] = useState('')
  const [pairCode, setPairCode] = useState('')
  const [busy, setBusy] = useState('')
  const [msg, setMsg] = useState('')
  const [err, setErr] = useState('')

  const load = useCallback(async () => {
    try {
      const [o, l] = await Promise.all([
        call<{ bot: Bot; config: Config; respaldo?: string }>('/api/admin/whatsapp'),
        call<{ items: Log[] }>('/api/admin/notifications'),
      ])
      setBot(o.bot)
      setFallback(o.respaldo || '')
      setConfig(prev => {
        if (!prev) setRecipients(o.config.destinatarios.length ? o.config.destinatarios.map(pretty) : [''])
        return o.config
      })
      setLogs(l.items)
      if (o.bot.enLinea) setPairCode('')
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'No se pudo cargar WhatsApp')
    }
  }, [])

  useEffect(() => {
    void load()
    const t = setInterval(load, 4000)
    return () => clearInterval(t)
  }, [load])

  async function run(key: string, fn: () => Promise<string | void>) {
    setBusy(key)
    setErr('')
    setMsg('')
    try {
      const ok = await fn()
      if (ok) setMsg(ok)
      await load()
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'Error')
    } finally {
      setBusy('')
    }
  }

  function saveRecipients(e: FormEvent) {
    e.preventDefault()
    void run('save', async () => {
      const r = await call<{ config: Config }>('/api/admin/whatsapp', 'PUT', {
        ...config,
        destinatarios: recipients.filter(x => x.trim()),
      })
      setRecipients(r.config.destinatarios.length ? r.config.destinatarios.map(pretty) : [''])
      setConfig(r.config)
      return 'Números guardados. Los próximos avisos llegan ahí'
    })
  }

  function toggleDemo() {
    if (!config) return
    void run('demo', async () => {
      const r = await call<{ config: Config }>('/api/admin/whatsapp', 'PUT', { ...config, pagoDemo: !config.pagoDemo })
      setConfig(r.config)
      return r.config.pagoDemo ? 'Pago de demostración visible para clientes' : 'Pago de demostración oculto'
    })
  }

  const failed = logs.filter(l => l.status === 'failed')
  const shownLogs = logs.filter(l =>
    logFilter === 'todos' ? true : logFilter === 'fallidos' ? l.status !== 'sent' : logFilter === 'cliente' ? l.kind.startsWith('client') : l.kind.startsWith('owner')
  )

  return (
    <div className="wa-admin">
      <div className="section-head">
        <div>
          <h2>Bot y avisos</h2>
          <p className="muted-sub">El bot avisa al restaurante de cada reservación pagada y manda al cliente su ticket y el recordatorio</p>
        </div>
      </div>
      {err && <p role="alert">{err}</p>}
      {msg && (
        <p className="ok-note" role="status">
          {msg}
        </p>
      )}

      <div className="wa-grid">
        <section className="admin-card" aria-labelledby="wa-bot">
          <h3 id="wa-bot">Número del bot</h3>
          <p className="muted-sub">Es la cuenta de WhatsApp que envía los mensajes</p>
          <div className="bot-line">
            <span className={`status-pill ${bot?.enLinea ? 'status-confirmada' : 'status-apartado'}`}>
              <span className="status-dot" aria-hidden="true" />
              <span>{botStates[bot?.estado || 'sin_conexion'] || bot?.estado}</span>
            </span>
            {bot?.enLinea && (
              <span className="bot-number">
                {pretty(bot.numero)}
                {bot.nombre ? <small> · {bot.nombre}</small> : null}
              </span>
            )}
          </div>

          {pairCode ? (
            <div className="pair-box">
              <p>En el celular del número nuevo abre WhatsApp › Dispositivos vinculados › Vincular un dispositivo › Vincular con número de teléfono y escribe:</p>
              <strong className="pair-code">{pairCode}</strong>
              <p className="muted-sub">El código vence en unos minutos. Esta pantalla cambia a Conectado cuando termine</p>
            </div>
          ) : (
            !bot?.enLinea &&
            bot?.qr && (
              <div className="pair-box">
                <p>Escanea con WhatsApp › Dispositivos vinculados, o pide un código abajo</p>
                <img className="wa-qr" src={bot.qr} alt="Código QR para vincular WhatsApp" />
              </div>
            )
          )}

          <form
            className="admin-inline-row"
            onSubmit={e => {
              e.preventDefault()
              if (bot?.enLinea && !confirm(`El bot dejará de enviar desde ${pretty(bot.numero)} hasta que vincules el número nuevo. ¿Continuar?`)) return
              void run('pair', async () => {
                const r = await call<{ codigo: string }>('/api/admin/whatsapp/vincular', 'POST', { numero: newBot })
                setPairCode(r.codigo)
              })
            }}
          >
            <label>
              Cambiar a otro número
              <input inputMode="tel" placeholder="618 123 4567" value={newBot} onChange={e => setNewBot(e.target.value)} />
            </label>
            <button type="submit" className="btn-gold" disabled={!newBot.trim() || busy === 'pair'}>
              {busy === 'pair' ? 'Pidiendo código' : 'Obtener código'}
            </button>
          </form>
          {bot?.enLinea && (
            <button
              type="button"
              className="quiet-danger"
              disabled={busy === 'logout'}
              onClick={() => {
                if (confirm('¿Desvincular el número actual? Dejarán de salir mensajes hasta vincular otro.')) {
                  void run('logout', async () => {
                    await call('/api/admin/whatsapp/desvincular', 'POST', {})
                    return 'Número desvinculado'
                  })
                }
              }}
            >
              Desvincular número
            </button>
          )}
        </section>

        <section className="admin-card" aria-labelledby="wa-owners">
          <h3 id="wa-owners">Quién recibe los avisos</h3>
          <p className="muted-sub">Dueño, gerencia o recepción. Cada número recibe el aviso de cada reservación pagada</p>
          {config && !config.destinatarios.length && (
            <p className="pair-box">
              {fallback
                ? `Sin números guardados: por ahora los avisos llegan al ${pretty(fallback)}, el número de respaldo del servidor. Guarda aquí los números definitivos.`
                : 'Sin números guardados: los avisos no salen hasta que agregues al menos uno.'}
            </p>
          )}
          <form onSubmit={saveRecipients} className="recipients">
            {recipients.map((r, i) => (
              <div className="recipient-row" key={i}>
                <input
                  inputMode="tel"
                  aria-label={`Número ${i + 1}`}
                  placeholder="618 123 4567"
                  value={r}
                  onChange={e => setRecipients(list => list.map((x, j) => (j === i ? e.target.value : x)))}
                />
                {recipients.length > 1 && (
                  <button
                    type="button"
                    className="secondary-action"
                    aria-label={`Quitar número ${i + 1}`}
                    onClick={() => setRecipients(list => list.filter((_, j) => j !== i))}
                  >
                    Quitar
                  </button>
                )}
              </div>
            ))}
            <div className="admin-inline-row">
              {recipients.length < 8 && (
                <button type="button" className="secondary-action" onClick={() => setRecipients(l => [...l, ''])}>
                  Agregar número
                </button>
              )}
              <button type="submit" className="btn-gold" disabled={busy === 'save'}>
                Guardar números
              </button>
              <button
                type="button"
                className="secondary-action"
                disabled={busy === 'test' || (!config?.destinatarios.length && !fallback)}
                onClick={() =>
                  void run('test', async () => {
                    const r = await call<{ resultados: { numero: string; ok: boolean; error?: string }[] }>(
                      '/api/admin/whatsapp/prueba',
                      'POST',
                      {}
                    )
                    const bad = r.resultados.filter(x => !x.ok)
                    if (bad.length) throw new Error(bad.map(b => `${pretty(b.numero)}: ${b.error}`).join(' · '))
                    return `Mensaje de prueba enviado a ${r.resultados.length} ${r.resultados.length === 1 ? 'número' : 'números'}`
                  })
                }
              >
                Enviar prueba
              </button>
            </div>
          </form>
        </section>

        <section className="admin-card" aria-labelledby="wa-demo">
          <h3 id="wa-demo">Pago de demostración</h3>
          <p className="muted-sub">
            Muestra al cliente un botón que confirma la reserva sin cobro real y dispara los mensajes al instante. Apágalo antes
            de cobrar en serio
          </p>
          <label className="inline-check switch-line">
            <input type="checkbox" checked={Boolean(config?.pagoDemo)} onChange={toggleDemo} disabled={!config || busy === 'demo'} />
            <span>{config?.pagoDemo ? 'Activo en la página de pago' : 'Desactivado'}</span>
          </label>
        </section>
      </div>

      <div className="section-head">
        <div>
          <h2>Mensajes enviados</h2>
          <p className="muted-sub">Un fallo nunca cancela la reservación. Reintenta cuando el bot esté conectado</p>
        </div>
        <div className="segmented" role="group" aria-label="Filtrar mensajes">
          {([
            ['todos', 'Todos'],
            ['fallidos', failed.length ? `Fallidos (${failed.length})` : 'Fallidos'],
            ['cliente', 'Al cliente'],
            ['dueno', 'Al restaurante'],
          ] as const).map(([k, label]) => (
            <button key={k} type="button" aria-pressed={logFilter === k} onClick={() => setLogFilter(k)}>
              {label}
            </button>
          ))}
        </div>
      </div>
      <div className="wa-log">
        {shownLogs.slice(0, logLimit).map(l => (
          <details key={l.id} className="agenda-row">
            <summary>
              <time>
                {formatTime12(l.createdAt)}
                <small>{formatDateShort(l.createdAt)}</small>
              </time>
              <span>
                <b>{kinds[l.kind] || l.kind}</b>
                <small>
                  {l.nombre || l.folio.slice(0, 8).toUpperCase()} · {l.recipient ? pretty(l.recipient) : 'sin número'}
                </small>
              </span>
              <span className="row-status">
                <span className={`status-pill ${l.status === 'sent' ? 'status-confirmada' : l.status === 'failed' ? 'status-rechazada' : 'status-apartado'}`}>
                  <span className="status-dot" aria-hidden="true" />
                  <span>{statuses[l.status]}</span>
                </span>
              </span>
            </summary>
            <div className="row-detail">
              <pre className="wa-body">{l.messageBody}</pre>
              {l.errorMessage && <p className="incident-note">Error: {l.errorMessage}</p>}
              <p className="muted-sub">Intentos: {l.attempts}</p>
              {l.status !== 'sent' && (
                <button
                  type="button"
                  className="btn-gold-sm"
                  disabled={busy === 'retry' + l.id}
                  onClick={() =>
                    void run('retry' + l.id, async () => {
                      await call(`/api/admin/notifications/${l.id}/retry`, 'POST')
                      return 'Mensaje reenviado'
                    })
                  }
                >
                  Reintentar
                </button>
              )}
            </div>
          </details>
        ))}
        {!shownLogs.length && <p className="empty-state">{logs.length ? 'Ningún mensaje con este filtro' : 'Aún no hay mensajes'}</p>}
        {shownLogs.length > logLimit && (
          <button type="button" className="secondary-action load-more" onClick={() => setLogLimit(n => n + 20)}>
            Ver 20 más ({shownLogs.length - logLimit} restantes)
          </button>
        )}
      </div>
    </div>
  )
}
