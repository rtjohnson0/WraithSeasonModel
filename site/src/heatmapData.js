export function heatmapRows(rows,dimension='team'){
 const groups=new Map()
 for(const r of rows){const p=r.entry;if(!p||!['WIN','LOSS'].includes(r.result)||!Number.isFinite(r.actual))continue
 const name=dimension==='player'?p.player:dimension==='probability'?Number.isFinite(p.prob)&&p.prob>=0&&p.prob<=1?Math.min(90,Math.floor(p.prob*10)*10)+'–'+(Math.min(90,Math.floor(p.prob*10)*10)+10)+'%':'Unknown':p.team
 if(!name||!p.stat)continue
 const key=dimension==='player'?String(p.player_id||[name,p.team].join('/')):name
 const g=groups.get(key)||{key,name,n:0,cells:{}},c=g.cells[p.stat]||{n:0,wins:0};g.n++;c.n++;c.wins+=Number(r.result==='WIN');g.cells[p.stat]=c;groups.set(key,g)}
 return [...groups.values()].sort((a,b)=>b.n-a.n||a.name.localeCompare(b.name))
}
