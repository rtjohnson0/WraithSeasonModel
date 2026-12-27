const stats=['points','rebounds','assists','threes']
const components={pra:['points','rebounds','assists'],pr:['points','rebounds'],pa:['points','assists'],ra:['rebounds','assists']}
const labels={'player-residual':'Player-specific rate correction','usage-residual':'Teammate usage correction','script-mixture-v2':'Game-script rate correction',lineup:'Lineup similarity',opponent:'Opponent similarity',shots:'Shot opportunities','rebound-assist':'Rebound / assist environment',volatility:'Player volatility',script:'Game-script scenario'}
const pct=n=>Number.isFinite(n)?(n*100).toFixed(1)+'%':'—'
const num=n=>Number.isFinite(n)?n.toFixed(2):'—'
export function activationRows(row){
 const n=row?.next,p=row?.entry
 if(!n||!p)return []
 const selected=components[p.stat]||[p.stat],out=[]
 const add=(label,state,detail)=>out.push({label,state,detail})
 const team=n.team,player=team?.players?.find(x=>x.playerId===p.player_id)
 const measured=team?.available&&Number.isFinite(player?.before)&&Number.isFinite(player?.minutes)
 if(measured)add('Joint team rotation',Math.abs(player.minutes-player.before)>1e-8?'Applied':'Unchanged',num(player.before)+' → '+num(player.minutes)+' min within the saved team budget')
 else add('Joint team rotation','Not recorded','No player-specific reconciled rotation receipt')
 const trial=team?.residualMinuteTrials?.find(x=>x.playerId===p.player_id)
 if(team?.reason&&measured)add('Team rotation context','Context',team.reason)
 if(!n.minuteRisk)add('Workload uncertainty','Not recorded','No saved workload distribution. Minutes uncertainty cannot be verified.')
 if(trial&&Number.isFinite(trial.before)&&Number.isFinite(trial.candidate))add('Player-specific minutes',team.residualMinutesApplied===true&&measured&&Math.abs(player.minutes-trial.candidate)<1e-6&&trial.before!==trial.candidate?'Applied':'Research only',num(trial.before)+' → '+num(trial.candidate)+' min candidate · '+trial.games+' earlier games')
 else add('Player-specific minutes','Not recorded',team?.residualMinutesApplied?'Team transfer applied; no separate trial saved for this player':'No player-specific trial saved')
 if(team?.reason?.includes('competitive workload transfer'))add('Competitive workload','Applied','Saved team reason confirms a competitive transfer; individual effect is not isolated')
 else add('Competitive workload','Not recorded','No applied competitive transfer receipt for this forecast')
 const h=n.headToHead
 const hRows=selected.map(s=>({s,f:h?.factors?.[stats.indexOf(s)],gate:h?.gates?.[s],matches:h?.matches?.[stats.indexOf(s)]})).filter(x=>x.gate?.Active===true&&Number.isFinite(x.f)&&Math.abs(x.f-1)>1e-8)
 if(hRows.length)add('Historical head-to-head','Applied',hRows.map(x=>x.s+': '+num(x.f)+'× rate · '+x.matches+' comparable games').join('; '))
 else add('Historical head-to-head','Not recorded','No non-neutral applied factor saved for this market')
 for(const [method,label] of Object.entries(labels)){
  const t=n.contextTrials?.[method],a=n.contextActivation,active=a?.method===method&&a.stat===p.stat&&!!t
  if(active){const g=a.gate;add(label,'Applied','Candidate over '+pct(t.over)+(g?' · '+g.N+' verified questions / '+g.Days+' dates · loss '+num(g.BaseLoss)+' → '+num(g.TestLoss):''))}
  else if(t)add(label,'Research only','Candidate over '+pct(t.over)+'; not selected for this projection')
  else if(['player-residual','usage-residual','script-mixture-v2'].includes(method))add(label,'Not recorded','No eligible trial saved for this market; cannot infer activation')
 }
 const appliedRates=(n.rates||[]).filter(r=>selected.includes(r.stat)&&r.applied===true)
 if(appliedRates.length)add('Role / team rate adjustment','Applied',appliedRates.map(r=>r.stat+': '+num(r.before)+' → '+num(r.after)+' per min').join('; '))
 const prod=Object.entries(n.production?.methods||{}).filter(([stat])=>selected.includes(stat))
 if(prod.length)add('Refreshed rate model','Applied',prod.map(([stat,method])=>stat+': '+method).join('; ')+' · trained before '+(n.production.trainedBefore||'unknown'))
 if(n.learnedMinutes||n.learnedTeam||n.teamWorkload||n.starterWorkload||n.minuteRisk)add('Learned workload alternatives','Research only','Saved alternative workloads are distinct from the published projection')
 if(n.calibration)add('Probability calibration',n.calibration.active?'Applied':'Inherited blend',(n.calibration.source||n.calibration.reason||'Independent V3 calibration')+(n.calibration.validationN?' · '+n.calibration.validationN+' validation questions / '+n.calibration.validationDays+' dates':''))
 const e=n.selectionEvidence
 if(e){add('Main selection guard',e.mainBlocked?'Blocked':'Not blocked',e.guardReason||e.reason||'Saved guard status');if(Number.isFinite(e.conservativeProbability)&&Number.isFinite(e.breakEven))add('Conservative price margin','Selection only',pct(e.conservativeProbability)+' conservative vs '+pct(e.breakEven)+' quoted break-even')
 if(e.adaptive)add('Adaptive ranking evidence','Selection only',(e.adaptive.qualified?'Qualified earlier cohort':'Unqualified earlier cohort')+' · '+e.adaptive.support+' observations / '+e.adaptive.dates+' dates; not a probability adjustment')}
 return out
}
