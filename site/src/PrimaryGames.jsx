import GameMarkets from './GameMarkets.jsx'
import GameRecord from './GameRecord.jsx'
export default function PrimaryGames({site}) {
 return <section className="day"><h1>V2 game markets</h1><p className="small">Moneylines, spreads and over/unders from the V2 pace and efficiency model. Frozen pregame decisions are graded against verified final scores, with separate records for each market. These remain experimental estimates.</p>
 {site.gameMarkets?.games?.length?<GameMarkets data={site.gameMarkets}/>:<p className="notice">No current V2 game markets are available. A previous slate or retired model is not substituted.</p>}
 <GameRecord rows={site.gameRecord}/></section>
}
