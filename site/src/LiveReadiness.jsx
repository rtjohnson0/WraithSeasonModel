export default function LiveReadiness({rows,now}) {
  const half=rows.filter(p=>/^(half[ -]?time|end of (2nd|second) quarter|end of q2)$/i.test(p.gameStatus||''))
  const quoted=half.filter(p=>p.live&&Number.isFinite(Date.parse(p.live.updatedAt))&&now-Date.parse(p.live.updatedAt)>=0&&now-Date.parse(p.live.updatedAt)<=180000)
  return <aside className="notice" role="status"><strong>Live model validation</strong><p>{half.length} tracked halftime rows · {quoted.length} with recently updated quotes. Wraith live probabilities are being captured for research; public recommendations are not enabled.</p></aside>
}
