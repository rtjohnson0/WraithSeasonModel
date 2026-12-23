import {compareV3Strength,wraithModelScore,MAIN_SCORE_FLOOR,LEAN_SCORE_FLOOR} from './v3Score.js'
import {priceContext,orderMatchup} from './v3Presentation.js'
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
// A static site can outlive a quote. Reclassify against the actual browser
// clock without touching original capture timestamps or the frozen record.
export function partitionV3LiveReport(report,now){
 if(!report||!Number.isFinite(now))return report
 const next={...report}
 for(const [live,saved] of [['liveProps','savedProps'],['liveCombos','savedCombos']]){
  if(!Array.isArray(report[live]))continue
  const fresh=[],expired=[]
  const open=r=>r?.entry?.date===report.date&&Date.parse(r.entry.tip)>now
  for(const r of report[saved]||[])if(open(r))expired.push(r)
  for(const r of report[live]){
   if(!open(r))continue
   const q=Date.parse(r.entry.quote_at),u=Date.parse(r.entry.source_updated_at)
   if(Number.isFinite(q)&&Number.isFinite(u)&&q<=now&&u<=now&&now-q<=1800000&&now-u<=21600000)fresh.push(r)
   else expired.push(r)
  }
  next[live]=fresh;next[saved]=expired
 }
 return next
}
// The funnel assigns a single first blocking reason per row; it is not a
// second selection policy and reports even games without a qualified pick.
export function v3SelectionFunnel(rows){
 const counts={total:rows.length,main:0,check:0,price:0,workload:0,evidence:0,score:0}
 for(const r of rows){
  const ev=r.next?.selectionEvidence,s=wraithModelScore(r)?.value
  if(r.entry.tier==='CHECK'){counts.check++;continue}
  if(ev?.overlap){counts.evidence++;continue}
  if(ev?.mainBlocked===true||(ev?.support>=100&&ev?.dates>=7&&ev?.eligible===false)){
   const reason=ev?.guardReason||''
   if(/workload/i.test(reason))counts.workload++
   else if(/matched forward/i.test(reason))counts.evidence++
   else if(/price/i.test(reason))counts.price++
   else counts.evidence++
  }else if(s==null||s+1e-9<MAIN_SCORE_FLOOR)counts.score++
  else counts.main++
 }
 return counts
}
// Saved same-day forecasts never participate in current qualification or results.
export function v3SavedRows(report,kind='props',date='ALL'){
 if(!v3HasLiveRows(report,kind,date))return []
 const rows=kind==='combos'?report.savedCombos:report.savedProps
 return (Array.isArray(rows)?rows:[]).filter(r=>r?.entry?.date===date)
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
  const rejected=evidence?.overlap!=null||evidence?.mainBlocked===true||(evidence?.support>=100&&evidence?.dates>=7&&evidence?.eligible===false)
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

 // Current-slate coverage is presentation only: retain every main row, then
 // offer up to two separately labeled secondary candidates per sparse matchup.
 // Never promote CHECK, missing prices, negative conservative edge or stale records.
 export function v3CoverageGroups(report,kind,date,mainRows,order='balanced'){
  const games=report?.gameBoard?.date===date?(report.gameBoard.games||[]):[]
  const groups=v3GameGroups(mainRows,games).map(g=>({...g,secondary:[],watchlist:[],researchOnly:[]}))
  if(!v3HasLiveRows(report,kind,date))return groups
  const byKey=new Map(groups.map(g=>[g.key,g]))
  const capture=Date.parse(report.liveAt)
  const open=tip=>!Number.isFinite(capture)||!Number.isFinite(Date.parse(tip))||Date.parse(tip)>capture
  const ensure=g=>{if(!byKey.has(g.key)){const added={...g,rows:[],secondary:[],watchlist:[],researchOnly:[]};groups.push(added);byKey.set(g.key,added)}return byKey.get(g.key)}
  // Include schedule-only games and every matchup actually present in the fresh capture.
  for(const g of games)if(g.id!=null&&open(g.tip))ensure({key:date+'/'+g.id,date,tip:g.tip,matchup:g.away+' @ '+g.home})
  for(const g of v3GameGroups(v3ResearchRows(report,kind,date),games))if(open(g.tip))ensure(g)
  for(const g of v3GameGroups(v3BoardRows(report,kind,'leans',date),games)){
   if(!open(g.tip))continue
   const target=ensure(g),seen=new Set(target.rows.map(r=>r.entry.player_id??r.entry.player))
   const ranked=orderMatchup(g.rows,order).sort((a,b)=>Number(b.next?.selectionEvidence?.adaptive?.qualified===true)-Number(a.next?.selectionEvidence?.adaptive?.qualified===true))
   for(const row of ranked){
    if(target.rows.length+target.secondary.length>=2)break
    const p=row.entry,player=p.player_id??p.player,edge=priceContext(row).edge,evidence=row.next?.selectionEvidence
    if(evidence?.overlap||p.tier!=='LEAN'||player==null||seen.has(player)||!(edge>0)||!Number.isFinite(evidence?.edge)||evidence.edge<0)continue
    target.secondary.push(row);seen.add(player)
   }
  }
  // Watchlist is NOT a third qualification rule. Only fresh, priced, distinct
  // positive-point-estimate candidates enter this separate research bucket.
  // Never use actual results or substitute frozen records.
  for(const g of v3GameGroups(v3ResearchRows(report,kind,date),games)){
   if(!open(g.tip))continue
   const target=ensure(g),seen=new Set([...target.rows,...target.secondary].map(r=>r.entry.player_id??r.entry.player))
   if(target.rows.length+target.secondary.length>=4)continue
   for(const row of orderMatchup(g.rows,'value')){
    const p=row.entry,id=p.player_id??p.player,score=wraithModelScore(row)?.value
    if(target.watchlist.length>=2||target.rows.length+target.secondary.length+target.watchlist.length>=4)break
    if(p.tier==='CHECK'||id==null||seen.has(id)||!(score>=LEAN_SCORE_FLOOR)||!(priceContext(row).edge>0))continue
    target.watchlist.push(row);seen.add(id)
   }
  }
  for(const g of v3GameGroups(v3ResearchRows(report,kind,date),games)){
   if(!open(g.tip))continue
   const target=ensure(g)
   const seen=new Set([...target.rows,...target.secondary,...target.watchlist].map(r=>r.entry.player_id??r.entry.player))
   // Fill missing visible research slots, not picks, with independent player
   // projections. Negative/unknown edges are disclosed and never promoted.
   for(const r of g.rows){
    if(target.rows.length+target.secondary.length+target.watchlist.length+target.researchOnly.length>=2)break
    const id=r.entry.player_id??r.entry.player
    if(r.entry.tier==='CHECK'||id==null||seen.has(id)||wraithModelScore(r)==null||priceContext(r).edge==null)continue
    target.researchOnly.push(r);seen.add(id)
   }
  }
  return groups.sort((a,b)=>((Date.parse(a.tip)||Infinity)-(Date.parse(b.tip)||Infinity))||a.key.localeCompare(b.key))
 }


// Saved quotes join their actual matchup for navigation, never its qualifying rows.
export function v3MergeSavedGroups(groups,saved,games=[]){
 const byKey=new Map(groups.map(g=>[g.key,{...g,saved:[]}]))
 for(const g of v3GameGroups(saved,games)){
  const existing=byKey.get(g.key)
  if(existing)existing.saved=g.rows
  else byKey.set(g.key,{...g,rows:[],saved:g.rows})
 }
 return [...byKey.values()].sort((a,b)=>b.date.localeCompare(a.date)||((Date.parse(a.tip)||Infinity)-(Date.parse(b.tip)||Infinity))||a.key.localeCompare(b.key))
}
