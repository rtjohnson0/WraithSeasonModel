import V3ProjectionChart from './V3ProjectionChart.jsx'
import V3PlayerResearch from './V3PlayerResearch.jsx'
import {NextEvidence} from './V3Evidence.jsx'
import {UpgradeDetails} from './V3Research.jsx'
import {RecentForm,FormRange} from './PropVisuals.jsx'
import {FormBars} from './Charts.jsx'
import {v3Form,v3Reasons,v3OpponentForm} from './v3Analysis.js'
import {statLabel} from './format.js'
import {defenseEffect} from './matchup.js'
const dec=x=>Number.isFinite(x)?x.toFixed(1):'—'
const pc=x=>Number.isFinite(x)?`${(100*x).toFixed(1)}%`:'—'
export function V3RecentForm({row,value,onChange}){const p=v3Form(row,value),pushes=p.last5.filter(g=>g.value===p.line).length;return <section className="v3-form-block" aria-label={`${p.player} recent form`}><div className="v3-form-heading"><span>Recent form <small>at {p.line} {p.side.toLowerCase()}</small></span><FormRange p={p} value={value} onChange={onChange}/></div><RecentForm p={p}/>{p.last5.length>0&&<p><span><b>{p.l5Hits}/{p.last5.length}</b> hits{pushes?` · ${pushes} push${pushes>1?'es':''}`:''}</span><span>Avg {dec(p.l5Avg)} · oldest → newest</span></p>}</section>}
export function V3ReasonHeadline({row,count}){const e=v3Reasons(row,v3Form(row,count));const text=e.sensitive?'Minutes-sensitive: compare lower and higher workloads.':e.support[0]||e.against[0];return text?<p className={`v3-reason-headline ${e.sensitive?'watch':''}`}>{text}</p>:null}
export function V3OpponentHistory({row}){
 const h=v3OpponentForm(row),p=row.entry
 return <section className="v3-opponent-history">
 <h4>{h?`Last 5 vs ${h.opponent}`:'Last 5 vs this opponent'}</h4>
 {!h?<p className="v3-note">Opponent history is unavailable for this forecast.</p>:h.games.length===0?<p className="v3-note">No verified previous games against {h.opponent} in the available history.</p>:<>
 <div className="v3-h2h-summary"><span><b>{h.games.length}</b> game{h.games.length!==1?'s':''} available</span><span><b>{h.hits}/{h.games.length}</b> hits at {p.line}{h.pushes?` · ${h.pushes} push${h.pushes!==1?'es':''}`:''}</span><span><b>{dec(h.avg)}</b> average</span></div>
 <div className="v3-h2h-table"><table><thead><tr><th scope="col">Date / game</th><th scope="col">{statLabel[p.stat]||p.stat}</th><th scope="col">Min</th><th scope="col">At line</th></tr></thead><tbody>{[...h.games].reverse().map(g=><tr key={g.gameId||g.date}><td>{g.date}<small>{g.home?'vs':'@'} {h.opponent}{g.prior?' · prior season':''}</small></td><td>{dec(g.value)}</td><td>{dec(g.minutes)}</td><td className={g.outcome.toLowerCase()}>{g.outcome}</td></tr>)}</tbody></table></div>
 <p className="v3-note">Compared with this forecast’s {p.side.toLowerCase()} {p.line} line, not historical market lines. {h.frozen?'Saved before the forecast.':'Refreshed from earlier final box scores; not frozen at capture.'} Past results are context, not a probability estimate.</p>
 </>}
 </section>
}
function WorkloadReview({row}){
 const risk=row.next?.minuteRisk,s=row.next?.shotProfile,m=row.entry?.proj_min
 const nodes=Array.isArray(risk?.nodes)?risk.nodes.filter(Number.isFinite).sort((a,b)=>a-b):[]
 const show=nodes.length===21&&nodes[0]>=0&&nodes[20]>0&&risk.n>0
 const shooting=Number.isFinite(m)&&m>0&&s?.games>0&&Number.isFinite(s.fgaPerMinute)&&Number.isFinite(s.threeAPerMinute)
 return <section><h4>Minutes and shot volume</h4>
 <p>Projected minutes <b>{dec(m)}</b></p>
 {show?<p>Research range (10th–90th percentile) <b>{dec(nodes[2])}–{dec(nodes[18])} min</b> · {risk.n} observations over {risk.days} days</p>:<p>Workload range unavailable for this capture.</p>}
 {shooting&&<><p>At these minutes, rates from {s.games} comparable games imply {dec(m*s.fgaPerMinute)} field goal attempts, including {dec(m*s.threeAPerMinute)} threes.</p>
 <p>Three-point accuracy {s.threeConversionKnown?pc(s.threePercent):'unavailable'}{Number.isFinite(s.threeAttemptSD)&&<> · Attempt standard deviation {dec(s.threeAttemptSD)}</>}</p>
 <small>Historical rates only. These figures do not establish a change to the pick.</small></>}
 </section>
}
export default function V3PropAnalysis({row,count=5}){
 const p=v3Form(row,count),a=row.analysis,e=v3Reasons(row,p),source=a?.source,lineup=source?.lineup
 return <div className="v3-prop-analysis">
 <V3OpponentHistory row={row}/>
 <WorkloadReview row={row}/>
 <V3ProjectionChart row={row}/>
 <section><h4>Why this {p.side==='UNDER'?'Under':'Over'} {p.line}?</h4><div className="v3-reason-grid">{[[e.support,'Supports this side','support'],[e.against,'Works against it','against']].map(([rows,label,tone])=><div key={tone} className={tone}><b>{label}</b>{rows.length?<ul>{rows.map((r,i)=><li key={i}>{r}</li>)}</ul>:<p>No additional {tone==='support'?'supporting':'opposing'} signal is available in these saved inputs.</p>}</div>)}</div></section>
 {p.last5.length>0&&<section className="v3-detail-charts"><figure><figcaption>Last {p.last5.length} · {statLabel[p.stat]} vs {p.line}</figcaption><FormBars games={p.last5} line={p.line} lineLabel={`line ${p.line}`} side={p.side}/></figure><figure><figcaption>Minutes played vs {dec(p.projMin)} projected</figcaption><FormBars games={p.last5.map(g=>({...g,value:g.minutes}))} line={p.projMin} lineLabel={`${dec(p.projMin)} min`} side={p.side} tone="minutes"/></figure><p className="v3-note">{a?.historyFrozen?'This history was saved before tip with the forecast.':'Earlier-game display history is refreshed from complete final box scores. It is not a reconstruction of the model’s knowledge at capture.'} Earlier seasons are marked on the charts. Historical hits do not establish the current probability.</p></section>}
 <details className="v3-stage-details"><summary>Player research workspace · saved history &amp; workload</summary><V3PlayerResearch row={row}/></details>
 <section><h4>Minutes → this exact line</h4><p className="v3-note">Keep the saved V3 rates and quoted {p.line} line fixed, then shift the minutes distribution. These are sensitivity checks, not separate picks or probabilities of playing those minutes.</p>
 {a?.scenarios?.length>0?<><div className="v3-workload-stages"><span>V2 workload<b>{dec(a.baselineMinutes)}</b></span><span>Minutes model<b>{dec(a.locationMinutes)}</b></span><span>V3 used<b>{dec(a.projectedMinutes)}</b></span></div><div className="v3-analysis-table"><table><thead><tr><th>Workload</th><th>Min</th><th>Projection</th><th>{p.side==='UNDER'?'Under':'Over'} {p.line}</th></tr></thead><tbody>{a.scenarios.map(s=><tr key={s.name} className={s.name==='V3 forecast'?'is-used':''}><td>{s.name}</td><td>{dec(s.minutes)}</td><td>{dec(s.projection)}</td><td>{pc(s.probability)}</td></tr>)}</tbody></table></div><p className="v3-note">At the final V3 rates, the workload difference from V2 contributes {a.minutesStatDelta>0?'+':''}{dec(a.minutesStatDelta)} projected {statLabel[p.stat]?.toLowerCase()||p.stat}. Rate changes are separate.</p></>:<p className="v3-note">The saved minutes distribution is unavailable for this forecast.</p>}
 </section>
 {a?.components?.length>0&&<section><h4>{a.components.length>1?'What makes up this combo':'Production per minute'}</h4><div className="v3-analysis-table"><table><thead><tr><th>Stat</th><th>V2 / min</th><th>V3 / min</th><th>V3 projection</th></tr></thead><tbody>{a.components.map(c=><tr key={c.stat}><td>{statLabel[c.stat]}</td><td>{c.v2PerMinute.toFixed(3)}</td><td>{c.perMinute.toFixed(3)}</td><td>{dec(c.projection)}</td></tr>)}</tbody></table></div><p className="v3-note">{a.components.length>1?'Components share the minutes draw and retain the fixed research correlation model. These are summed stat means, not independently multiplied probabilities.':'The final rate includes inherited V2 context and any active V3 context/opportunity correction.'}</p></section>}
 <section><h4>Lineups & absences at capture</h4>{lineup?<><p className="v3-note">{lineup.ownStatus?`Player status: ${lineup.ownStatus}. `:''}{lineup.confirmedOut?.length?`Confirmed teammate absences: ${lineup.confirmedOut.map(s=>s.player||'Unnamed player').join(', ')}.`:'No named confirmed teammate absence was saved.'}</p><p className="v3-note">Inherited V2 rotation: {lineup.reason||'No additional rotation note saved.'} {lineup.allocationApplied?'Its workload allocation was applied before the V3 correction.':'An unsupported allocation was not forced into the forecast.'}</p>{[['Teammate replacement roles',lineup.ownReplacements],['Opponent replacement roles',lineup.opponentReplacements]].map(([label,rows])=>rows?.length>0&&<details key={label} className="v3-lineup-table"><summary>{label}</summary><p className="v3-note">Projected roles from the saved pregame context, not guaranteed starters.</p><div className="v3-analysis-table"><table><thead><tr><th>Player / role</th><th>Baseline min</th><th>Projected min</th></tr></thead><tbody>{rows.map(r=><tr key={r.playerId}><td>{r.player||'Unknown'} · {r.position||'Unknown role'}</td><td>{dec(r.baseline)}</td><td>{dec(r.projected)}</td></tr>)}</tbody></table></div></details>)}</>:<p className="v3-note">Named lineup details were not saved with this earlier forecast. They are not inferred from later injuries or lineups.</p>}</section>
 <details className="v3-stage-details"><summary>Advanced joint rotation, rates & calibration evidence</summary><NextEvidence row={row}/></details><details className="v3-stage-details"><summary>Inherited V3 minutes & opportunity stage</summary><UpgradeDetails row={row}/></details><section><h4>How defense enters the rate model</h4>{source?.modelNotes&&Object.keys(source.modelNotes).length?Object.entries(source.modelNotes).map(([stat,note])=><div className="v3-defense-note" key={stat}><b>{statLabel[stat]} · inherited V2 model</b><p>{defenseEffect(note).text}</p><details><summary>Saved fitted-model notes</summary><p>{note}</p></details></div>):<p className="v3-note">A measured defense-rate explanation was not saved for this earlier forecast. A displayed rank alone cannot tell us the size of its model effect.</p>}<p className="v3-note">Matchup rankings describe earlier production. Fitted defense-rate changes, rotation effects and V3 corrections are separate; the ranking is not directly added to the hit percentage.</p></section>
 </div>
}
