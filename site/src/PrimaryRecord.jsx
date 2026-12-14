import {useState} from 'react'
import Record,{Table,ResultList} from './Record.jsx'
import GameRecord from './GameRecord.jsx'
import {Seg} from './Board.jsx'
import {statLabel} from './format.js'
export default function PrimaryRecord({site}) {
 const [view,setView]=useState('props')
 return <>
  <section className="day"><h1>V2 results</h1><Seg label="Record type" value={view} onChange={setView} options={[["props","Player props"],["combos","Combos"],["games","ML · Spreads · O/U"]]}/></section>
  {view==='props'&&<Record site={{...site,hideGameRecord:true}}/>}
  {view==='games'&&<GameRecord rows={site.gameRecord}/>}
  {view==='combos'&&<section className="record"><h2>V2 combo results</h2><p className="small">Verified full-game combo outcomes. Research comparisons, tracked separately from singles and game markets.</p>{site.combos?.rows?.length?<><Table rows={site.combos.rows.map(r=>({...r,name:statLabel[r.name]||r.name}))}/><ResultList rows={site.combos.recent||[]}/></>:<p className="notice">No verified combo results yet. Missing final stats remain pending.</p>}</section>}
 </>
}
