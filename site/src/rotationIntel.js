export function playerWorkloads(rows){
 const unique=new Map()
 for(const r of rows){const p=r.entry;if(!p||!p.date||!p.game_id||!p.player_id||!Number.isFinite(p.proj_min)||p.proj_min<=0||!Number.isFinite(Date.parse(p.logged_at)))continue
 const key=[p.date,p.game_id,p.player_id].join('/'),old=unique.get(key);if(!old||Date.parse(p.logged_at)<Date.parse(old.entry.logged_at)||Date.parse(p.logged_at)===Date.parse(old.entry.logged_at)&&String(p.stat).localeCompare(String(old.entry.stat))<0)unique.set(key,r)}
 return [...unique].map(([key,row])=>{const p=row.entry,a=row.analysis,baseline=Number.isFinite(a?.baselineMinutes)&&a.baselineMinutes>0?a.baselineMinutes:null,actual=['WIN','LOSS','PUSH'].includes(row.result)&&Number.isFinite(row.actual)&&Number.isFinite(row.actualMinutes)&&row.actualMinutes>0?row.actualMinutes:null
 return {key,row,date:p.date,team:p.team,player:p.player,minutes:p.proj_min,baseline,shift:baseline===null?null:p.proj_min-baseline,low:a?.scenarios?.find(s=>s.name==='Lower workload')?.minutes,high:a?.scenarios?.find(s=>s.name==='Higher workload')?.minutes,actual,error:actual===null?null:actual-p.proj_min,status:a?.source?.lineup?.ownStatus}})
}
