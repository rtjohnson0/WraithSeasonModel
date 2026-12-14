export const GAME_POLICY='v3-game-calibration-v1'
export const MARKET_NAMES={moneyline:'Moneyline',spread:'Spreads',total:'Game totals'}
const finite=Number.isFinite
const prob=p=>finite(p)&&p>0&&p<1
const graded=r=>['WIN','LOSS'].includes(r.result)&&finite(r.homeScore)&&finite(r.awayScore)&&prob(r.prob)&&Number.isFinite(Date.parse(r.sourceAt))&&Date.parse(r.sourceAt)>=Date.parse(r.tip)&&Date.parse(r.at)<Date.parse(r.tip)
const loss=(p,y)=>-y*Math.log(Math.max(.000001,p))-(1-y)*Math.log(Math.max(.000001,1-p))
export function marketRows(rows=[],market,days=0,asOf='') {
 const before=Date.parse(asOf+'T00:00:00Z')
 const seen=new Set()
 return [...rows].filter(r=>r?.policy===GAME_POLICY&&r.market===market).sort((a,b)=>Date.parse(a.at)-Date.parse(b.at)).filter(r=>{
  const key=`${r.date}/${r.game_id}/${r.market}`
  if(seen.has(key))return false
  seen.add(key)
  if(!days||!finite(before))return true
  const age=(before-Date.parse(r.date+'T00:00:00Z'))/86400000
  return age>=0&&age<days
 })
}
export function handicap(r){return r.side===r.home?r.line:-r.line}
export function gamePick(r){if(r.market==='moneyline')return `${r.side} ML`;if(r.market==='total')return `${r.side} ${r.line}`;const h=handicap(r);return `${r.side} ${h>=0?'+':''}${h}`}
export function segment(r){if(r.market==='total')return r.side==='Under'?'Under':'Over';if(r.market==='spread')return handicap(r)<0?'Favorite':handicap(r)>0?'Underdog':'Pick’em';return r.odds<0?'Favorite':'Underdog'}
export function coverValue(r){const margin=r.homeScore-r.awayScore;return r.market==='total'?(r.side==='Under'?-1:1)*(r.homeScore+r.awayScore-r.line):(r.side===r.home?margin:-margin)+(r.market==='spread'?handicap(r):0)}
export function marketSummary(rows=[]){
 const finals=rows.filter(graded),wins=finals.filter(r=>r.result==='WIN').length
 const paired=finals.filter(r=>prob(r.prob)&&prob(r.rawProb)),marketPaired=paired.filter(r=>prob(r.marketProb))
 const score=(rs,field)=>rs.length?rs.reduce((s,r)=>s+loss(r[field],r.result==='WIN'?1:0),0)/rs.length:null
 const brier=paired.length?paired.reduce((s,r)=>s+(r.prob-(r.result==='WIN'?1:0))**2,0)/paired.length:null
 const shared=finals.filter(r=>{const f=r.forecastModel||r.context?.forecast;return finite(f?.Margin)&&finite(f?.Total)&&f.Total>0})
 const error=r=>r.market==='total'?r.homeScore+r.awayScore-(r.forecastModel||r.context.forecast).Total:r.homeScore-r.awayScore-(r.forecastModel||r.context.forecast).Margin
 const baselineBrier=paired.length?paired.reduce((s,r)=>s+(r.rawProb-(r.result==='WIN'?1:0))**2,0)/paired.length:null
 const changed=paired.filter(r=>r.rawProb<.5),baselineWins=paired.filter(r=>r.rawProb>=.5?r.result==='WIN':r.result==='LOSS').length
 return {n:finals.length,wins,losses:finals.length-wins,rate:finals.length?wins/finals.length:null,pending:rows.filter(r=>['PENDING','REVIEW'].includes(r.result)).length,pushes:rows.filter(r=>r.result==='PUSH').length,days:new Set(finals.map(r=>r.date)).size,paired:paired.length,pairedDays:new Set(paired.map(r=>r.date)).size,v3Loss:score(paired,'prob'),v2Loss:score(paired,'rawProb'),bookLoss:score(marketPaired,'marketProb'),bookN:marketPaired.length,bookV3Loss:score(marketPaired,'prob'),brier,baselineBrier,pairedWins:paired.filter(r=>r.result==='WIN').length,v2Wins:baselineWins,changed:changed.length,changedWins:changed.filter(r=>r.result==='WIN').length,errorN:shared.length,mae:shared.length?shared.reduce((s,r)=>s+Math.abs(error(r)),0)/shared.length:null,bias:shared.length?shared.reduce((s,r)=>s+error(r),0)/shared.length:null}
}
export function marketSlices(rows=[],market){
 const specs=market==='total'?[['Over',r=>r.side==='Over'],['Under',r=>r.side==='Under']]:[['Favorite',r=>segment(r)==='Favorite'],['Underdog',r=>segment(r)==='Underdog']]
 if(market==='spread')specs.push(['Line ≤ 3.5',r=>Math.abs(r.line)<=3.5],['Line 4–7.5',r=>Math.abs(r.line)>3.5&&Math.abs(r.line)<=7.5],['Line ≥ 8',r=>Math.abs(r.line)>7.5])
 return specs.map(([name,filter])=>({name,...marketSummary(rows.filter(filter))}))
}
export function calibrationBins(rows=[]){return [[.5,.55,'50–55%'],[.55,.6,'55–60%'],[.6,.7,'60–70%'],[.7,1.01,'70%+']].map(([lo,hi,name])=>{const rs=rows.filter(r=>graded(r)&&r.prob>=lo&&r.prob<hi);return {name,n:rs.length,predicted:rs.length?rs.reduce((s,r)=>s+r.prob,0)/rs.length:null,actual:rs.length?rs.filter(r=>r.result==='WIN').length/rs.length:null}})}
