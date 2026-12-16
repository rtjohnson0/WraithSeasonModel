import {savedQuotes} from './quoteAudit.js'
import {bookName,clock} from './quote.js'
import {oddsText} from './format.js'
export default function V3QuoteAudit({row}){
 const p=row.entry,quotes=savedQuotes(p)
 return <section><h4>Saved sportsbook capture</h4><p className="v3-note">Original {bookName(p.book)} · {p.side} {p.line} · {oddsText(p.odds)}. Forecast logged {clock(p.logged_at)}; quote captured {clock(p.quote_at)}; provider update {clock(p.source_updated_at)}.</p>{quotes.length?<div className="v3-analysis-table"><table><thead><tr><th>Book / source</th><th>Line</th><th>Over / Under</th><th>Capture</th></tr></thead><tbody>{quotes.map((q,i)=><tr key={i} className={q.sameLine?'is-used':''}><td>{bookName(q.book)} · {q.source||'Unknown source'}</td><td>{q.line} · {q.sameLine?'Same line':'Different line'}</td><td>{oddsText(q.overOdds)} / {oddsText(q.underOdds)}</td><td>{clock(q.capturedAt)}</td></tr>)}</tbody></table></div>:<p className="v3-note">No timestamp-verified alternate book quotes exported for this forecast.</p>}<p className="v3-note">Prices at different lines are not comparable using this forecast probability. This is one saved snapshot, not a time series or a true closing quote. The separate near-tip audit is not exported at player level; closing-line movement is unavailable here.</p></section>
}
