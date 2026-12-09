import { useEffect, useState } from 'react'
import type { FormEvent } from 'react'
import { formatSlot12, formatDateShort, formatTime12 } from '../../shared/format'
import type { TableDetail } from '../reception/types'

const actionLabels: Record<string, string> = {
  aceptar_cotizacion: 'Aceptó una cotización',
  actualizar_configuracion: 'Cambió la configuración',
  agregar_mesa: 'Agregó una mesa',
  alta_manual: 'Creó una reservación',
  alta_manual_pagada: 'Creó una reservación pagada',
  cambiar_mesas: 'Cambió de mesa',
  cobro_manual: 'Registró un cobro manual',
  configurar_whatsapp: 'Cambió WhatsApp',
  crear_bloqueo: 'Bloqueó mesas',
  crear_evento: 'Creó un evento',
  crear_usuario: 'Creó un usuario',
  editar_carta: 'Editó la carta',
  editar_evento: 'Editó un evento',
  editar_mesa: 'Editó una mesa',
  editar_reservacion: 'Editó una reservación',
  editar_usuario: 'Editó un usuario',
  eliminar_bloqueo: 'Quitó un bloqueo',
  eliminar_evento: 'Eliminó un evento',
  eliminar_mesa: 'Eliminó una mesa',
  eliminar_reservacion: 'Eliminó una reservación',
  ocultar_evento: 'Ocultó un evento',
  pago_demo: 'Pagó con el pago de prueba',
  publicar_evento: 'Publicó un evento',
  registrar_entrada_qr: 'Registró la entrada con QR',
  registrar_llegada: 'Registró la llegada',
  reprogramar: 'Reprogramó una reservación',
  reembolso: 'Emitió un reembolso',
}

type AdminConfigPayload = {
  config: {
    tarifa: number
    vigenciaMinutos: number
    horarios: string[]
    politica: string
    direccion: string
    telefonos: string
    instagram: string
    whatsappTelefono: string
    stripeActivo: boolean
    webhookActivo: boolean
  }
  mesas: TableDetail[]
  usuarios: {
    id: number
    usuario: string
    nombre: string
    rol: 'dueno' | 'recepcion'
    puedeCobroManual: boolean
    activo: boolean
    creadoEn: string
  }[]
  auditoria: {
    id: number
    actor: string
    accion: string
    referencia: string
    detalle: string
    fecha: string
  }[]
}

export function SettingsAdmin({
  currentUser,
  onChanged,
}: {
  currentUser?: string
  onChanged?: () => Promise<void>
}) {
  const [data, setData] = useState<AdminConfigPayload>()
  const [busy, setBusy] = useState(false)
  const [msg, setMsg] = useState('')
  const [err, setErr] = useState('')

  // General config fields
  const [tarifa, setTarifa] = useState(100)
  const [vigencia, setVigencia] = useState(15)
  const [horariosText, setHorariosText] = useState('13:00, 15:00, 17:00, 19:00, 21:00')
  const [newHour, setNewHour] = useState('')
  const hourList = horariosText.split(/[\s,;]+/).map(x => x.trim()).filter(Boolean)
  const [politica, setPolitica] = useState('')
  const [direccion, setDireccion] = useState('')
  const [telefonos, setTelefonos] = useState('')
  const [instagram, setInstagram] = useState('')
  const [whatsapp, setWhatsapp] = useState('')

  // New table

  // New user
  const [newUsername, setNewUsername] = useState('')
  const [newName, setNewName] = useState('')
  const [newRole, setNewRole] = useState<'recepcion' | 'dueno'>('recepcion')
  const [newManual, setNewManual] = useState(false)
  const [newPassword, setNewPassword] = useState('')

  async function load() {
    try {
      const r = await fetch('/api/admin/configuracion', { cache: 'no-store' })
      if (!r.ok) throw Error('No se pudo cargar la configuración.')
      const d: AdminConfigPayload = await r.json()
      setData(d)
      setTarifa(d.config.tarifa)
      setVigencia(d.config.vigenciaMinutos)
      setHorariosText(d.config.horarios.join(', '))
      setPolitica(d.config.politica)
      setDireccion(d.config.direccion)
      setTelefonos(d.config.telefonos)
      setInstagram(d.config.instagram)
      setWhatsapp(d.config.whatsappTelefono)
      setErr('')
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'Error al cargar configuración.')
    }
  }

  useEffect(() => {
    void load()
  }, [])

  async function saveConfig(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setMsg('')
    setErr('')
    try {
      const horarios = horariosText
        .split(/[\s,;]+/)
        .map(s => s.trim())
        .filter(Boolean)
      const res = await fetch('/api/admin/configuracion', {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          tarifa: Number(tarifa),
          vigenciaMinutos: Number(vigencia),
          horarios,
          politica,
          direccion,
          telefonos,
          instagram,
          whatsappTelefono: whatsapp,
        }),
      })
      const body = await res.json().catch(() => ({}))
      if (!res.ok) throw new Error(body.error || 'No se pudo guardar la configuración.')
      setMsg('Configuración general actualizada.')
      await load()
      await onChanged?.()
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'Error al guardar configuración.')
    } finally {
      setBusy(false)
    }
  }

  async function createUser(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setMsg('')
    setErr('')
    try {
      const res = await fetch('/api/admin/usuarios', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          usuario: newUsername,
          nombre: newName,
          rol: newRole,
          puedeCobroManual: newRole === 'dueno' ? true : newManual,
          contrasena: newPassword,
        }),
      })
      const body = await res.json().catch(() => ({}))
      if (!res.ok) throw new Error(body.error || 'No se pudo crear el usuario.')
      setNewUsername('')
      setNewName('')
      setNewPassword('')
      setNewManual(false)
      setMsg(`Usuario @${body.usuario} creado.`)
      await load()
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'Error al crear usuario.')
    } finally {
      setBusy(false)
    }
  }

  async function updateUser(
    u: AdminConfigPayload['usuarios'][number],
    patch: Partial<AdminConfigPayload['usuarios'][number]> & { contrasena?: string }
  ) {
    setBusy(true)
    setMsg('')
    setErr('')
    try {
      const res = await fetch(`/api/admin/usuarios/${u.id}`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          nombre: patch.nombre ?? u.nombre,
          rol: patch.rol ?? u.rol,
          puedeCobroManual: patch.puedeCobroManual ?? u.puedeCobroManual,
          activo: patch.activo ?? u.activo,
          contrasena: patch.contrasena || '',
        }),
      })
      const body = await res.json().catch(() => ({}))
      if (!res.ok) throw new Error(body.error || 'No se pudo actualizar el usuario.')
      setMsg(`Permisos de @${u.usuario} actualizados.`)
      await load()
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'Error al actualizar usuario.')
    } finally {
      setBusy(false)
    }
  }

  if (!data) return <p className="muted-sub">Cargando configuración…</p>

  return (
    <div className="admin-stack">
      {msg && <p role="status">{msg}</p>}
      {err && <p role="alert" className="incident-note">{err}</p>}

      <div className="section-head">
        <div>
          <h2>Reservaciones y contacto</h2>
          <p className="muted-sub">
            Los cambios se ven al momento en la página pública
          </p>
        </div>
      </div>

      <form className="panel-card admin-grid-form" onSubmit={saveConfig}>
        <label>
          Tarifa por mesa (MXN)
          <input
            type="number"
            min={1}
            max={50000}
            required
            value={tarifa}
            onChange={e => setTarifa(Number(e.target.value))}
          />
        </label>
        <label>
          Vigencia de apartado (minutos)
          <input
            type="number"
            min={1}
            max={60}
            required
            value={vigencia}
            onChange={e => setVigencia(Number(e.target.value))}
          />
        </label>
        <div className="full-span hours-field">
          <span className="field-label">Horarios de reservación</span>
          <div className="hour-chips">
            {hourList.map(h => (
              <span key={h} className="hour-chip">
                {formatSlot12(h)}
                <button
                  type="button"
                  aria-label={`Quitar ${formatSlot12(h)}`}
                  onClick={() => setHorariosText(hourList.filter(x => x !== h).join(', '))}
                >
                  <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" aria-hidden="true"><path d="M6 6l12 12M18 6 6 18" /></svg>
                </button>
              </span>
            ))}
            <span className="hour-add">
              <input type="time" step={900} aria-label="Nuevo horario" value={newHour} onChange={e => setNewHour(e.target.value)} />
              <button
                type="button"
                className="secondary-action"
                disabled={!newHour || hourList.includes(newHour)}
                onClick={() => {
                  setHorariosText([...hourList, newHour].sort().join(', '))
                  setNewHour('')
                }}
              >
                Agregar
              </button>
            </span>
          </div>
        </div>
        <label className="full-span">
          Política de apartado y cancelación
          <textarea required maxLength={500} value={politica} onChange={e => setPolitica(e.target.value)} />
        </label>
        <label className="full-span">
          Dirección del restaurante
          <input required maxLength={200} value={direccion} onChange={e => setDireccion(e.target.value)} />
        </label>
        <label className="full-span">
          Teléfonos de contacto (sepáralos con «·»)
          <input required maxLength={160} value={telefonos} onChange={e => setTelefonos(e.target.value)} />
        </label>
        <label>
          Instagram
          <input required maxLength={60} value={instagram} onChange={e => setInstagram(e.target.value)} />
        </label>
        <p className="muted-sub full-span">
          El número del bot y quién recibe los avisos se cambian en WhatsApp. Mesas y zonas, en Plano del salón
        </p>
        <div className="full-span admin-inline-row">
          <button type="submit" className="btn-gold" disabled={busy}>
            {busy ? 'Guardando…' : 'Guardar configuración'}
          </button>
        </div>
      </form>

      <div className="panel-card pay-status">
        <span className={`status-pill ${data.config.stripeActivo ? 'status-confirmada' : 'status-apartado'}`}>
          <span className="status-dot" aria-hidden="true" />
          Pagos con tarjeta: {data.config.stripeActivo ? 'activos en modo de prueba' : 'sin configurar'}
        </span>
        <span className="muted-sub">
          {data.config.webhookActivo
            ? 'Stripe confirma los pagos automáticamente'
            : 'Falta STRIPE_WEBHOOK_SECRET en el servidor: los pagos se confirman al volver el cliente a la página'}
        </span>
      </div>

      <div className="section-head">
        <div>
          <h2>Usuarios y permisos del panel</h2>
          <p className="muted-sub">
            Control de roles (Dueño / Recepción) y permiso de cobro manual
          </p>
        </div>
      </div>

      <div className="panel-card">
        <div className="table-wrap" style={{ marginBottom: 16 }}>
          <table className="data-table">
            <thead>
              <tr>
                <th>Usuario</th>
                <th>Rol</th>
                <th>Cobro manual</th>
                <th>Estado</th>
                <th>Acciones</th>
              </tr>
            </thead>
            <tbody>
              {data.usuarios.map(u => {
                const isSelf = u.usuario === currentUser
                return (
                  <tr key={u.id}>
                    <td data-label="Usuario">
                      <strong>{u.nombre}</strong>
                      <div className="muted-sub">@{u.usuario}</div>
                    </td>
                    <td data-label="Rol">
                      <select
                        disabled={busy || isSelf}
                        value={u.rol}
                        onChange={e =>
                          void updateUser(u, { rol: e.target.value as 'dueno' | 'recepcion' })
                        }
                      >
                        <option value="dueno">Dueño</option>
                        <option value="recepcion">Recepción</option>
                      </select>
                    </td>
                    <td data-label="Cobro manual">
                      <label className="inline-check">
                        <input
                          type="checkbox"
                          disabled={busy || u.rol === 'dueno'}
                          checked={u.rol === 'dueno' || u.puedeCobroManual}
                          onChange={e =>
                            void updateUser(u, { puedeCobroManual: e.target.checked })
                          }
                        />
                        <span>{u.rol === 'dueno' || u.puedeCobroManual ? 'Permitido' : 'Sin permiso'}</span>
                      </label>
                    </td>
                    <td data-label="Estado">
                      {u.activo ? 'Activo' : 'Suspendido'}
                    </td>
                    <td data-label="Acciones">
                      <div className="admin-inline-row">
                        <button
                          type="button"
                          className="secondary-action"
                          disabled={busy || isSelf}
                          onClick={() => void updateUser(u, { activo: !u.activo })}
                        >
                          {u.activo ? 'Desactivar' : 'Reactivar'}
                        </button>
                        <button
                          type="button"
                          className="secondary-action"
                          disabled={busy}
                          onClick={() => {
                            const pass = prompt(`Nueva contraseña para @${u.usuario} (mínimo 8 caracteres):`)
                            if (pass) void updateUser(u, { contrasena: pass })
                          }}
                        >
                          Cambiar clave
                        </button>
                      </div>
                    </td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </div>

        <form className="admin-grid-form" onSubmit={createUser}>
          <h3 className="full-span">Crear usuario</h3>
          <label>
            Usuario (minúsculas)
            <input
              required
              pattern="[a-z0-9._-]{3,32}"
              placeholder="hostess"
              value={newUsername}
              onChange={e => setNewUsername(e.target.value.toLowerCase())}
            />
          </label>
          <label>
            Nombre visible
            <input required maxLength={80} value={newName} onChange={e => setNewName(e.target.value)} />
          </label>
          <label>
            Rol
            <select value={newRole} onChange={e => setNewRole(e.target.value as 'dueno' | 'recepcion')}>
              <option value="recepcion">Recepción</option>
              <option value="dueno">Dueño</option>
            </select>
          </label>
          <label>
            Contraseña (mínimo 8 caracteres)
            <input
              type="password"
              required
              minLength={8}
              value={newPassword}
              onChange={e => setNewPassword(e.target.value)}
            />
          </label>
          {newRole === 'recepcion' && (
            <label className="inline-check full-span">
              <input
                type="checkbox"
                checked={newManual}
                onChange={e => setNewManual(e.target.checked)}
              />
              <span>Permitir registrar cobros manuales desde recepción</span>
            </label>
          )}
          <div className="full-span">
            <button type="submit" className="btn-gold" disabled={busy}>
              Crear usuario
            </button>
          </div>
        </form>
      </div>

      <div className="section-head">
        <div>
          <h2>Bitácora</h2>
          <p className="muted-sub">Quién cambió qué y cuándo</p>
        </div>
      </div>

      {data.auditoria.length ? (
        <div className="table-wrap">
          <table className="data-table">
            <thead>
              <tr>
                <th>Fecha</th>
                <th>Quién</th>
                <th>Qué hizo</th>
                <th>Sobre</th>
              </tr>
            </thead>
            <tbody>
              {data.auditoria.map(a => (
                <tr key={a.id}>
                  <td data-label="Fecha">
                    {formatDateShort(a.fecha)} · {formatTime12(a.fecha)}
                  </td>
                  <td data-label="Quién">{a.actor === 'cliente' ? 'Cliente' : '@' + a.actor}</td>
                  <td data-label="Qué hizo">{actionLabels[a.accion] || a.accion.replace(/_/g, ' ')}</td>
                  <td data-label="Sobre">
                    {a.detalle || '—'}
                    <div className="pay-ref" title={a.referencia}>
                      {/^[0-9a-f-]{36}$/.test(a.referencia) ? 'Folio ' + a.referencia.slice(0, 8).toUpperCase() : a.referencia}
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      ) : (
        <p className="empty-state">Aún no hay movimientos</p>
      )}
    </div>
  )
}
