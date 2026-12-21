import {useMemo,useState} from 'react'
import {groupV3Rows} from './v3Data.js'
import {rotationCaptureRows,hasRotationCapture} from './rotationIntel.js'
import {gamePick,GAME_POLICY} from './v3Markets.js'
import {statLabel,oddsText} from './format.js'
import {wraithModelScore} from './v3Score.js'
import './game-research-center.scss'
const num=x=>Number.isFinite(x)?x.toFixed(1):'—'
const pct=x=>Number.isFinite(x)?(100*x).toFixed(1)+'%':'—'
export default function GameResearchCenter({report,date}){
 const [selected,setSelected]=useState(''),[limit,setLimit]=useState(12)
 const groups=useMemo(()=>groupV3Rows(rotationCaptureRows(report,date),report?.gameBoard?.games||[]),[report,date])
 const live=hasRotationCapture(report,date)
 const g=groups.find(g=>g.key===selected)||groups[0]
 const rows=g?.rows||[],p=rows[0]?.entry
 const markets=(report?.games||[]).filter(r=>r.policy===GAME_POLICY&&r.date===p?.date&&String(r.game_id)===String(p?.game_id))
 const unique=new Map()
 for(const r of rows){const p=r.entry,k=String(p.player_id||p.player);if(!unique.has(k))unique.set(k,r)}
 return <details className="v3-panel game-research-center"><summary>Matchup research center · game markets, players &amp; rotations</summary><p className="v3-note">{live?'Latest player forecasts from the same refresh as the main board.':'Frozen player forecasts, not the current capture.'}</p><label>Matchup<select value={g?.key||''} onChange={e=>{setSelected(e.target.value);setLimit(12)}}>{groups.map(g=><option key={g.key} value={g.key}>{g.date} · {g.matchup}</option>)}</select></label>{g?<><h3>{g.matchup}</h3><p className="v3-note">{rows.length} saved player-market questions · {unique.size} players · {g.date}</p><div className="research-game-markets">{markets.map((r,i)=><div key={i}><small>{r.market}</small><b>{gamePick(r)}</b><span>{pct(r.prob)} · {oddsText(r.odds)} · {r.result}</span></div>)}</div>{!markets.length&&<p className="v3-note">No saved V3 game-market decisions for this matchup.</p>}<h4>Player forecast research</h4><div className="v3-comparison-table"><table><thead><tr><th>Player / market</th><th>Line / projection</th><th>Probability / score</th><th>Min</th><th>Saved status</th></tr></thead><tbody>{rows.slice(0,limit).map((r,i)=><tr key={i}><td>{r.entry.player} · {statLabel[r.entry.stat]||r.entry.stat}</td><td>{r.entry.side} {r.entry.line} / {num(r.entry.proj_mean)}</td><td>{pct(r.entry.prob)} / {num(wraithModelScore(r)?.value)}</td><td>{num(r.entry.proj_min)}</td><td>{live?(r.next?.selectionEvidence?.mainBlocked?'Risk guard blocked':'Current forecast'):r.entry.tier}</td></tr>)}</tbody></table></div>{rows.length>limit&&<button className="record-more" onClick={()=>setLimit(n=>n+12)}>Show more research rows</button>}<details><summary>Saved player rotation and availability context</summary><div className="v3-comparison-table"><table><thead><tr><th>Player</th><th>Projected minutes</th><th>Saved availability</th><th>Named absences</th></tr></thead><tbody>{[...unique.values()].map(r=>{const l=r.analysis?.source?.lineup;return <tr key={r.entry.player_id||r.entry.player}><td>{r.entry.player}</td><td>{num(r.entry.proj_min)}</td><td>{l?.ownStatus||'Not exported'}</td><td>{l?.confirmedOut?.map(x=>x.player).filter(Boolean).join(', ')||'None named in export'}</td></tr>})}</tbody></table></div><p className="v3-note">{live?'One market per player from the current refresh.':'First saved market per player; projections may differ between captures.'} Availability is historical context, not a live injury report.</p></details></>:<p>No exported matchup research for this date.</p>}</details>
}
