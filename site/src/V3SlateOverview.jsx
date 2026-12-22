import {statLabel,oddsText} from './format.js'
import {wraithModelScore} from './v3Score.js'
import {priceContext} from './v3Presentation.js'
import PlayerPortrait from './PlayerPortrait.jsx'
import './slate-overview.scss'
const pct=v=>Number.isFinite(v)?(v*100).toFixed(1)+'%':'—'
export function CompactForecast({row}){
 const p=row.entry,score=wraithModelScore(row),edge=priceContext(row).edge
 return <article className="compact-forecast"><div className="compact-forecast-head"><PlayerPortrait name={p.player} team={p.team}/><div><strong>{p.player}</strong><small>{p.team} · Full game</small></div><div className="compact-forecast-prob"><b>{pct(p.prob)}</b><small>V3 estimate</small></div></div><div className="compact-forecast-ticket"><strong className={p.side==='UNDER'?'is-under':'is-over'}>{p.side} {p.line} {statLabel[p.stat]||p.stat}</strong><b>{oddsText(p.odds)}</b></div><div className="compact-forecast-metrics"><span>Projection<b>{Number.isFinite(p.proj_mean)?p.proj_mean.toFixed(1):'—'}</b></span><span>Minutes<b>{Number.isFinite(p.proj_min)?p.proj_min.toFixed(1):'—'}</b></span><span>Wraith Score<b>{score?.value.toFixed(1)??'—'}</b></span></div><small>Estimated edge {edge==null?'—':(edge>=0?'+':'')+(edge*100).toFixed(1)+' pp'} · saved pregame price</small></article>
}
export default function V3SlateOverview({groups,compact,onCompact}){
 const rows=groups.flatMap(g=>g.rows),initial=groups.flatMap(g=>g.rows.slice(0,4)),markets=new Map(),players=new Map()
 for(const r of rows){const p=r.entry,market=markets.get(p.stat)||{n:0,first:0};market.n++;markets.set(p.stat,market);const k=[p.date,p.game_id,p.player_id||p.player].join('/'),a=players.get(k)||{name:p.player,n:0};a.n++;players.set(k,a)}
 for(const r of initial)markets.get(r.entry.stat).first++
 const secondary=groups.reduce((n,g)=>n+(g.secondary?.length||0),0),mainGames=groups.filter(g=>g.rows.length>0).length
 const watchlist=groups.reduce((n,g)=>n+(g.watchlist?.length||0),0),covered=groups.filter(g=>g.rows.length||g.secondary?.length||g.watchlist?.length||g.researchOnly?.length).length
 const shared=[...players.values()].filter(p=>p.n>1).sort((a,b)=>b.n-a.n)
 return <section className="slate-overview v3-panel"><header><div><span className="v3-eyebrow">FILTERED SLATE / COVERAGE</span><h3>{mainGames} of {groups.length} matchups · {rows.length} qualifying forecasts{secondary>0?' · '+secondary+' secondary options':''}</h3><p className="v3-note">{covered} of {groups.length} matchups have visible forecast or research coverage{watchlist?' · '+watchlist+' watchlist forecasts (not plays)':''}.</p></div><label><input type="checkbox" checked={compact} onChange={e=>onCompact(e.target.checked)}/> Compact cards</label></header><div className="slate-market-grid">{[...markets.entries()].map(([stat,m])=><div key={stat}><span>{statLabel[stat]||stat}</span><b>{m.n}</b><small>{m.first} among initial cards</small><i><em style={{width:(m.n/Math.max(1,rows.length))*100+'%'}}/></i></div>)}</div><p className="v3-note">{shared.length} player-games have multiple qualifying markets. Related props can share outcomes; do not treat them as independent. Initial counts reflect the collapsed layout before per-game expansion.</p>{shared.length>0&&<details><summary>Most repeated players</summary><p className="v3-note">{shared.slice(0,8).map(x=>x.name+' ('+x.n+')').join(' · ')}</p></details>}</section>
}
