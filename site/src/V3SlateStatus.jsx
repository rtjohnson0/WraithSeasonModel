import './v3-slate-status.scss'
import {captureNotice} from './v3CaptureHealth.js'
export function slateStatus({live,main,research,saved=0}){
 if(!live)return {title:'Frozen view',description:'Historical forecasts are not a fresh slate.'}
 if(!research&&saved)return {title:'Quotes expired · saved research available',description:'The model ran successfully. Saved forecasts below are for research only, not current recommendations. A new odds refresh is needed.'}
 if(!research)return {title:'Awaiting forecasts',description:'No current forecast data is available for this market. Earlier picks are not substituted.'}
 if(!main)return {title:'Model running · no main plays qualified',description:'The model evaluated this slate. Explore clearly labeled leans and research while the main selection rules remain intact.'}
 return {title:'Current slate ready',description:'Main plays cleared the selection rules. Lower-confidence research remains separate.'}
}
export default function SlateStatus({live,main,leans,research,funnel,saved=0,capture,attempt,onLeans,onResearch}){
 const status=slateStatus({live,main,research,saved})
 const notice=captureNotice(attempt)
 const failed=attempt?.state==='failed'
 const emptyAttempt=['no-sources','no-eligible'].includes(attempt?.state)
 const title=failed?'Latest refresh failed':emptyAttempt?'No new forecasts captured':status.title
 return <section className="v3-slate-status" aria-label="Current forecast availability">
  <header><div><h3>{title}</h3><p>{failed||emptyAttempt?notice:status.description}</p></div>{live&&capture&&<small>{capture}</small>}</header>
  {notice&&!failed&&!emptyAttempt&&<p role="status" className="v3-note">{notice}</p>}
  <div className="v3-slate-status-grid">
   <div><small>Main plays</small><strong>{main}</strong><span>Qualified</span></div>
   <button type="button" onClick={onLeans}><small>Model leans</small><strong>{leans}</strong><span>Higher uncertainty ↗</span></button>
   <button type="button" onClick={onResearch}><small>Research pool</small><strong>{research}</strong><span>{saved?`+ ${saved} expired research ↗`:'All forecasts ↗'}</span></button>
  </div>
  {live&&funnel?.total>0&&<details><summary>Why forecasts did not qualify</summary><p>{funnel.total} evaluated · {funnel.main} qualified · {funnel.price} price margin · {funnel.workload} workload risk · {funnel.evidence} evidence · {funnel.score} score · {funnel.check} review. Each forecast counted once.</p></details>}
 </section>
}
