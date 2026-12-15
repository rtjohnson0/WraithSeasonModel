import {useState} from 'react'
const fmt=x=>Number.isFinite(x)?x.toFixed(1):'—'
export default function SlateAvailability({games=[]}){
 const [query,setQuery]=useState('')
 const rows=games.map(g=>({game:g,players:[...new Map([...(g.plays||[]),...(g.more||[])].filter(p=>p.rotation||p.availability).map(p=>[p.player_id??(p.team+'/'+p.player),p])).values()]})).filter(x=>x.game.news?.length||x.players.length)
 const visible=rows.filter(({game,players})=>[game.matchup,...players.map(p=>p.player),...(game.news||[]).flatMap(n=>[n.team,...(n.out||[]),...(n.maybe||[])])].join(' ').toLowerCase().includes(query.trim().toLowerCase()))
 return <details className="record-analysis"><summary>Slate injury &amp; rotation overview <span>{rows.length} covered matchups</span></summary><p className="small">Saved pregame context only. Uncertain listings are not confirmed absences. Missing coverage is not evidence that a team is healthy.</p><label className="search"><span className="sr">Search injury overview</span><input type="search" placeholder="Player, team or matchup" value={query} onChange={e=>setQuery(e.target.value)}/></label>
 {visible.map(({game,players})=><section className="day" key={game.id}><h3>{game.matchup}</h3>{(game.news||[]).map(n=><p key={n.team}><b>{n.team}</b> · Out: {n.out?.join(', ')||'None saved'} · Uncertain: {n.maybe?.join(', ')||'None saved'}</p>)}{players.length>0&&<div className="scroll"><table><thead><tr><th>Player</th><th>Projected min</th><th>Recent typical min</th><th>Saved status</th></tr></thead><tbody>{players.map(p=><tr key={p.player_id??(p.team+'/'+p.player)}><th scope="row">{p.player}</th><td>{fmt(p.projMin)}</td><td>{fmt(p.minTypical)}</td><td>{p.availability?.ownStatus||'Not specified'}</td></tr>)}</tbody></table></div>}</section>)}
 {!visible.length&&<p className="notice">No saved context matches this view.</p>}</details>
}
