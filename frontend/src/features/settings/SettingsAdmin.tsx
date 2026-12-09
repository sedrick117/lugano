import { useEffect, useState } from 'react'
import type { FormEvent } from 'react'
import { formatDateShort, formatTime12 } from '../../shared/format'
import type { TableDetail } from '../reception/types'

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
  const [politica, setPolitica] = useState('')
  const [direccion, setDireccion] = useState('')
  const [telefonos, setTelefonos] = useState('')
  const [instagram, setInstagram] = useState('')
  const [whatsapp, setWhatsapp] = useState('')

  // New table
  const [newTableId, setNewTableId] = useState('')
  const [newTableZone, setNewTableZone] = useState('Salón principal')
  const [zoneEdits, setZoneEdits] = useState<Record<number, string>>({})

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
      setZoneEdits(Object.fromEntries(d.mesas.map(m => [m.id, m.zona])))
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

  async function addTable(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setMsg('')
    setErr('')
    try {
      const res = await fetch('/api/admin/mesas', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ id: Number(newTableId), zona: newTableZone }),
      })
      const body = await res.json().catch(() => ({}))
      if (!res.ok) throw new Error(body.error || 'No se pudo agregar la mesa.')
      setNewTableId('')
      setMsg('Mesa agregada al salón.')
      await load()
      await onChanged?.()
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'Error al agregar mesa.')
    } finally {
      setBusy(false)
    }
  }

  async function saveTableZone(id: number) {
    setBusy(true)
    setMsg('')
    setErr('')
    try {
      const res = await fetch(`/api/admin/mesas/${id}`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ zona: zoneEdits[id] || '' }),
      })
      const body = await res.json().catch(() => ({}))
      if (!res.ok) throw new Error(body.error || 'No se pudo actualizar la zona.')
      setMsg(`Zona de Mesa ${id} actualizada.`)
      await load()
      await onChanged?.()
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'Error al actualizar zona.')
    } finally {
      setBusy(false)
    }
  }

  async function removeTable(id: number) {
    if (!confirm(`¿Eliminar Mesa ${id}? Solo es posible si no tiene reservaciones activas.`)) return
    setBusy(true)
    setMsg('')
    setErr('')
    try {
      const res = await fetch(`/api/admin/mesas/${id}`, { method: 'DELETE' })
      const body = await res.json().catch(() => ({}))
      if (!res.ok) throw new Error(body.error || 'No se pudo eliminar la mesa.')
      setMsg(`Mesa ${id} eliminada.`)
      await load()
      await onChanged?.()
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'Error al eliminar mesa.')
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
          <h2>Tarifas, horarios, políticas y contacto</h2>
          <p className="muted-sub">
            Se reflejan inmediatamente en el formulario de reservación y pie del sitio público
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
        <label className="full-span">
          Horarios de turno (24h separados por coma, ej. 13:00, 15:00, 17:00, 19:00, 21:00)
          <input required value={horariosText} onChange={e => setHorariosText(e.target.value)} />
        </label>
        <label className="full-span">
          Política de apartado y cancelación
          <textarea required maxLength={500} value={politica} onChange={e => setPolitica(e.target.value)} />
        </label>
        <label className="full-span">
          Dirección del restaurante
          <input required maxLength={200} value={direccion} onChange={e => setDireccion(e.target.value)} />
        </label>
        <label>
          Teléfonos de contacto
          <input required maxLength={160} value={telefonos} onChange={e => setTelefonos(e.target.value)} />
        </label>
        <label>
          Instagram
          <input required maxLength={60} value={instagram} onChange={e => setInstagram(e.target.value)} />
        </label>
        <label>
          WhatsApp del restaurante (avisos)
          <input maxLength={30} placeholder="+52618..." value={whatsapp} onChange={e => setWhatsapp(e.target.value)} />
        </label>
        <div className="full-span admin-inline-row">
          <button type="submit" className="btn-gold" disabled={busy}>
            {busy ? 'Guardando…' : 'Guardar configuración'}
          </button>
          <span className="muted-sub">
            Stripe Checkout: {data.config.stripeActivo ? 'Activo (prueba)' : 'Pendiente'} · Webhook:{' '}
            {data.config.webhookActivo ? 'Secreto configurado' : 'Sin STRIPE_WEBHOOK_SECRET en .env'}
          </span>
        </div>
      </form>

      <div className="section-head">
        <div>
          <h2>Mesas y zonas del salón</h2>
          <p className="muted-sub">{data.mesas.length} mesas configuradas</p>
        </div>
      </div>

      <div className="panel-card">
        <div className="modules-list" style={{ marginBottom: 16 }}>
          {data.mesas.map(m => (
            <div key={m.id} className="module-row">
              <strong>Mesa {m.id}</strong>
              <div className="admin-inline-row">
                <input
                  aria-label={`Zona de mesa ${m.id}`}
                  value={zoneEdits[m.id] ?? m.zona}
                  onChange={e => setZoneEdits(prev => ({ ...prev, [m.id]: e.target.value }))}
                />
                <button
                  type="button"
                  className="secondary-action"
                  disabled={busy}
                  onClick={() => void saveTableZone(m.id)}
                >
                  Guardar zona
                </button>
                <button
                  type="button"
                  className="danger-action"
                  disabled={busy || data.mesas.length <= 1}
                  onClick={() => void removeTable(m.id)}
                >
                  Quitar
                </button>
              </div>
            </div>
          ))}
        </div>

        <form className="admin-inline-row" onSubmit={addTable}>
          <label>
            Número de mesa
            <input
              type="number"
              min={1}
              max={200}
              required
              placeholder="7"
              value={newTableId}
              onChange={e => setNewTableId(e.target.value)}
            />
          </label>
          <label>
            Zona
            <input
              required
              maxLength={60}
              value={newTableZone}
              onChange={e => setNewTableZone(e.target.value)}
            />
          </label>
          <button type="submit" className="btn-gold" disabled={busy}>
            Agregar mesa
          </button>
        </form>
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
          <h2>Bitácora de auditoría operativa</h2>
          <p className="muted-sub">Últimos movimientos de reservas, pagos, eventos y configuración</p>
        </div>
      </div>

      {data.auditoria.length ? (
        <div className="table-wrap">
          <table className="data-table">
            <thead>
              <tr>
                <th>Fecha</th>
                <th>Usuario</th>
                <th>Acción</th>
                <th>Referencia</th>
                <th>Detalle</th>
              </tr>
            </thead>
            <tbody>
              {data.auditoria.map(a => (
                <tr key={a.id}>
                  <td data-label="Fecha">
                    {formatDateShort(a.fecha)} · {formatTime12(a.fecha)}
                  </td>
                  <td data-label="Usuario">@{a.actor}</td>
                  <td data-label="Acción">{a.accion}</td>
                  <td data-label="Referencia"><code>{a.referencia}</code></td>
                  <td data-label="Detalle">{a.detalle || '—'}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      ) : (
        <p className="empty">Aún no hay movimientos registrados en la bitácora.</p>
      )}
    </div>
  )
}
