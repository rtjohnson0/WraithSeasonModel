import {compareV3Strength,wraithModelScore,MAIN_SCORE_FLOOR,LEAN_SCORE_FLOOR} from './v3Score.js'
export const V3_POLICY='v3-opportunity-v1'
export function v3Report(site){return site?.v3?.policy===V3_POLICY?site.v3:null}
export function v3Rows(report,kind='props',scope='all',date='ALL'){
 const rows=kind==='combos'?report?.combos:report?.props
 return (Array.isArray(rows)?rows:[]).filter(r=>r?.entry&&(scope!=='main'||r.entry.tier==='PAPER')&&(scope!=='shortlist'||(r.shortlistPolicy==='first-slate-top15-v1'&&Number.isInteger(r.shortlistRank)&&r.shortlistRank>=1&&r.shortlistRank<=15))&&(date==='ALL'||r.entry.date===date))
}
// A fresh capture, even an empty one, is authoritative for the current slate.
export function v3HasLiveRows(report,kind='props',date='ALL'){
 const live=kind==='combos'?report?.liveCombos:report?.liveProps
 return date===report?.date&&Array.isArray(live)
}
export function v3ResearchRows(report,kind='props',date='ALL'){
 if(v3HasLiveRows(report,kind,date))return (kind==='combos'?report.liveCombos:report.liveProps).filter(r=>r?.entry?.date===date)
 return v3Rows(report,kind,'all',date)
}
export function v3Summary(rows=[]){const valid=rows.filter(r=>['WIN','LOSS'].includes(r.result)&&Number.isFinite(r.actual));const wins=valid.filter(r=>r.result==='WIN').length;return {wins,losses:valid.length-wins,n:valid.length,rate:valid.length?wins/valid.length:null,pending:rows.filter(r=>['PENDING','REVIEW'].includes(r.result)).length,pushes:rows.filter(r=>r.result==='PUSH').length}}
export function v3Dates(report){return [...new Set([...(report?.props||[]).map(r=>r.entry?.date),...(report?.combos||[]).map(r=>r.entry?.date),...(report?.games||[]).map(r=>r.date),...(Array.isArray(report?.liveProps)||Array.isArray(report?.liveCombos)?[report.date]:[])].filter(Boolean))].sort().reverse()}
export function filterV3Rows(rows,{stat='all',side='all',query='',outcome='all'}={}){const terms=query.trim().toLowerCase().split(/\s+/).filter(Boolean);return rows.filter(r=>(stat==='all'||r.entry.stat===stat)&&(side==='all'||r.entry.side===side)&&(outcome==='all'||r.result===outcome)&&terms.every(term=>`${r.entry.player??''} ${r.entry.team??''} ${r.entry.stat??''} ${r.entry.matchup??''}`.toLowerCase().includes(term)))}
export function groupV3Rows(rows,games=[]){const indexed=new Map(games.map(g=>[String(g.id),g]));const groups=new Map();for(const row of rows){const p=row.entry,g=indexed.get(String(p.game_id)),key=`${p.date}/${p.game_id}`;if(!groups.has(key))groups.set(key,{key,date:p.date,tip:p.tip,matchup:g?`${g.away} @ ${g.home}`:p.matchup||`Game ${p.game_id}`,rows:[]});groups.get(key).rows.push(row)}return [...groups.values()].sort((a,b)=>b.date.localeCompare(a.date)||((Date.parse(a.tip)||Infinity)-(Date.parse(b.tip)||Infinity))||a.key.localeCompare(b.key)).map(g=>({...g,rows:g.rows.sort((a,b)=>(a.entry.tier==='PAPER'?0:1)-(b.entry.tier==='PAPER'?0:1)||compareV3Strength(a,b))}))}

// Score eligibility is independent of results and legacy captured tier limits.
// Frozen record scopes keep their original classifications, never backfilled.
export function v3BoardRows(report,kind='props',scope='main',date='ALL'){
 const rows=v3ResearchRows(report,kind,date)
 return rows.filter(r=>{
  const s=wraithModelScore(r)?.value
  if(s==null)return false
  const evidence=r.next?.selectionEvidence
  const rejected=evidence?.mainBlocked===true||(evidence?.support>=100&&evidence?.dates>=7&&evidence?.eligible===false)
  const main=r.entry.tier!=='CHECK'&&!rejected&&s+1e-9>=MAIN_SCORE_FLOOR
  return scope==='main'?main:!main&&s+1e-9>=LEAN_SCORE_FLOOR
 }).sort(compareV3Strength)
}

// Presentation shortlist only. Never consult results or change frozen records.
export function v3FeaturedRows(report,kind='props',scope='main',date='ALL'){
 return v3BoardRows(report,kind,scope,date).slice(0,15)
}
export function v3CompletedDate(report,kind='props'){
 return v3Rows(report,kind).filter(r=>['WIN','LOSS','PUSH'].includes(r.result)&&Number.isFinite(r.actual)).map(r=>r.entry.date).sort().at(-1)
}

export function v3Revisions(report){const result=[];const seen=new Set();let next=report;while(next&&!seen.has(next)&&result.length<10){seen.add(next);const i=result.length;result.push({id:i===0?'current':i===1?'archive':`archive-${i}`,label:i===0?'Current V3 revision':i===1?'Earlier V3 record':`Initial V3 archive${i>2?' '+i:''}`,report:next});next=next.archive}return result}
export function v3ResultRevision(report){return v3Revisions(report).find(({report:r})=>[...(r.props||[]),...(r.combos||[])].some(x=>['WIN','LOSS','PUSH'].includes(x.result)))?.id||'current'}

// All filtered qualifying rows, not a global shortlist. Sorting is outcome blind.
export function v3GameGroups(rows,games=[]){return groupV3Rows(rows,games).map(g=>({...g,rows:[...g.rows].sort(compareV3Strength)}))}
