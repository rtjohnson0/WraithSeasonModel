export function filterHistory(all,{venue='all',minMinutes=0,opponent='all',rest='all',from='',to='',windowSize='all'}={}){
 const rows=[...all].sort((a,b)=>b.date.localeCompare(a.date))
 return rows.filter((g,i)=>{
 const prior=rows[i+1],gap=prior?(Date.parse(g.date)-Date.parse(prior.date))/86400000:null
 return (venue==='all'||g.home===(venue==='home'))&&(minMinutes<=0||Number.isFinite(g.minutes)&&g.minutes>=minMinutes)&&(opponent==='all'||g.opp===opponent)&&(!from||g.date>=from)&&(!to||g.date<=to)&&(rest==='all'||gap!==null&&Number.isFinite(gap)&&(rest==='1'?gap===1:gap>=2))
 }).slice(0,windowSize==='all'?Infinity:Number(windowSize))
}
