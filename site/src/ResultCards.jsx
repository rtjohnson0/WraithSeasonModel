import {useState} from 'react'
import PlayerPortrait from './PlayerPortrait.jsx'
import {statLabel,shortDate,prettyDate} from './format.js'
import './results.scss'
import './result-terminal.scss'
const num=x=>Number.isFinite(x)?Number.isInteger(x)?String(x):x.toFixed(1):'—'
const delta=(actual,projected)=>Number.isFinite(actual)&&Number.isFinite(projected)?`${actual-projected>0?'+':''}${(actual-projected).toFixed(1)}`:'—'
export const resultLabels={WIN:'Hit',LOSS:'Miss',PUSH:'Push',PENDING:'Awaiting final',REVIEW:'In review',VOID:'Did not play'}
export function v3ResultRow(r){const p=r.entry;return {date:p.date,player:p.player,team:p.team,matchup:p.matchup,stat:p.stat,side:p.side,line:p.line,result:r.result,actual:r.actual,proj:p.proj_mean,projectedMinutes:p.proj_min,actualMinutes:r.actualMinutes,tier:p.tier,prob:p.prob,capture:{book:p.book,odds:p.odds,at:p.logged_at,rank:r.shortlistRank,reason:r.reason}}}
function OutcomeComparison({r,final}){
 const prob=Number.isFinite(r.prob)&&r.prob>=0&&r.prob<=1?r.prob:null
 const sign=r.side==='UNDER'?-1:1,margin=final&&Number.isFinite(r.line)?sign*(r.actual-r.line):null
 const metric=(label,projected,actual)=>{const p=Number.isFinite(projected)&&projected>=0?projected:null,a=final&&Number.isFinite(actual)&&actual>=0?actual:null,max=Math.max(p??0,a??0,1);return <section><label>{label} · projected / actual</label><b>{num(p)} / {num(a)}</b><span className="terminal-track" aria-hidden="true"><i style={{width:(p??0)/max*100+'%'}}/></span><span className="terminal-track actual" aria-hidden="true"><i style={{width:(a??0)/max*100+'%'}}/></span></section>}
 const adj=final&&Number.isFinite(r.actualMinutes)&&r.actualMinutes>0&&Number.isFinite(r.projectedMinutes)&&r.projectedMinutes>0&&Number.isFinite(r.proj)?r.proj*r.actualMinutes/r.projectedMinutes:null
 return <section className="terminal-compare" aria-label="Forecast versus outcome"><div>{metric('Production',r.proj,r.actual)}{metric('Workload',r.projectedMinutes,r.actualMinutes)}</div><div className="terminal-rate"><span><label>Saved model probability</label><b>{prob==null?'—':(prob*100).toFixed(1)+'%'}</b></span><span><label>Margin in pick direction</label><b className="terminal-line">{margin==null?'—':(margin>0?'+':'')+num(margin)}</b></span></div>{adj!==null&&<p className="terminal-context">At actual minutes, the saved rate implies <strong>{num(adj)}</strong>. Actual minus that mean: <strong>{delta(r.actual,adj)}</strong>. Descriptive workload sensitivity, not a second prediction.</p>}</section>
}
export function ResultCards({rows=[]}){return <ul className="prop-result-cards result-cards">{rows.map((r,i)=>{
 const final=['WIN','LOSS','PUSH'].includes(r.result)&&Number.isFinite(r.actual),label=resultLabels[r.result]||'In review'
 return <li key={`${r.date}/${r.player}/${r.stat}/${r.side}/${r.line}/${i}`} className={`result-card ${r.result?.toLowerCase()}`}>
  <PlayerPortrait name={r.player} team={r.team}/><span className="res">{label}</span><span className="what"><strong>{r.player}</strong><small>{r.side==='UNDER'?'Under':'Over'} {r.line} {statLabel[r.stat]||r.stat}</small></span>
  <span className="result-matchup">{shortDate(r.date)} · {r.matchup||r.team||'Matchup unavailable'}</span>
  <p className="result-verdict">{final?`Finished with ${num(r.actual)} · line ${r.line}`:r.result==='VOID'?'No played result.':r.result==='REVIEW'?'Final result awaiting verification.':'Game has not been graded yet.'}</p>
  <div className="result-values"><span>Final result<b>{final?num(r.actual):'—'}</b></span><span>Model projection<b>{num(r.proj)}</b></span><span>Minutes played<b>{final?num(r.actualMinutes):'—'}</b></span><span>Minutes projected<b>{num(r.projectedMinutes)}</b></span></div>
  {final&&<div className="result-values" aria-label="Actual minus model projection"><span>Stat difference<b>{delta(r.actual,r.proj)}</b></span><span>Minutes difference<b>{delta(r.actualMinutes,r.projectedMinutes)}</b></span></div>}
  <OutcomeComparison r={r} final={final}/>
  {r.capture&&<details className="v3-original-play"><summary>Original pick details</summary>
   <p>{r.tier==='PAPER'?'Paper selection':r.tier==='LEAN'?'Model lean':'Tracked forecast'}{r.capture.rank>0?` · Shortlist #${r.capture.rank}`:''}</p>
   <p>{r.capture.book||'Book unavailable'} · {Number.isFinite(r.capture.odds)&&r.capture.odds!==0?(r.capture.odds>0?'+':'')+r.capture.odds:'Odds unavailable'}</p>
   <p>Captured {Number.isFinite(Date.parse(r.capture.at))?new Date(r.capture.at).toLocaleString('en-US',{timeZone:'America/New_York',timeZoneName:'short'}):'time unavailable'}</p>
   {!final&&r.capture.reason&&<p>{r.capture.reason}</p>}
  </details>}
  <span className="result-stake-note">{Number.isFinite(r.actualMinutes)&&final?`${num(r.actualMinutes)} actual vs ${num(r.projectedMinutes)} projected min`:'Actual minutes unavailable until verified'} · {r.tier==='PICK'?'Posted stake':'Paper / lean tracking'}</span>
 </li>})}</ul>}
export default function ResultsExplorer({rows=[],title='Player prop results',className='',combo=false}){
 const [date,setDate]=useState('LATEST'),[outcome,setOutcome]=useState('ALL'),[query,setQuery]=useState(''),[stat,setStat]=useState('all'),[limit,setLimit]=useState(6)
 const dates=[...new Set(rows.map(r=>r.date))].sort().reverse(),completed=[...new Set(rows.filter(r=>['WIN','LOSS','PUSH'].includes(r.result)).map(r=>r.date))].sort().reverse(),active=date==='LATEST'?(completed[0]||dates[0]):date
 const dated=rows.filter(r=>active==='ALL'||r.date===active),filtered=dated.filter(r=>(outcome==='ALL'||r.result===outcome)&&(stat==='all'||r.stat===stat)&&`${r.player} ${r.team} ${r.stat}`.toLowerCase().includes(query.toLowerCase())).sort((a,b)=>b.date.localeCompare(a.date)||a.player.localeCompare(b.player))
 const wins=dated.filter(r=>r.result==='WIN').length,losses=dated.filter(r=>r.result==='LOSS').length
 const change=fn=>value=>{fn(value);setLimit(6)}
 return <section className={`result-explorer prop-results ${className}`} aria-label={title}>
  <div className="record-section-head"><div><span className="card-eyebrow">EVERY HIT. EVERY MISS.</span><h2>{title}</h2></div><span className="record-count">Showing {Math.min(limit,filtered.length)} of {filtered.length} results</span></div>
  <div className="record-controls">
   <label>Date<select aria-label={`${title} date`} value={active||''} onChange={e=>change(setDate)(e.target.value)}>{dates.map(d=><option key={d} value={d}>{prettyDate(d)}</option>)}<option value="ALL">All available dates</option></select></label>
   <label>Find a player<input type="search" placeholder="Player, team or stat" value={query} onChange={e=>change(setQuery)(e.target.value)}/></label>
   <label>Market<select aria-label={`${title} market`} value={stat} onChange={e=>change(setStat)(e.target.value)}><option value="all">All {combo?'combos':'stats'}</option>{[...new Set(rows.map(r=>r.stat))].sort().map(s=><option key={s} value={s}>{statLabel[s]||s}</option>)}</select></label>
   <div className="record-result-filter" role="group" aria-label={`${title} outcome`}>{[['ALL','All'],['WIN','Hits'],['LOSS','Misses'],['PUSH','Pushes'],['REVIEW','In review']].map(([id,label])=><button key={id} aria-pressed={outcome===id} onClick={()=>change(setOutcome)(id)}>{label}</button>)}</div>
  </div>
  <div className="record-day-caption"><span>{active==='ALL'?'All available dates':prettyDate(active)} · {wins}–{losses}{wins+losses?` · ${(100*wins/(wins+losses)).toFixed(1)}%`:''}</span><span>Hit rate excludes pending, review, pushes and voids.</span></div>
  {filtered.length?<ResultCards rows={filtered.slice(0,limit)}/>:<p className="notice" role="status">No {combo?'combo':'prop'} results match these filters.</p>}
  {filtered.length>6&&<button className="record-more" aria-expanded={limit>6} onClick={()=>setLimit(limit>=filtered.length?6:Math.min(filtered.length,limit+6))}>{limit>=filtered.length?'Show fewer results':`Show ${Math.min(6,filtered.length-limit)} more results (${filtered.length-limit} remaining)`}</button>}
 </section>
}
