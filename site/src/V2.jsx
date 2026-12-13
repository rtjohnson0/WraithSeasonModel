import { useState } from 'react'
import Board, { Seg } from './Board.jsx'
import Combos from './Combos.jsx'
import Record, { Table, ResultList } from './Record.jsx'
import { statLabel } from './format.js'
import GamePace from './GamePace.jsx'
import { v2MarketSource } from './v2MarketSource.js'

// The challenger model: the same board, combos and record pages, fed with V2's plays and results.
export default function V2({ site }) {
  const [tab, setTab] = useState('board')
  const [recordType, setRecordType] = useState('singles')
  const v2 = site.v2
  if (!v2) {
    return (
      <section className="day">
        <h1>V2 test</h1>
        <p className="notice">V2 has not run yet. It appears after the next scheduled run.</p>
      </section>
    )
  }
  const view = { ...site, modelLabel: 'V2', hideGameRecord:true, gameRecord:[], gameMarkets:v2MarketSource(site), comboHealth:null, board: v2.board, record: v2.record, archive:v2.archive, historicalCombos:v2.historicalCombos, combos: v2.combos, lines: null }
  return (
    <div className="v2page">
      <section className="day">
        <h1>V2 test</h1>
        <p className="small">Experimental model · separate picks and record · paper tracking.</p>
        {['rotation-v1','rotation-v2','rotation-v3','rotation-v4'].includes(v2.info?.policy) && <p className="notice">Rotation research evaluates confirmed absences and team minutes. {['rotation-v3','rotation-v4'].includes(v2.info?.policy) ? 'The lineup-composition experiment projects replacement minutes and learns production associations across teams.' : 'The supported-only policy retains baseline minutes when evidence is insufficient.'} Questionable-player scenarios appear inside each play. This version has a fresh, separate record.</p>}
        <div className="v2-status"><span><b>{v2.board?.plays||0}</b> plays on this board</span><span><b>{v2.info?.strong||0}</b> strong</span><span><b>{v2.info?.lean||0}</b> leans</span><a href="#/lab">View V2.1 Lab ↗</a><a href="#/about">How V2 works ↗</a></div>
        <Seg
          label="V2 section"
          value={tab}
          onChange={setTab}
          options={[
            ['board', 'Board'],
            ['combos', 'Combos'],
            ['record', 'Record'],
            ['games', 'Game markets'],
          ]}
        />
      </section>
      {tab === 'board' && <Board site={view} />}
      {tab === 'combos' && <Combos site={view} />}
      {tab === 'record' && <>
        <Seg label="V2 results" value={recordType} onChange={setRecordType} options={[["singles","Player props"],["combos","Combo results"]]}/>
        {recordType === 'singles' && <Record site={view} />}
        {recordType === 'combos' && <section className="record" aria-label="V2 combo results">
          <h2>V2 combo results</h2>
          <p className="small">PRA, PR, PA and RA are graded against each player's full-game final totals. This combo record is separate from the V2 singles record. Research comparisons remain tracked at zero stake.</p>
          {v2.combos?.rows?.length ? <>
            <Table rows={v2.combos.rows.map(r=>({...r,name:statLabel[r.name] || r.name}))}/>
            <ResultList rows={v2.combos.recent || []}/>
          </> : <p className="notice">No verified V2 combo results yet. Logged pregame combos are graded when matching final stats are available; missing finals remain pending.</p>}
        </section>}
      </> }
      {tab === 'games' && <GamePace site={site} />}
    </div>
  )
}
