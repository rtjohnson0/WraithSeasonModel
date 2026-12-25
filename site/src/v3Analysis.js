import {matchupSignal,defenseEffect} from './matchup.js'
export function v3Form(row,count=5){const p=row.entry,recent=(row.analysis?.recent||[]).filter(g=>Number.isFinite(g.value)&&g.date<p.date).slice(-10);const games=recent.slice(-count),hits=games.filter(g=>p.side==='OVER'?g.value>p.line:g.value<p.line).length;return {...p,projStat:p.proj_mean,projMin:p.proj_min,last10:recent,last5:games,l5Hits:hits,l5Avg:games.length?games.reduce((s,g)=>s+g.value,0)/games.length:0}}
export function v3Reasons(row,form){
 const p=row.entry,a=row.analysis,support=[],against=[]
 const add=(helps,text)=>(helps?support:against).push(text)
 if(Number.isFinite(p.proj_mean)&&Math.abs(p.proj_mean-p.line)>.05)add(p.side==='UNDER'?p.proj_mean<p.line:p.proj_mean>p.line,`The ${p.proj_mean.toFixed(1)} projection sits ${Math.abs(p.proj_mean-p.line).toFixed(1)} ${p.proj_mean<p.line?'below':'above'} the ${p.line} line at ${p.proj_min.toFixed(1)} minutes.`)
 const games=form.last5||[],pushes=games.filter(g=>g.value===p.line).length,n=games.length-pushes
 if(n>=3)add(form.l5Hits/n>=.5,`This ${p.side.toLowerCase()} would have hit the current line in ${form.l5Hits} of ${n} non-push results in the last ${games.length} games${pushes?` (${pushes} push${pushes>1?'es':''})`:''}.`)
 const mins=games.map(g=>g.minutes).filter(m=>Number.isFinite(m)&&m>0).sort((a,b)=>a-b)
 let typical=null
 if(mins.length>=3){typical=(mins[Math.floor((mins.length-1)/2)]+mins[Math.floor(mins.length/2)])/2;const delta=p.proj_min-typical;if(Math.abs(delta)>=2&&p.proj_min>0){const statDelta=Math.abs(delta*p.proj_mean/p.proj_min);add(p.side==='OVER'?delta>0:delta<0,`${p.proj_min.toFixed(1)} projected minutes vs ${typical.toFixed(1)} recent median. That workload difference is about ${statDelta.toFixed(1)} ${p.stat.toUpperCase()} at the saved V3 rate, holding production per minute fixed.`)}}
 const stats=a?.components?.map(c=>c.stat)||[p.stat]
 for(const stat of stats){const s=matchupSignal({side:p.side,stat,matchupContext:a?.source?.matchup});if(s)add(s.helps,`${stats.length>1?stat+' component: ':''}${s.label}. This rank is context, not a direct probability multiplier.`)}
 for(const [stat,note] of Object.entries(a?.source?.modelNotes||{})){const d=defenseEffect(note);if(d.active&&Math.abs(d.percent)>.05)add(p.side==='OVER'?d.percent>0:d.percent<0,`The inherited ${stat} model's measured defense-rate adjustment is ${d.percent>0?'+':''}${d.percent.toFixed(1)}% versus neutral, before V3 corrections.`)}
 if(a?.components?.length){const delta=a.components.reduce((s,c)=>s+(c.perMinute-c.v2PerMinute)*p.proj_min,0);if(Number.isFinite(delta)&&Math.abs(delta)>.05)add(p.side==='OVER'?delta>0:delta<0,`At the same minutes, V3's combined rate corrections move the projected total ${delta>0?'+':''}${delta.toFixed(1)} versus the V2 rates.`)}
 const scenarios=a?.scenarios||[],sensitive=scenarios.some(s=>Number.isFinite(s.probability)&&s.probability<.5)
 if(sensitive)against.push('The chosen direction falls below 50% in at least one saved minutes scenario. This line is workload-sensitive.')
 return {support,against,typical,pushes,sensitive}
}

// The exporter searches the entire available history, not just the recent-form window.
export function v3OpponentForm(row){
 const h=row.analysis?.opponentHistory,p=row.entry
 if(!h?.opponent||!Array.isArray(h.games))return null
 const seen=new Set()
 const games=h.games.filter(g=>g.opp===h.opponent&&g.date<p.date&&g.gameId!==p.game_id&&Number.isFinite(g.value)&&g.value>=0&&Number.isFinite(g.minutes)&&g.minutes>0).sort((a,b)=>a.date.localeCompare(b.date)||(a.gameId||0)-(b.gameId||0)).filter(g=>{
  const key=g.gameId||g.date
  if(seen.has(key))return false
  seen.add(key);return true
 }).slice(-5).map(g=>({...g,outcome:g.value===p.line?'Push':(p.side==='OVER'?g.value>p.line:g.value<p.line)?'Hit':'Miss'}))
 return {...h,games,hits:games.filter(g=>g.outcome==='Hit').length,pushes:games.filter(g=>g.outcome==='Push').length,avg:games.length?games.reduce((s,g)=>s+g.value,0)/games.length:null}
}
