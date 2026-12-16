import {v3Rows} from './v3Data.js'
export const markets=['points','rebounds','assists','threes','pra','pr','pa','ra']
export const playerKey=r=>String(r.entry.player_id||[r.entry.player,r.entry.team].join('/'))
const parts={pra:['points','rebounds','assists'],pr:['points','rebounds'],pa:['points','assists'],ra:['rebounds','assists']}
export function statValue(g,stat){const keys=parts[stat]||[stat];return keys.every(k=>Number.isFinite(g[k]))?keys.reduce((s,k)=>s+g[k],0):null}
export function playerIndex(report,feed){
 const map=new Map()
 for(const p of feed?.players||[]){if(!p.id||!p.name)continue;map.set(String(p.id),{key:String(p.id),name:p.name,team:p.team,position:p.position,active:!!p.active,games:p.games||[],rows:[]})}
 const rows=[...v3Rows(report,'props'),...v3Rows(report,'combos')].sort((a,b)=>b.entry.date.localeCompare(a.entry.date))
 for(const r of rows){const k=playerKey(r),p=map.get(k)||{key:k,name:r.entry.player,team:r.entry.team,games:[],rows:[]};p.rows.push(r);map.set(k,p)}
 return [...map.values()].sort((a,b)=>String(a.name).localeCompare(String(b.name)))
}
export function playerGames(player,stat){
 if(player.games.length)return player.games.map(g=>({...g,value:statValue(g,stat)})).filter(g=>Number.isFinite(g.value)).sort((a,b)=>b.date.localeCompare(a.date))
 const found=new Map()
 for(const r of player.rows.filter(r=>r.entry.stat===stat)){for(const g of r.analysis?.recent||[]){if(!g.date||g.date>=r.entry.date||!Number.isFinite(g.value))continue;const k=g.gameId||g.date+'/'+g.opp;if(!found.has(k))found.set(k,g)}}
 return [...found.values()].sort((a,b)=>b.date.localeCompare(a.date))
}
export function lineHistory(games,line){const valid=games.filter(g=>Number.isFinite(g.value));if(!Number.isFinite(line))return null;const over=valid.filter(g=>g.value>line).length,under=valid.filter(g=>g.value<line).length;return {over,under,push:valid.length-over-under,n:valid.length}}
