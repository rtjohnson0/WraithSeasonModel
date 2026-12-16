import {useState} from 'react'
import {v3Revisions} from './v3Data.js'
import MatchedComparison from './MatchedComparison.jsx'
import ChallengerOverview from './ChallengerOverview.jsx'
const fmt=x=>Number.isFinite(x)?x.toFixed(4):'—'
export default function PerformanceOverview({report}){
 const [revision,setRevision]=useState('current')
 const revisions=v3Revisions(report),selected=revisions.find(r=>r.id===revision)?.report||report
 const rows=(selected?.forwardRepairs||[]).filter(r=>!r.name.includes('/day/')&&!r.name.includes('/direction/'))
 return <section className="record-page v3-page"><header className="record-intro"><div><span className="card-eyebrow">MATCHED FORECAST EVIDENCE</span><h1>Model performance</h1><p>Compare V2, prior V3, refreshed V3 and the book on the same frozen questions. Lower log loss is better.</p></div></header>
 {revisions.length>1&&<label>Ledger revision <select value={revision} onChange={e=>setRevision(e.target.value)}>{revisions.map(r=><option key={r.id} value={r.id}>{r.label}</option>)}</select></label>}
 <section className="v3-panel"><h3>Forward probability comparison</h3><p className="v3-note">Report date: {selected?.date||'Unavailable'}. Research results do not establish a profitable edge or authorize promotion.</p>{rows.length?<div className="v3-comparison-table"><table><thead><tr>{['Scope','Matched / dates','V2','Prior V3','Refreshed V3','Book'].map(x=><th key={x} scope="col">{x}</th>)}</tr></thead><tbody>{rows.map(r=><tr key={r.name}><th scope="row">{r.name.replaceAll('/',' / ')}</th><td>{r.n} / {r.days}</td>{[r.v2Loss,r.priorLoss,r.refreshLoss,r.marketLoss].map((x,i)=><td key={i}>{r.n?fmt(x):'—'}</td>)}</tr>)}</tbody></table></div>:<p className="notice">No paired results available for this revision.</p>}</section>
 <MatchedComparison key={'compare/'+revision} report={selected}/><ChallengerOverview key={revision} report={selected}/></section>
}
