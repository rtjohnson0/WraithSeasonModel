import {useState} from 'react'
import Record,{Table} from './Record.jsx'
import GameRecord from './GameRecord.jsx'
import {Seg} from './Board.jsx'
import {statLabel} from './format.js'
import PerformanceOverview from './PerformanceOverview.jsx'
import ResultsExplorer from './ResultCards.jsx'
export default function PrimaryRecord({site}) {
 const [view,setView]=useState('props')
 return <>
  <section className="day record-hub"><div><span className="card-eyebrow">THE TRACK RECORD</span><h1>V2 results</h1></div><nav aria-label="Model records"><a className="record-link" href="#/v3-record">V3 results & record ↗</a></nav><p className="small">V2 and V3 use independent frozen records. Compare the same market and time window; their overall hit rates are not a paired comparison.</p><Seg label="Record type" value={view} onChange={setView} options={[["props","Player props"],["combos","Combos"],["games","ML · Spreads · O/U"],["performance","Model comparison"]]}/></section>
  {view==='performance'&&<PerformanceOverview report={site.v3}/>}
  {view==='props'&&<Record site={{...site,hideGameRecord:true}}/>}
  {view==='games'&&<GameRecord rows={site.gameRecord}/>}
  {view==='combos'&&<section className="record-page combo-record-page"><header className="record-intro"><span className="card-eyebrow">V2 / CONNECTED MARKETS</span><h1>Combo results</h1><p>Actual totals and minutes, compared with the frozen line and projection. Each combo is one combined-market question, not a parlay.</p></header><ResultsExplorer rows={site.combos?.recent||[]} title="Combo results" combo/><details className="record-analysis"><summary>All-time combo breakdown</summary><Table rows={(site.combos?.rows||[]).map(r=>({...r,name:statLabel[r.name]||r.name}))}/></details></section>}

 </>
}
