export const MAIN_SCORE_FLOOR=55
export const LEAN_SCORE_FLOOR=52
const variants=['minutes','context','opportunity','full']
// Same stability-adjusted probability used by backend V3 Rank. This is a
// ranking score on a 0–100 scale, not a calibrated hit-rate percentage.
export function wraithModelScore(row){
 const p=row?.entry?.prob,values=variants.map(k=>row?.variants?.[k])
 if(!Number.isFinite(p)||p<0||p>1||values.some(v=>!Number.isFinite(v)||v<0||v>1))return null
 const disagreement=Math.max(...values)-Math.min(...values)
 return {value:Math.max(0,Math.min(100,100*(p-.5*disagreement))),probability:p,penalty:50*disagreement,disagreement}
}
export function compareV3Strength(a,b){
 const sa=wraithModelScore(a)?.value??-1,sb=wraithModelScore(b)?.value??-1
 return sb-sa||(b.entry?.prob??0)-(a.entry?.prob??0)||`${a.entry?.player_id??a.entry?.player}/${a.entry?.stat}`.localeCompare(`${b.entry?.player_id??b.entry?.player}/${b.entry?.stat}`)
}
