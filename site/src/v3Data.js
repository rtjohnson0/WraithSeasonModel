export const V3_POLICY='v3-opportunity-v1'
export function v3Report(site){return site?.v3?.policy===V3_POLICY?site.v3:null}
export function v3Rows(report,kind='props',scope='all',date='ALL'){
 const rows=kind==='combos'?report?.combos:report?.props
 return (Array.isArray(rows)?rows:[]).filter(r=>r?.entry&&(scope!=='main'||r.entry.tier==='PAPER')&&(date==='ALL'||r.entry.date===date))
}
export function v3Summary(rows=[]){const valid=rows.filter(r=>['WIN','LOSS'].includes(r.result)&&Number.isFinite(r.actual));const wins=valid.filter(r=>r.result==='WIN').length;return {wins,losses:valid.length-wins,n:valid.length,rate:valid.length?wins/valid.length:null,pending:rows.filter(r=>['PENDING','REVIEW'].includes(r.result)).length,pushes:rows.filter(r=>r.result==='PUSH').length}}
