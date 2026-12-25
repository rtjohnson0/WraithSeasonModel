import test from 'node:test'
import assert from 'node:assert/strict'
import {v3Form,v3Reasons,v3OpponentForm} from './v3Analysis.js'
const row=()=>({entry:{date:'2026-12-14',side:'UNDER',line:6,stat:'assists',proj_mean:5.5,proj_min:30},analysis:{recent:Array.from({length:10},(_,i)=>({date:`2026-12-${String(i+1).padStart(2,'0')}`,value:i,minutes:35})),components:[{stat:'assists',perMinute:.18,v2PerMinute:.2}],scenarios:[{probability:.48},{probability:.55}]}})
test('V3 form uses exact direction and line, excludes future games and retains zeros',()=>{
 const r=row();r.analysis.recent.push({date:r.entry.date,value:999},{date:'2026-12-15',value:999})
 const ten=v3Form(r,10),five=v3Form(r,5)
 assert.equal(ten.last5.length,10);assert.equal(ten.last5[0].value,0)
 assert.equal(ten.l5Hits,6);assert.equal(five.l5Hits,1)
 assert.equal(ten.last5.filter(g=>g.value===r.entry.line).length,1)
 r.entry.side='OVER';assert.equal(v3Form(r,10).l5Hits,3)
})
test('V3 reasons separate workload, rate and opposing evidence without changing probability',()=>{
 const r=row();r.entry.prob=.55;const before=JSON.stringify(r)
 const e=v3Reasons(r,v3Form(r,10))
 assert.equal(JSON.stringify(r),before);assert.equal(e.pushes,1)
 assert(e.support.some(s=>s.includes('6 of 9 non-push')))
 assert(e.support.some(s=>s.includes('30.0 projected minutes vs 35.0')))
 assert(e.support.some(s=>s.includes('combined rate corrections')))
 assert(e.against.some(s=>s.includes('workload-sensitive')))
})
test('V3 combo context checks each component and handles unavailable evidence',()=>{
 const r=row();r.entry.stat='pr';r.entry.side='OVER'
 r.analysis.components=[{stat:'points'},{stat:'rebounds'}]
 r.analysis.source={matchup:{opponent:{name:'Boston'},position:[{stat:'points',of:30,rank:2,position:'forwards'},{stat:'rebounds',of:30,rank:29,position:'forwards'}]}}
 const e=v3Reasons(r,v3Form(r))
 assert(e.against.some(s=>s.startsWith('points component:')))
 assert(e.support.some(s=>s.startsWith('rebounds component:')))
 assert.equal(v3Form({entry:r.entry},10).last5.length,0)
})

test('opponent history preserves zero, pushes, smaller samples and no-history distinction',()=>{
 const r=row();r.entry.game_id=20
 assert.equal(v3OpponentForm(r),null)
 r.analysis.opponentHistory={opponent:'BOS',frozen:false,games:[]}
 assert.deepEqual(v3OpponentForm(r).games,[])
 r.analysis.opponentHistory.games=[
  {gameId:1,date:'2025-12-11',opp:'BOS',minutes:30,value:0},
  {gameId:2,date:'2026-11-04',opp:'BOS',minutes:32,value:6},
  {gameId:2,date:'2026-11-04',opp:'BOS',minutes:32,value:6},
  {gameId:3,date:'2026-12-10',opp:'BOS',minutes:28,value:8},
  {gameId:4,date:'2026-12-10',opp:'NYK',minutes:28,value:1},
  {gameId:20,date:'2026-12-14',opp:'BOS',minutes:40,value:1},
  {gameId:21,date:'2026-12-15',opp:'BOS',minutes:35,value:2},
 ]
 const result=v3OpponentForm(r)
 assert.deepEqual(result.games.map(g=>g.outcome),['Hit','Push','Miss'])
 assert.equal(result.hits,1);assert.equal(result.pushes,1);assert.equal(result.avg,14/3)
})
