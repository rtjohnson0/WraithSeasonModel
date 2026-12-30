import test from 'node:test'
import assert from 'node:assert/strict'
import {replay} from './v3VolumeReplay.mjs'
const date='2026-12-25'
const row=(prob,result,odds=-110)=>({entry:{date,prob,odds,logged_at:date+'T12:00Z',tip:date+'T13:00Z'},variants:{full:prob,minutes:prob,opportunity:prob,context:prob},result})
const run=rows=>replay([{date,wins:1,losses:1}],rows,date,date,'confidence').at(-1)
test('exclude late captures and never replace unresolved selections',()=>{
 const late=row(.9,'WIN')
 late.entry.logged_at=late.entry.tip
 const t=run([late,row(.8,'REVIEW'),row(.7,'LOSS'),row(.6,'WIN')])
 assert.equal(t.excluded,1)
 assert.equal(t.unresolved,1)
 assert.equal(t.units,-1)
 assert.equal(t.v3Wins,0)
})
test('price returns use both odds signs and shortages remain explicit',()=>{
 assert.equal(run([row(.6,'WIN',150),row(.7,'WIN',-200)]).units,2)
 assert.equal(run([row(.6,'LOSS')]).shortage,1)
 assert.throws(()=>run([]),/Missing V3/)
})
