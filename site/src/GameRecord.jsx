import {useState} from 'react'
import {oddsText,shortDate,prettyDate} from './format.js'
import {gameRecordRows,summarizeGameRows} from './gameRecord.js'
import {bookName} from './quote.js'
import {gamePick,coverValue,handicap} from './v3Markets.js'
import './results.scss'
const names={moneyline:'Moneyline',spread:'Spread',total:'Over / Under'}
const outcomes={WIN:'Hit',LOSS:'Miss',PUSH:'Push',PENDING:'Awaiting final',REVIEW:'In review',VOID:'Void'}
const signed=n=>Number.isFinite(n)?`${n>0?'+':''}${n.toFixed(1)}`:'—'
export function GameResultCards({rows=[]}) {return <div className="game-result-grid">{rows.map((r,i)=>{
 const done=['WIN','LOSS','PUSH'].includes(r.result)&&Number.isFinite(r.homeScore)&&Number.isFinite(r.awayScore),margin=done?r.homeScore-r.awayScore:null,actual=done?r.market==='total'?r.homeScore+r.awayScore:r.side===r.home?margin:-margin:null
 return <article className={`game-result ${r.result?.toLowerCase()}`} key={`${r.date}/${r.game_id}/${r.market}/${i}`}>
  <div className="game-result-top"><span>{r.away} <i>@</i> {r.home}</span><span className="outcome">{outcomes[r.result]||'In review'}</span></div>
  <span className="game-result-market">{shortDate(r.date)} · {names[r.market]}</span><h4>{gamePick(r)}</h4>
  <div className="game-result-meta"><span>{oddsText(r.odds)} · {bookName(r.book)}</span><span>{Number.isFinite(r.prob)?`${(100*r.prob).toFixed(1)}% at posting`:'Estimate unavailable'}</span></div>
  <div className="game-final-score"><span>FINAL SCORE</span><strong>{done?`${r.away} ${r.awayScore} – ${r.home} ${r.homeScore}`:'—'}</strong><small>{done?'Verified full-game final':r.result==='REVIEW'?'Awaiting verified result':'Awaiting final score'}</small></div>
  <div className="game-result-proof"><div><span>{r.market==='total'?'Actual total':`${r.side} final margin`}</span><b>{actual==null?'—':r.market==='total'?actual:signed(actual)}</b></div><div><span>{r.market==='total'?'Quoted total':r.market==='spread'?'Quoted handicap':'Win threshold'}</span><b>{r.market==='total'?r.line:r.market==='spread'?signed(handicap(r)):'0'}</b></div><div><span>{r.result==='WIN'?'Cleared by':r.result==='LOSS'?'Missed by':'Beyond threshold'}</span><b>{done?`${Math.abs(coverValue(r)).toFixed(1)} pts`:'—'}</b></div></div>
  {r.reason&&r.result==='REVIEW'&&<p className="small">{r.reason}</p>}<span className="game-result-note">{r.tier==='PICK'?'Posted stake':'Paper / lean tracking · not staked'}</span>
 </article>})}</div>}
export default function GameRecord({rows=[],title='Game-market results'}) {
 const [selected,setSelected]=useState(false),[date,setDate]=useState('LATEST'),[market,setMarket]=useState('all'),[result,setResult]=useState('ALL'),[limit,setLimit]=useState(6)
 const list=gameRecordRows(rows,selected),dates=[...new Set(list.map(r=>r.date))].sort().reverse(),completed=[...new Set(list.filter(r=>['WIN','LOSS','PUSH'].includes(r.result)).map(r=>r.date))].sort().reverse(),active=date==='LATEST'?(completed[0]||dates[0]):date
 const dated=list.filter(r=>active==='ALL'||r.date===active),summary=summarizeGameRows(dated),visible=dated.filter(r=>(market==='all'||r.market===market)&&(result==='ALL'||r.result===result)).sort((a,b)=>b.date.localeCompare(a.date)||`${a.away}${a.home}`.localeCompare(`${b.away}${b.home}`)||a.market.localeCompare(b.market))
 const reset=fn=>value=>{fn(value);setLimit(6)}
 return <section className="record game-record results-workspace" aria-label="Game market results">
  <div className="record-section-head"><div><span className="card-eyebrow">THE GAME MARKETS</span><h2>{title}</h2><p>Exact lines. Final scores. A separate record for every market.</p></div><a className="record-link" href="#/v3-record">V3 record ↗</a></div>
  <div className="record-controls"><label>Date<select aria-label="Game results date" value={active||''} onChange={e=>reset(setDate)(e.target.value)}>{dates.map(d=><option key={d} value={d}>{prettyDate(d)}</option>)}<option value="ALL">All available dates</option></select></label><div className="record-result-filter" role="group" aria-label="Game record scope"><button aria-pressed={!selected} onClick={()=>reset(setSelected)(false)}>All model directions</button><button aria-pressed={selected} onClick={()=>reset(setSelected)(true)}>Selected plays only</button></div><label>Outcome<select aria-label="Game result outcome" value={result} onChange={e=>reset(setResult)(e.target.value)}><option value="ALL">All outcomes</option>{Object.entries(outcomes).map(([k,v])=><option key={k} value={k}>{v}</option>)}</select></label></div>
  <p className="record-period-note">{active==='ALL'?'All available dates':prettyDate(active)} · {selected?'Selected plays only':'Includes paper plays and leans'} · W–L excludes pending, review and pushes.</p>
  <div className="game-record-summary">{summary.map(s=><article key={s.market}><span className="card-eyebrow">{names[s.market]}</span><strong>{s.wins}<i>–</i>{s.losses}</strong><div><span>{s.hitRate===null?'—':`${(100*s.hitRate).toFixed(1)}%`} hit rate</span><span>{s.wins+s.losses} decisions</span></div><small>{s.pending} pending / review · {s.pushes} pushes</small></article>)}</div>
  <div className="record-controls"><div className="record-result-filter" role="group" aria-label="Game result market">{[['all','All markets'],['moneyline','Moneyline'],['spread','Spreads'],['total','Over / Under']].map(([id,label])=><button key={id} aria-pressed={market===id} onClick={()=>reset(setMarket)(id)}>{label}</button>)}</div><span className="record-count">Showing {Math.min(limit,visible.length)} of {visible.length} results</span></div>
  {visible.length?<GameResultCards rows={visible.slice(0,limit)}/>:<p className="notice">No game results match this view.</p>}
  {visible.length>6&&<button className="record-more" aria-expanded={limit>6} onClick={()=>setLimit(limit>=visible.length?6:Math.min(visible.length,limit+6))}>{limit>=visible.length?'Show fewer game results':`Show more game results (${visible.length-limit} remaining)`}</button>}
  <details className="record-method"><summary>How game results are counted</summary><p className="small">The first valid pregame forecast per game and market is frozen with its exact book, line and price. The scorecards use the selected date range and scope. Outcome and market filters narrow the cards only. Pending and review rows never count as wins or losses. No earlier record is rewritten.</p></details>
 </section>
}
