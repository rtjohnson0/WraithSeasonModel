import {useState} from 'react'
import GameMarkets from './GameMarkets.jsx'
import GameRecord from './GameRecord.jsx'
import {Seg} from './Board.jsx'
export default function PrimaryGames({site}) {
 const [view,setView]=useState('board')
 return <section className="day"><header className="record-hub"><div><span className="card-eyebrow">V2 / GAME MARKETS</span><h1>Moneylines, spreads &amp; totals</h1></div><a className="record-link" href="#/v3-record">V3 results ↗</a></header><p className="small">Frozen pregame decisions, graded against verified final scores. Separate records for each market.</p>
 <Seg label="Game market view" value={view} onChange={setView} options={[["board","Today's matchups"],["record","Results & record"]]}/>
 {view==='board'?(site.gameMarkets?.games?.length?<GameMarkets data={site.gameMarkets}/>:<p className="notice">No current V2 game markets are available. A previous slate or retired model is not substituted.</p>):<GameRecord rows={site.gameRecord}/>}
 </section>
}
