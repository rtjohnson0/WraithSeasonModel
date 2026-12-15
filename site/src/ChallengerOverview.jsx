import {useState} from 'react'
import {challengerRows,revisions} from './challengerOverview.js'
const display=(v,metric)=>Number.isFinite(v)?v.toFixed(metric==='Log loss'?4:2):'—'
export default function ChallengerOverview({report}){
 const [chosen,setChosen]=useState(0)
 const options=revisions(report),index=Math.min(chosen,Math.max(0,options.length-1)),selected=options[index]
 const rows=challengerRows(selected),covered=rows.filter(r=>r.n>0)
 return <section className="v3-panel">
  <span className="v3-eyebrow">CHALLENGER SCOREBOARD</span><h3>What is actually improving?</h3>
  <p className="v3-note">Same-question comparisons within one frozen revision. These are research metrics, not new picks, approval to promote, or a betting record. Different methods can cover different questions; do not rank them across unmatched cohorts.</p>
  {options.length>1&&<label>Ledger revision <select value={index} onChange={e=>setChosen(Number(e.target.value))}>{options.map((r,i)=><option key={i} value={i}>{r.revision||'Unknown revision'}{i===0?' (current)':''}</option>)}</select></label>}
  <p className="v3-note">Report date: {selected?.date||'Unavailable'} · {covered.length} of {rows.length} metric cohorts have matched results. Zero observations are not zero error.</p>
  <div className="v3-comparison-table"><table><thead><tr><th>Method / metric</th><th>Matched / dates</th><th>Incumbent</th><th>Challenger</th><th>Market</th><th>Observed result</th></tr></thead><tbody>{covered.map((r,i)=><tr key={i}><td>{r.label}<br/><small>{r.metric}</small></td><td>{r.n} / {r.dates}</td><td>{display(r.base,r.metric)}</td><td>{display(r.candidate,r.metric)}</td><td>{display(r.market,r.metric)}</td><td>{r.result}</td></tr>)}</tbody></table></div>
  {!covered.length&&<p className="v3-note">No matched research outcomes yet for this revision.</p>}
  {rows.some(r=>!r.n)&&<details><summary>Awaiting matched results ({rows.filter(r=>!r.n).length})</summary><ul>{rows.filter(r=>!r.n).map((r,i)=><li key={i}>{r.label} · {r.metric}</li>)}</ul></details>}
 </section>
}
