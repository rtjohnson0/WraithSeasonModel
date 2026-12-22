import {activationRows} from './v3Activation.js'
import './v3-activation.scss'
export default function V3Activation({row}){
 const rows=activationRows(row),applied=rows.filter(x=>x.state==='Applied').length,research=rows.filter(x=>x.state==='Research only').length
 if(!rows.length)return <p className="v3-note">Activation receipts unavailable for this capture.</p>
 return <details className="v3-activation"><summary>Forecast activation · {applied} applied · {research} research</summary><p className="v3-note">Only saved projection-level receipts are counted as applied. Research candidates, selection guards and missing evidence are not numerical adjustments. Team-level effects may overlap.</p><ul>{rows.map(x=><li key={x.label}><div><strong>{x.label}</strong><span className={x.state==='Applied'?'activation-applied':x.state==='Blocked'?'activation-blocked':''}>{x.state}</span></div><small>{x.detail}</small></li>)}</ul></details>
}
