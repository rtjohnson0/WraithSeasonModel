// Data capture, model cutoff and deployment time are distinct. Never use
// generatedAt to claim that sportsbook lines or weights were refreshed.
function easternDate(now){
 const day=new Intl.DateTimeFormat('en-CA',{timeZone:'America/New_York',year:'numeric',month:'2-digit',day:'2-digit'}).formatToParts(new Date(now))
 const value=k=>day.find(p=>p.type===k)?.value
 return value('year')+'-'+value('month')+'-'+value('day')
}
export function boardFreshness(health,now=Date.now()){
 const today=easternDate(now)
 const capture=Date.parse(health?.primaryCapturedAt)
 if(!health?.primaryBoardDate||!Number.isFinite(capture)||capture>now+60000)return {state:'unknown',label:'Capture not verified'}
 if(health.primaryBoardDate!==today)return {state:'old',label:'Previous slate'}
 const minutes=Math.max(0,Math.floor((now-capture)/60000))
 return {state:minutes<=30?'recent':'old',label:minutes<=30?'Recently captured':'Older capture',minutes}
}
export function trainingStatus(health,now=Date.now()){
 const capture=Date.parse(health?.v3PlanAsOf),checked=Date.parse(health?.checkedAt)
 if(health?.v3PlanStatus==='suspended')return 'All repair methods suspended'
 if(health?.v3PlanStatus!=='verified'||!health?.v3TrainedBefore||!Number.isFinite(capture)||!Number.isFinite(checked)||capture>checked||checked>now+60000)return 'Not verified'
 if(now-checked>36*3600000||easternDate(checked)!==easternDate(now)||easternDate(capture)!==easternDate(now))return 'Verification outdated'
 return 'Recipe verified at export'
}
