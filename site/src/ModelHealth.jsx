import {useEffect,useState} from 'react'
import {boardFreshness,trainingStatus} from './modelHealth.js'
const clock=value=>Number.isFinite(Date.parse(value))?new Date(value).toLocaleString([], {month:'short',day:'numeric',hour:'numeric',minute:'2-digit'}):'Unavailable'
export default function ModelHealth({health}){
 const [now,setNow]=useState(Date.now())
 useEffect(()=>{const id=setInterval(()=>setNow(Date.now()),30000);return ()=>clearInterval(id)},[])
 const freshness=boardFreshness(health,now)
 return <details className="notice" aria-label="Model and board freshness">
  <summary><b>Model &amp; data status</b> · V2: {freshness.label}{Number.isFinite(freshness.minutes)?' · '+freshness.minutes+' min ago':''} · V3: {trainingStatus(health,now)}</summary>
  <p>V2 board capture: {clock(health?.primaryCapturedAt)}. V2 training cutoff: {health?.baseTrainedBefore||'Unavailable'}.</p>
  <p>V3 recipe: {health?.v3TrainedBefore?'trained before '+health.v3TrainedBefore:'Unavailable'} · {health?.v3MethodCount||0} historically validated stat methods (before suspensions){health?.v3SuspendedMethods?.length?' · suspended: '+health.v3SuspendedMethods.join(', '):''} · checked {clock(health?.checkedAt)}.</p>
  <p>Latest repaired V3 forecast: {clock(health?.v3LatestForecastAt)} · weights trained before {health?.v3LatestForecastTrainedBefore||'unavailable'}.</p>
  <p>Capture age is not a guarantee that any individual sportsbook line is still available. V3 recipe verification and individual quote freshness are separate. The page checks for updates automatically.</p>
 </details>
}
