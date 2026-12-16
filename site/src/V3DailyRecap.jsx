import {useMemo,useState} from 'react'
import {v3Rows,v3Summary} from './v3Data.js'
import {statLabel,prettyDate} from './format.js'
import './v3-recap.scss'
import PerformanceHeatmap from './PerformanceHeatmap.jsx'
import V3Reliability from './V3Reliability.jsx'
const pct=x=>Number.isFinite(x)?(100*x).toFixed(1)+'%':'—'
const num=x=>Number.isFinite(x)?x.toFixed(2):'—'
const settled=r=>['WIN','LOSS'].includes(r.result)&&Number.isFinite(r.actual)
const key=r=>[r.entry.date,r.entry.game_id,r.entry.player_id||r.entry.player].join('/')
function stats(rows){return Object.entries(rows.reduce((a,r)=>{(a[r.entry.stat]??=[]).push(r);return a},{})).map(([stat,rs])=>({stat,...v3Summary(rs)})).sort((a,b)=>b.n-a.n)}
function minutes(rows){const groups=new Map();for(const r of rows){if(!settled(r)||!Number.isFinite(r.actualMinutes)||r.actualMinutes<=0||!Number.isFinite(r.entry.proj_min)||r.entry.proj_min<=0)continue;const k=key(r),g=groups.get(k)||[];g.push(r.actualMinutes-r.entry.proj_min);groups.set(k,g)}const errors=[...groups.values()].map(g=>g.reduce((a,b)=>a+b,0)/g.length);return {n:errors.length,mae:errors.length?errors.reduce((a,b)=>a+Math.abs(b),0)/errors.length:null}}
function Bar({value}){return <span className="recap-bar" aria-hidden="true"><i style={{width:pct(value??0)}}/></span>}
export default function V3DailyRecap({report}){
 const [scope,setScope]=useState('main'),[window,setWindow]=useState('1'),[anchor,setAnchor]=useState('latest')
 const all=useMemo(()=>[...v3Rows(report,'props','all'),...v3Rows(report,'combos','all')],[report])
 const dates=[...new Set(all.filter(settled).map(r=>r.entry.date))].sort().reverse()
 const day=anchor==='latest'||!dates.includes(anchor)?dates[0]:anchor
 const scoped=useMemo(()=>[...v3Rows(report,'props',scope),...v3Rows(report,'combos',scope)],[report,scope])
 const start=day&&window!=='all'?new Date(Date.parse(day+'T00:00:00Z')-(Number(window)-1)*86400000).toISOString().slice(0,10):''
 const rows=scoped.filter(r=>day&&r.entry.date<=day&&(!start||r.entry.date>=start))
 const s=v3Summary(rows),m=minutes(rows),groups=stats(rows)
 const daily=[...new Set(rows.map(r=>r.entry.date))].sort().reverse().map(date=>({date,...v3Summary(rows.filter(r=>r.entry.date===date))}))
 const concentration=new Set(rows.filter(settled).map(key)).size
 return <section className="v3-panel recap-terminal" aria-label="Daily V3 performance recap">
 <header><span className="v3-eyebrow">FROZEN RESULTS / DAILY RECAP</span><h3>Performance terminal</h3><p className="v3-note">Both single props and combo markets from this exported revision. Main paper tests and frozen top 15 are different cohorts. Never reconstruct historical picks from current rankings.</p></header>
 <div className="recap-controls"><label>Ending date<select value={day||''} onChange={e=>setAnchor(e.target.value)}>{dates.map(d=><option key={d} value={d}>{prettyDate(d)}</option>)}</select></label><label>Period<select value={window} onChange={e=>setWindow(e.target.value)}><option value="1">Daily</option><option value="7">7 calendar days</option><option value="30">30 calendar days</option><option value="all">All exported dates</option></select></label><label>Cohort<select value={scope} onChange={e=>setScope(e.target.value)}><option value="main">Captured main paper tests</option><option value="shortlist">Frozen top 15</option><option value="all">All tracked forecasts</option></select></label></div>
 <div className="recap-kpis"><div><small>Verified hit rate</small><strong>{pct(s.rate)}</strong><span>{s.wins} wins · {s.losses} losses</span></div><div><small>Minutes MAE</small><strong>{num(m.mae)}</strong><span>{m.n} player-games · mean across saved markets per player-game</span></div><div><small>Resolved questions</small><strong>{s.n}</strong><span>{concentration} distinct player-games · correlated markets</span></div><div><small>Pending / review</small><strong>{s.pending}</strong><span>{s.pushes} pushes · excluded</span></div></div>
 {!s.n&&<p className="notice">No verified wins or losses in this exported cohort and period.</p>}
 <div className="recap-columns"><section><h4>Market performance</h4>{groups.map(g=><div key={g.stat} className="recap-line"><span>{statLabel[g.stat]||g.stat}</span><Bar value={g.rate}/><b>{g.wins}–{g.losses}</b><strong>{pct(g.rate)}</strong></div>)}</section><section><h4>Day-by-day results</h4>{daily.map(g=><div key={g.date} className="recap-line"><span>{g.date}</span><Bar value={g.rate}/><b>{g.wins}–{g.losses}</b><strong>{pct(g.rate)}</strong></div>)}</section></div>
 <PerformanceHeatmap rows={rows}/><V3Reliability rows={rows}/><p className="v3-note">This is limited to individual rows actually exported to the site, not an all-time ledger claim. Zero observations display as unavailable, and repeated markets are not independent bets.</p></section>
}
