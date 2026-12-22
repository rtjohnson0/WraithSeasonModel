// Shared by the public build and loader. Never used to publish the private API.
export function dashboardProfile(page,history=false){
  if(page==='home')return 'home'
  if(page==='v3')return history?'v3-history':'v3-board'
  if(page==='v3-record')return history?'v3-history':'v3-record'
  if(page==='players')return 'players'
  return 'core'
}
const rows=(r,k)=>Array.isArray(r?.[k])?r[k]:[]
const dateOf=r=>r?.entry?.date
const completed=r=>['WIN','LOSS','PUSH'].includes(r?.result)&&Number.isFinite(r.actual)
const allDates=r=>[...rows(r,'props').map(dateOf),...rows(r,'combos').map(dateOf),...rows(r,'games').map(g=>g.date)].filter(Boolean).sort()
function boardReport(r){
  if(!r)return r
  const {archive,...current}=r
  const date=allDates(r).at(-1)||r.date
  // The live capture is authoritative for the slate; keep frozen duplicate
  // identities/outcomes for counters, without serializing the same research twice.
  // If no live collection exists, preserve full frozen details for continuity.
  const latest=(kind,live)=>rows(r,kind).filter(x=>dateOf(x)===date).map(x=>Array.isArray(r[live])&&date===r.date?compactRecordRow(x):x)
  return {...current,props:latest('props','liveProps'),combos:latest('combos','liveCombos'),games:rows(r,'games').filter(x=>x.date===date)}
}
function homePayload(site,base){
  const r=site.v3,feed=site.playerResearch
  const people=new Map()
  const add=p=>{if(p?.id&&p.name)people.set(String(p.id),p)}
  for(const p of feed?.players||[])add({id:p.id,name:p.name,team:p.team,position:p.position,active:p.active})
  if(!r)return {...base,playerResearch:{through:feed?.through,players:[...people.values()]}}
  const last=[...rows(r,'props'),...rows(r,'combos')].filter(completed).map(dateOf).filter(Boolean).sort().at(-1)
  const slim=k=>rows(r,k).filter(x=>dateOf(x)===r.date||dateOf(x)===last).map(x=>({entry:{date:x.entry.date,tier:x.entry.tier,player_id:x.entry.player_id,player:x.entry.player,team:x.entry.team},result:x.result,actual:x.actual}))
  // Retain identities of previously covered players for the browser's watchlist.
  for(const x of [...rows(r,'props'),...rows(r,'combos')].sort((a,b)=>String(dateOf(b)).localeCompare(String(dateOf(a))))){
    const e=x?.entry;if(!e)continue
    const id=String(e.player_id||[e.player,e.team].join('/'))
    if(!people.has(id))add({id,name:e.player,team:e.team})
  }
  return {...base,v3:{policy:r.policy,date:r.date,gameBoard:r.gameBoard,props:slim('props'),combos:slim('combos')},playerResearch:{through:feed?.through,players:[...people.values()]}}
}
// Result cards, calibration and recaps need the original entry, outcome and
// market probability, not the enormous repeated per-forecast research trees.
// Full research remains available on the explicit Insights / historical board.
function compactRecordRow(row){
 const {entry,result,actual,actualMinutes,marketOver,blend,shortlistRank,shortlistPolicy,selectionPolicy,revision,variants,reason}=row
 return {entry,result,actual,actualMinutes,marketOver,blend,shortlistRank,shortlistPolicy,selectionPolicy,revision,variants,reason,
  next:row.next?.selectionEvidence?{selectionEvidence:row.next.selectionEvidence}:undefined}
}
function compactPlayerRow(row){
 const a=row.analysis
 return {...compactRecordRow(row),analysis:a?{recent:a.recent,scenarios:a.scenarios,source:a.source?{matchup:a.source.matchup,lineup:a.source.lineup}:undefined}:undefined}
}
function compactResults(report,compact){
 if(!report)return report
 const {archive,props,combos,liveProps,liveCombos,savedProps,savedCombos,...summary}=report
 return {...summary,props:rows(report,'props').map(compact),combos:rows(report,'combos').map(compact),archive:compactResults(archive,compact)}
}
export function dashboardPayloads(site){
  const {v3,playerResearch,...core}=site
  const base={generatedAt:site.generatedAt,sample:site.sample,modelHealth:site.modelHealth}
  return {
    home:homePayload(site,base),
    'v3-board':{...base,v3:boardReport(v3),v3HistoryDeferred:!!v3},
    'v3-history':{...base,v3},
    'v3-record':{...base,v3:compactResults(v3,compactRecordRow),v3RecordSlim:true},
    players:{...base,v3:compactResults(v3,compactPlayerRow),playerResearch},
    core
  }
}
