import test from 'node:test'
import assert from 'node:assert/strict'
import {activationRows} from './v3Activation.js'
test('distinguishes applied per-market receipts from research and selection-only',()=>{
 const row={entry:{stat:'points',player_id:7},next:{team:{available:true,players:[{playerId:7,before:22,minutes:24}],residualMinuteTrials:[{playerId:7,before:22,candidate:25,games:8}],residualMinutesApplied:false},contextTrials:{'player-residual':{over:.6},'usage-residual':{over:.58}},contextActivation:{stat:'points',method:'player-residual',gate:{N:100,Days:7,BaseLoss:.69,TestLoss:.67}},headToHead:{factors:[1,1,1,1],gates:{points:{Active:true}}},selectionEvidence:{mainBlocked:true,adaptive:{qualified:true,support:80,dates:8}}}}
 const rows=activationRows(row),state=label=>rows.find(x=>x.label===label)?.state
 assert.equal(state('Joint team rotation'),'Applied');assert.equal(state('Player-specific minutes'),'Research only');assert.equal(state('Player-specific rate correction'),'Applied');assert.equal(state('Teammate usage correction'),'Research only');assert.equal(state('Historical head-to-head'),'Not recorded')
 assert.equal(state('Main selection guard'),'Blocked');assert.equal(state('Adaptive ranking evidence'),'Selection only')
 assert.equal(rows.filter(x=>x.state==='Applied').length,2)
})
test('absent, slim and mismatched receipts never imply application',()=>{
 assert.deepEqual(activationRows({entry:{}}),[])
 const rows=activationRows({entry:{stat:'assists',player_id:1},next:{contextActivation:{stat:'points',method:'player-residual'},contextTrials:{'player-residual':{over:.61}},team:{residualMinutesApplied:true,residualMinuteTrials:[{playerId:2}]},calibration:{active:false}}})
 assert.equal(rows.filter(x=>x.state==='Applied').length,0)
 assert.equal(rows.find(x=>x.label==='Player-specific rate correction').state,'Research only')
})

test('unchanged allocation and absent uncertainty do not count as applied',()=>{
 const rows=activationRows({entry:{player_id:4,stat:'points'},next:{team:{available:true,players:[{playerId:4,before:20,minutes:20}]}}})
 assert.equal(rows.find(x=>x.label==='Joint team rotation').state,'Unchanged')
 assert.equal(rows.find(x=>x.label==='Workload uncertainty').state,'Not recorded')
})
