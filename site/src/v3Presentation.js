import {compareV3Strength,wraithModelScore} from './v3Score.js'
// Presentation only. Neither odds nor results change the frozen probabilities.
export function priceContext(row){
 const p=row?.entry?.prob,o=row?.entry?.odds
 if(!Number.isFinite(o)||Math.abs(o)<100||!Number.isFinite(p)||p<0||p>1)return {breakEven:null,edge:null}
 const breakEven=o<0?-o/(-o+100):100/(o+100)
 return {breakEven,edge:p-breakEven}
}
export function passesPriceFilter(row,filter='all',maxJuice='all'){
 const {edge}=priceContext(row)
 const odds=row?.entry?.odds
 return (filter!=='positive'||edge!==null&&edge>1e-9)&&(maxJuice==='all'||edge!==null&&odds>=-Number(maxJuice))
}
function bucket(row){const e=priceContext(row).edge;return e===null?2:e>1e-9?0:1}
// Keep explicit model-confidence and quoted-value views independent.
export function downsideMargin(row){
 const e=row?.next?.selectionEvidence
 if(e?.guardVersion!=='v3-main-risk-v2'||!Number.isFinite(e.edge)||!Number.isFinite(e.breakEven)||e.breakEven<=0||e.breakEven>=1)return null
 return Number.isFinite(e.stressProbability)?Math.min(e.edge,e.stressProbability-e.breakEven):e.edge
}
export function orderMatchup(rows,mode='balanced'){
 const ranked=[...rows].sort(compareV3Strength)
 if(mode==='confidence')return ranked
 if(mode==='value')return ranked.sort((a,b)=>(priceContext(b).edge??-Infinity)-(priceContext(a).edge??-Infinity)||compareV3Strength(a,b))
 if(ranked.some(r=>downsideMargin(r)!==null)){
  return ranked.sort((a,b)=>bucket(a)-bucket(b)||
   (downsideMargin(b)??-Infinity)-(downsideMargin(a)??-Infinity)||compareV3Strength(a,b))
 }
 ranked.sort((a,b)=>bucket(a)-bucket(b)||compareV3Strength(a,b))
 const first=[],seen=new Set()
 while(ranked.length&&first.length<4){
  const top=ranked[0],score=wraithModelScore(top)?.value??-1
  const alternative=ranked.findIndex(r=>bucket(r)===bucket(top)&&!seen.has(r.entry.stat)&&score-(wraithModelScore(r)?.value??-1)<=3)
  const [chosen]=ranked.splice(alternative<0?0:alternative,1)
  first.push(chosen);seen.add(chosen.entry.stat)
 }
 return [...first,...ranked]
}

// Input is already ranked and filtered. Keep every row reachable on expansion.
export function matchupPreview(rows,cap=4){
 const seen=new Set(),first=[],rest=[]
 for(const row of rows){
  const p=row.entry,id=p.player_id??p.player
  if(first.length>=cap||id==null||seen.has(id)||row.next?.selectionEvidence?.overlap){
   rest.push(row)
  }else{
   seen.add(id)
   first.push(row)
  }
 }
 return {rows:[...first,...rest],size:first.length}
}
