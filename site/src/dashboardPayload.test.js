import {test} from 'node:test'
import assert from 'node:assert/strict'
import {dashboardPayloads,dashboardProfile} from './dashboardPayload.js'
const row=(date,id,result='PENDING')=>({entry:{date,player_id:id,player:'Player '+id,team:'X',tier:'PAPER'},result,actual:result==='WIN'?12:undefined,analysis:{recent:Array(20).fill({value:12})}})
test('public homepage and latest board do not carry old evidence or research logs',()=>{
 const current=row('2026-12-20',1),previous=row('2026-12-19',2,'WIN'),older=row('2026-12-18',3,'WIN')
 const v3={policy:'v3-opportunity-v1',date:'2026-12-20',props:[current,previous,older],combos:[],games:[],liveProps:[current],archive:{props:[older]}}
 const site={generatedAt:'now',v3,v2:{board:{date:'2026-12-20'}},playerResearch:{through:'2026-12-19',players:[{id:4,name:'Other',games:[{points:1}]}]}}
 const p=dashboardPayloads(site)
 assert.deepEqual(p['v3-board'].v3.props[0].entry,current.entry)
 assert.equal(p['v3-board'].v3.props[0].analysis,undefined)
 assert.deepEqual(p['v3-board'].v3.liveProps,[current])
 assert.equal(p['v3-board'].v3.archive,undefined)
 assert.equal(p['v3-board'].v3HistoryDeferred,true)
 assert.deepEqual(p['v3-history'].v3,v3)
 assert.deepEqual(p.players.playerResearch,site.playerResearch)
 assert.deepEqual(p.core.v2,site.v2)
 assert.equal(p.core.v3,undefined)
 assert.equal(p.home.v3.props.length,2)
 assert.equal(p.home.v3.props[1].result,'WIN')
 assert.equal(p.home.v3.props[0].analysis,undefined)
 assert.equal(p.home.playerResearch.players.length,4)
 assert.equal(p.home.playerResearch.players[0].games,undefined)
 assert.equal(site.v3.props.length,3)
})
test('routes preserve full historical and player views and tolerate missing V3',()=>{
 assert.equal(dashboardProfile('v3'),'v3-board')
 assert.equal(dashboardProfile('v3',true),'v3-history')
 assert.equal(dashboardProfile('v3-record'),'v3-record')
 assert.equal(dashboardProfile('v3-record',true),'v3-history')
 assert.equal(dashboardProfile('players'),'players')
 assert.equal(dashboardProfile('board'),'core')
 assert.equal(dashboardPayloads({sample:true}).home.sample,true)
})

test('record payload keeps exact grading, calibration, archives; player profile keeps displayed research',()=>{
 const current={...row('2026-12-20',1,'WIN'),marketOver:.53,actualMinutes:26,shortlistRank:1,shortlistPolicy:'first-slate-top15-v1',next:{team:{players:Array(20).fill({minutes:30})},selectionEvidence:{mainBlocked:false}},variants:{full:.6},analysis:{recent:[{date:'2026-12-18',value:12}],source:{matchup:{opponent:{name:'X'}},lineup:{available:true},other:Array(100).fill('detail')},scenarios:[{minutes:24}]}}
 const report={props:[current],combos:[],liveProps:[current],archive:{props:[current]},scores:[{n:1}]}
 const p=dashboardPayloads({v3:report})
 const r=p['v3-record'].v3.props[0]
 assert.deepEqual(r.entry,current.entry)
 for(const k of ['result','actual','actualMinutes','marketOver','shortlistRank','shortlistPolicy','variants'])assert.deepEqual(r[k],current[k])
 assert.equal(r.next.team,undefined)
 assert.equal(r.analysis,undefined)
 assert.equal(p['v3-record'].v3.liveProps,undefined)
 assert.deepEqual(p['v3-record'].v3.archive.props[0],r)
 assert.deepEqual(p['v3-record'].v3.scores,report.scores)
 assert.deepEqual(p['v3-history'].v3,report)
 const player=p.players.v3.props[0]
 assert.deepEqual(player.analysis.recent,current.analysis.recent)
 assert.deepEqual(player.analysis.scenarios,current.analysis.scenarios)
 assert.deepEqual(player.analysis.source.matchup,current.analysis.source.matchup)
 assert.deepEqual(player.analysis.source.lineup,current.analysis.source.lineup)
 assert.equal(player.analysis.source.other,undefined)
 assert.ok(JSON.stringify(p['v3-record']).length<JSON.stringify(p['v3-history']).length)
})

test('board omits duplicated frozen research only when current live collections are authoritative',()=>{
 const detail={...row('2026-12-20',1),analysis:{recent:Array(1000).fill({date:'2026-12-19',points:28})}}
 const v3={date:detail.entry.date,props:[detail],combos:[detail],liveProps:[detail]}
 const all=dashboardPayloads({v3}),board=all['v3-board'].v3
 assert.equal(board.props[0].analysis,undefined)
 assert.deepEqual(board.liveProps[0],detail)
 assert.deepEqual(board.combos[0],detail)
 assert.deepEqual(all['v3-history'].v3,v3)
 assert.ok(JSON.stringify(board).length<JSON.stringify(v3).length*.8)
})
