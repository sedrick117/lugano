export const columns=['Fecha','Reservaciones','Confirmadas','Comensales confirmados','Comensales atendidos','Minutos de mesas reservados','Minutos de mesas disponibles','Ocupación','Cobros aprobados','Ingresos (MXN)']
export type DailyRow=[string,number,number,number,number,number,number,number,number,number]

function save(blob:Blob,name:string){
  const url=URL.createObjectURL(blob)
  const link=document.createElement('a')
  link.href=url;link.download=name;link.click()
  setTimeout(()=>URL.revokeObjectURL(url),1000)
}
export function exportCsv(days:DailyRow[],period:string){
  const rows=[columns,...days.map(r=>r.map((value,i)=>i===7?(Number(value)*100).toFixed(1)+'%':value))]
  const csv=rows.map(row=>row.map(v=>'"'+String(v).replaceAll('"','""')+'"').join(',')).join('\r\n')
  save(new Blob(['\uFEFF'+csv],{type:'text/csv;charset=utf-8'}),'Lugano-'+period+'.csv')
}
export async function exportExcel(days:DailyRow[],period:string){
  const {Workbook}=await import('exceljs')
  const book=new Workbook()
  const money='"$"#,##0.00'
  const sum=(i:number)=>days.reduce((a,r)=>a+Number(r[i]),0)
  const sheets=[
    {name:'Resumen',headers:['Indicador','Total'],widths:[38,24],rows:[
      ['Periodo',period],['Ingresos por fecha de cobro',sum(9)],['Cobros aprobados',sum(8)],['Reservaciones por fecha de visita',sum(1)],['Confirmadas',sum(2)],['Comensales confirmados',sum(3)],['Comensales atendidos (llegada)',sum(4)],['Ocupación',sum(6)?sum(5)/sum(6):0]]},
    {name:'Por día',headers:columns,widths:[16,17,16,24,24,29,30,16,20,22],rows:days}
  ]
  for(const spec of sheets){
    const ws=book.addWorksheet(spec.name,{views:[{state:'frozen',ySplit:3,showGridLines:false}]})
    ws.columns=spec.widths.map(width=>({width}))
    ws.mergeCells(1,1,1,spec.headers.length)
    const title=ws.getCell('A1');title.value='Lugano  /  '+spec.name
    title.font={name:'Georgia',size:18,bold:true,color:{argb:'FFFFFFFF'}}
    title.fill={type:'pattern',pattern:'solid',fgColor:{argb:'FF141925'}};ws.getRow(1).height=36
    ws.getCell('A2').value=period;ws.getRow(2).height=22
    ws.addRow(spec.headers).eachCell(c=>{c.font={bold:true,color:{argb:'FF141925'}};c.fill={type:'pattern',pattern:'solid',fgColor:{argb:'FFD2AE65'}}})
    ws.getRow(3).height=27
    for(const values of spec.rows){const row=ws.addRow(values);row.height=22;row.eachCell(c=>{c.alignment={vertical:'middle',indent:1};if(row.number%2===0)c.fill={type:'pattern',pattern:'solid',fgColor:{argb:'FFF6F1E7'}}})}
    if(spec.name==='Por día'){ws.autoFilter='A3:J3';ws.getColumn(8).numFmt='0.0%';ws.getColumn(10).numFmt=money}
    else {ws.getCell('B5').numFmt=money;ws.getCell('B11').numFmt='0.0%'}
  }
  const bytes=await book.xlsx.writeBuffer()
  save(new Blob([new Uint8Array(bytes)],{type:'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet'}),'Lugano-'+period+'.xlsx')
}
