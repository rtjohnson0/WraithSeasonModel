// Compare only paired scores inside one frozen ledger revision and metric.
const workload=[
 ['Persistent workload','workloadComparison'],
 ['Starter absence','starterComparison'],
 ['Conserved rotation','teamWorkloadComparison'],
 ['Learned minutes','learnedMinutesComparison'],
 ['Learned team rotation','learnedTeamComparison'],
 ['Game-script mixture','gameScriptComparison'],
 ['Game-script pooled control','gameScriptControl'],
]
const valid=x=>typeof x==='number'&&Number.isFinite(x)
function pair(label,metric,n,dates,a,b,market=null){
 const covered=Number.isInteger(n)&&n>0&&valid(a)&&valid(b)
 return {label,metric,n:covered?n:0,dates:covered&&Number.isInteger(dates)?dates:0,
  base:covered?a:null,candidate:covered?b:null,market:covered&&valid(market)?market:null,
  result:!covered?'No matched results':b<a-1e-9?'Lower error':b>a+1e-9?'Higher error':'Equal error'}
}
export function revisions(report){
 const rows=[],seen=new Set()
 for(let r=report;r&&typeof r==='object'&&!seen.has(r)&&rows.length<10;r=r.archive){seen.add(r);rows.push(r)}
 return rows
}
export function challengerRows(report){
 const rows=[]
 for(const [label,key] of workload){
  const c=report?.[key]
  rows.push(pair(label,'Minutes MAE',c?.players,c?.dates,c?.incumbentMAE,c?.shadowMAE))
  for(const [scope,name] of [['props/all','Singles'],['combos/all','Combos']]){
   const a=c?.incumbent?.find(x=>x.name===scope),b=c?.shadow?.find(x=>x.name===scope)
   const matched=a?.n===b?.n&&a?.days===b?.days
   rows.push(pair(label+' · '+name,'Log loss',matched?b?.n:0,b?.days,a?.logLoss,b?.logLoss))
  }
 }
 const risk=report?.minuteRiskScores?.find(x=>x.scope==='all')
 rows.push(pair('Minutes uncertainty','CRPS',risk?.n,risk?.dates,risk?.baseCRPS,risk?.candidateCRPS))
 for(const [scope,label] of [['props/all','Singles'],['combos/all','Combos']]){
  const e=report?.ensembleScores?.find(x=>x.scope===scope)
  rows.push(pair('Stat ensemble · '+label,'Log loss',e?.n,e?.dates,e?.baseLoss,e?.testLoss,e?.marketLoss))
 }
 return rows
}
