import test from 'node:test'
import assert from 'node:assert/strict'
import {playerWorkloads} from './rotationIntel.js'
test('earliest saved workload selected once, missing minutes never become errors',()=>{const p={date:'2026-12-16',game_id:1,player_id:2,proj_min:30,logged_at:'2026-12-16T16:00:00Z',stat:'points'};const a={entry:p,result:'WIN',actual:2,actualMinutes:34};const b={entry:{...p,proj_min:40,logged_at:'2026-12-16T17:00:00Z'}};assert.equal(playerWorkloads([b,a])[0].error,4);assert.equal(playerWorkloads([{...a,actualMinutes:0}])[0].error,null)})

test('current rotation capture never borrows outdated frozen player minutes',async()=>{
 const {rotationCaptureRows,hasRotationCapture}=await import('./rotationIntel.js')
 const date='2026-12-21',old={entry:{date,proj_min:14}},fresh={entry:{date,proj_min:26}},past={entry:{date:'2026-12-20'}}
 const report={date,props:[old,past],liveProps:[fresh],liveCombos:[]}
 assert.equal(hasRotationCapture(report,date),true)
 assert.deepEqual(rotationCaptureRows(report,date),[fresh])
 assert.deepEqual(rotationCaptureRows(report,date,'frozen'),[old])
 assert.deepEqual(rotationCaptureRows(report,'2026-12-20'),[past])
 assert.deepEqual(rotationCaptureRows({...report,liveProps:[]},date),[])
 assert.deepEqual(rotationCaptureRows({...report,liveProps:undefined,liveCombos:undefined},date),[old])
})
