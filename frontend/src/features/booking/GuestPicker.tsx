export function GuestPicker({count,onChange}:{count:number;onChange:(n:number)=>void}){
 const tables=Math.ceil(count/4)
 return <fieldset className="guest-picker"><legend>¿Cuántas personas vienen?</legend>
  <div className="guest-numbers">{Array.from({length:12},(_,i)=>i+1).map(n=>
   <label key={n}><input type="radio" name="personas" checked={count===n} value={n} onChange={()=>onChange(n)} aria-label={n+' '+(n===1?'persona':'personas')}/><span>{n}</span></label>
  )}</div>
  <p aria-live="polite">{tables} {tables===1?'mesa':'mesas'} · $100 MXN por mesa · <strong>${tables*100} MXN en total</strong></p>
 </fieldset>
}