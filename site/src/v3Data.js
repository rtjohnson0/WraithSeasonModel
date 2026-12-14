import {compareV3Strength} from './v3Score.js'
export const V3_POLICY='v3-opportunity-v1'
export function v3Report(site){return site?.v3?.policy===V3_POLICY?site.v3:null}
export function v3Rows(report,kind='props',scope='all',date='ALL'){
 const rows=kind==='combos'?report?.combos:report?.props
 return (Array.isArray(rows)?rows:[]).filter(r=>r?.entry&&(scope!=='main'||r.entry.tier==='PAPER')&&(date==='ALL'||r.entry.date===date))
}
export function v3Summary(rows=[]){const valid=rows.filter(r=>['WIN','LOSS'].includes(r.result)&&Number.isFinite(r.actual));const wins=valid.filter(r=>r.result==='WIN').length;return {wins,losses:valid.length-wins,n:valid.length,rate:valid.length?wins/valid.length:null,pending:rows.filter(r=>['PENDING','REVIEW'].includes(r.result)).length,pushes:rows.filter(r=>r.result==='PUSH').length}}
export function v3Dates(report){return [...new Set([...(report?.props||[]).map(r=>r.entry?.date),...(report?.combos||[]).map(r=>r.entry?.date),...(report?.games||[]).map(r=>r.date)].filter(Boolean))].sort().reverse()}
export function filterV3Rows(rows,{stat='all',side='all',query='',outcome='all'}={}){const q=query.trim().toLowerCase();return rows.filter(r=>(stat==='all'||r.entry.stat===stat)&&(side==='all'||r.entry.side===side)&&(outcome==='all'||r.result===outcome)&&(!q||`${r.entry.player} ${r.entry.team}`.toLowerCase().includes(q)))}
export function groupV3Rows(rows,games=[]){const indexed=new Map(games.map(g=>[String(g.id),g]));const groups=new Map();for(const row of rows){const p=row.entry,g=indexed.get(String(p.game_id)),key=`${p.date}/${p.game_id}`;if(!groups.has(key))groups.set(key,{key,date:p.date,tip:p.tip,matchup:g?`${g.away} @ ${g.home}`:p.matchup||`Game ${p.game_id}`,rows:[]});groups.get(key).rows.push(row)}return [...groups.values()].sort((a,b)=>b.date.localeCompare(a.date)||((Date.parse(a.tip)||Infinity)-(Date.parse(b.tip)||Infinity))||a.key.localeCompare(b.key)).map(g=>({...g,rows:g.rows.sort((a,b)=>(a.entry.tier==='PAPER'?0:1)-(b.entry.tier==='PAPER'?0:1)||compareV3Strength(a,b))}))}

// This is display curation, independent of immutable forecast/record selection.
// Main paper classifications remain as captured. Extra risk ideas are capped
// per game/day and player, selected without ever reading results or actuals.
export function v3BoardRows(report,kind='props',scope='main',date='ALL'){
 if(scope==='main')return v3Rows(report,kind,'main',date)
 const candidates=v3Rows(report,kind,'all',date).filter(r=>r.entry.tier!=='PAPER').sort(compareV3Strength)
 const used=new Map(),players=new Set()
 return candidates.filter(r=>{const p=r.entry,key=`${p.date}/${p.game_id}`,player=`${key}/${p.player_id??p.player}`
  if((used.get(key)||0)>=2||players.has(player))return false
  used.set(key,(used.get(key)||0)+1);players.add(player);return true
 })
}
