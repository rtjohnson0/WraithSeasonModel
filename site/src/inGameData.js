// Only contemporaneous, explicitly captured research fields are allowed.
// Never extrapolate Wraith's pregame probability into a halftime probability.
export function liveFresh(report, now=Date.now(), maxAge=8*60000) {
 if (!report || report.schema!==1 || !Array.isArray(report.plays)) return false
 const captured=Date.parse(report.capturedAt)
 return Number.isFinite(captured) && captured<=now+60000 && now-captured<=maxAge
}
export function liveBookConfidence(q) {
 if (!q) return null
 const over=Number(q.overMarketProb),under=Number(q.underMarketProb)
 if (!Number.isFinite(over)||!Number.isFinite(under)||over<=0||under<=0||Math.abs(over+under-1)>.012)return null
 return {over,under}
}
export function verifiedLiveQuote(q,now=Date.now()){
 const at=Date.parse(q?.updatedAt)
 return Number.isFinite(at)&&at<=now+60000&&now-at<=3*60000&&liveBookConfidence(q)?q:null
}
export function isHalftime(status){
 return /^(halftime|half time|half-time|end of (2nd|second) quarter|end of 2nd|end of q2|end of 2nd qtr)$/i.test(String(status||'').trim())
}
export function liveRows(rows,sort='percentage',filter='all',model='all',now=null) {
 const allowed=(rows||[]).filter(p=>p && typeof p.player==='string' && p.gameId>0 && (filter!=='half'||isHalftime(p.gameStatus))&&(model==='all'||p.model===model))
 return [...allowed].sort((a,b)=>{
  if(sort==='remaining')return (a.hasLiveStats?a.remainingToOver:Infinity)-(b.hasLiveStats?b.remainingToOver:Infinity)
  if(sort==='game')return String(a.matchup||'').localeCompare(String(b.matchup||''))
  const odds=x=>{const p=liveBookConfidence(now==null?x.live:verifiedLiveQuote(x.live,now));return p?Math.max(p.over,p.under):-1}
  return odds(b)-odds(a)
 })
}

// The independent public feed can advance without a Pages rebuild. An empty
// newer capture intentionally clears an older in-progress report.
export function newestLiveReport(a,b){
 const valid=x=>x?.schema===1&&Array.isArray(x.plays)&&Number.isFinite(Date.parse(x.capturedAt))&&Date.parse(x.capturedAt)<=Date.now()+60000
 if(!valid(b))return valid(a)?a:null
 return !valid(a)||Date.parse(b.capturedAt)>=Date.parse(a.capturedAt)?b:a
}
