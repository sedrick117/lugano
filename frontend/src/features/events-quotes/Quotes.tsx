import { useState, useEffect } from 'react'
import type { FormEvent } from 'react'
import { formatDateTime12 } from '../../shared/format'
import './quotes.css'

type Item = {Concepto:string; Cantidad:number; Centavos:number}
type Quote = {ID:string; Cliente:string; Telefono:string; Evento:string; Inicio:string; Estado:string; Personas:number; Conceptos:Item[]}
const pesos = (cents:number) => (cents/100).toLocaleString('es-MX',{style:'currency',currency:'MXN'})
async function request(path:string, method='GET', body?:unknown) {
  const r = await fetch(path,{method,headers:{'Content-Type':'application/json'},body:JSON.stringify(body)})
  if (!r.ok) throw Error((await r.text()).trim() || 'No se pudo completar la operación.')
  return r.json()
}

export function QuoteRequest({onSaved, horarios}:{onSaved?:()=>void; horarios?:string[]}) {
  const [message,setMessage]=useState(''), [busy,setBusy]=useState(false)
  const slots = horarios?.length ? horarios : ['13:00','15:00','17:00','19:00','21:00']
  async function send(e:FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const form=e.currentTarget
    const data=Object.fromEntries(new FormData(form))
    setBusy(true)
    try {
      const id:string=await request('/api/cotizaciones','POST',{...data,Personas:Number(data.Personas)})
      setMessage('Solicitud recibida. Folio '+id+'. Lugano te contactará por teléfono.')
      form.reset();onSaved?.()
    } catch(err){setMessage(String(err))} finally{setBusy(false)}
  }
  return <details className="quote-request"><summary>Solicitar cotización</summary><form className="quote-form" onSubmit={send}>
    <label>Nombre de contacto<input name="Cliente" required maxLength={80} autoComplete="name"/></label>
    <label>Teléfono<input type="tel" name="Telefono" required pattern="([0-9]{10}|\+[1-9][0-9]{7,14})" placeholder="10 dígitos o +código de país"/></label>
    <label>Nombre del evento<input name="Evento" required maxLength={100} placeholder="Ej. Cena de aniversario"/></label>
    <label>Comensales<input type="number" name="Personas" min="1" max="24" defaultValue="4" required/></label>
    <label>Fecha<input type="date" name="Fecha" required/></label><label>Turno<select name="Hora">{slots.map(h=><option key={h}>{h}</option>)}</select></label>
    <button disabled={busy}>Enviar solicitud</button><p role="status">{message}</p>
  </form></details>
}
function Editor({q,onSaved}:{q:Quote;onSaved:()=>void}) {
 const [items,setItems]=useState<Item[]>(q.Conceptos.length?q.Conceptos:[{Concepto:'',Cantidad:1,Centavos:0}])
 const [busy,setBusy]=useState(false),[message,setMessage]=useState('')
 const path='/api/admin/cotizaciones/'+q.ID
 const dirty=JSON.stringify(items)!==JSON.stringify(q.Conceptos)
 function change(index:number,patch:Partial<Item>){setItems(items.map((item,i)=>i===index?{...item,...patch}:item))}
 async function submit(accept:boolean){
  setBusy(true);setMessage('')
  try{await request(path+(accept?'/aceptar':''),accept?'POST':'PUT',accept?undefined:items);onSaved();setMessage(accept?'Evento creado en la agenda.':'Conceptos guardados.')}catch(err){setMessage(String(err))}finally{setBusy(false)}
 }
 return <details className="panel-card quote-card"><summary><strong>{q.Evento}</strong> · {q.Cliente}<span>{q.Estado}</span></summary>
 <p>{formatDateTime12(q.Inicio)} · {q.Personas} personas · {q.Telefono}</p>
 <form onSubmit={e=>{e.preventDefault();void submit(false)}}>
 <fieldset disabled={busy || q.Estado==='aceptada'}>
 {items.map((item,i)=><div className="quote-item" key={i}><label>Concepto<input required maxLength={90} value={item.Concepto} onChange={e=>change(i,{Concepto:e.target.value})}/></label>
 <label>Cantidad<input type="number" min="1" max="10000" required value={item.Cantidad||''} onChange={e=>change(i,{Cantidad:Number(e.target.value)})}/></label>
 <label>Precio MXN<input type="number" step=".01" min=".01" max="1000000" required value={item.Centavos/100 || ''} onChange={e=>change(i,{Centavos:Math.round(Number(e.target.value)*100)})}/></label>
 <button type="button" disabled={items.length===1} aria-label={'Quitar concepto '+(i+1)} onClick={()=>setItems(items.filter((_,j)=>j!==i))}>Quitar</button></div>)}
 {q.Estado!=='aceptada' && <button type="button" disabled={items.length>=30} onClick={()=>setItems([...items,{Concepto:'',Cantidad:1,Centavos:0}])}>Añadir concepto</button>}
 </fieldset>
 <p><strong>Total {pesos(items.reduce((a,i)=>a+i.Cantidad*i.Centavos,0))} MXN</strong></p>
 <div className="period-controls">{q.Estado!=='aceptada' && <button disabled={busy||!dirty}>Guardar cotización</button>}
 {q.Estado!=='solicitada' && !dirty && <a className="secondary-btn" href={path+'/pdf'}>Descargar PDF</a>}
 {q.Estado==='cotizada' && <button type="button" disabled={busy||dirty} onClick={()=>void submit(true)}>Aceptar y bloquear mesas</button>}</div><p role="status">{message}</p></form></details>
}
export function Quotes(){
 const [rows,setRows]=useState<Quote[]>([]),[error,setError]=useState('')
 async function load(){try{setRows((await request('/api/admin/cotizaciones'))||[]);setError('')}catch(e){setError(String(e))}}
 useEffect(()=>{void load()},[])
 return <section><div className="section-head"><div><h2>Solicitudes</h2><p className="muted-sub">Llegan desde «Cotizar un evento privado» en la página pública</p></div></div>
 {error&&<p role="alert">{error}</p>}{!rows.length&&!error&&<div className="empty-state"><p>Aún no llegan solicitudes. Cuando un cliente pida cotizar un evento privado, aparece aquí con su fecha, número de invitados y contacto</p><a className="link-action" href="/#eventos" target="_blank" rel="noreferrer">Ver el formulario público</a></div>}
 {rows.map(q=><Editor key={q.ID} q={q} onSaved={load}/>)}</section>
}
