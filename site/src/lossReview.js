export function reviewedLosses(report){
 return [...(report?.props||[]),...(report?.combos||[])].filter(r=>r.entry&&r.result==='LOSS'&&Number.isFinite(r.actual)).map(r=>{
 const p=r.entry,valid=Number.isFinite(p.proj_min)&&p.proj_min>0&&Number.isFinite(r.actualMinutes)&&r.actualMinutes>0&&Number.isFinite(p.proj_mean)&&['OVER','UNDER'].includes(p.side)
 const minuteError=valid?r.actualMinutes-p.proj_min:null
 const adjusted=valid?p.proj_mean*r.actualMinutes/p.proj_min:null
 const rateError=valid?r.actual-adjusted:null
 const direction=p.side==='UNDER'?1:-1
 return {row:r,p,valid,minuteError,adjusted,rateError,minutesAgainst:valid&&minuteError*direction>0,rateAgainst:valid&&rateError*direction>0,largeMinutes:valid&&Math.abs(minuteError)>=3,crossed:valid&&(p.side==='UNDER'?p.proj_mean<=p.line&&adjusted>p.line:p.proj_mean>=p.line&&adjusted<p.line)}
 })
}
export function lossClusters(rows){
 const map=new Map();for(const x of rows){const k=[x.p.date,x.p.game_id,x.p.player_id||x.p.player].join('/');const a=map.get(k)||{key:k,player:x.p.player,date:x.p.date,n:0};a.n++;map.set(k,a)}
 return [...map.values()].sort((a,b)=>b.n-a.n||a.player.localeCompare(b.player))
}
