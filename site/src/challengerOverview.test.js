import test from 'node:test'
import assert from 'node:assert/strict'
import {challengerRows,revisions} from './challengerOverview.js'
test('zero support is unavailable, not zero error',()=>{
 const rows=challengerRows({learnedMinutesComparison:{players:0,dates:0,incumbentMAE:0,shadowMAE:0}})
 const r=rows.find(r=>r.label==='Learned minutes')
 assert.equal(r.n,0);assert.equal(r.base,null);assert.equal(r.result,'No matched results')
})
test('matched score and revision are kept separate',()=>{
 const old={revision:'joint',ensembleScores:[{scope:'props/all',n:100,dates:7,baseLoss:.69,testLoss:.68,marketLoss:.685}]}
 const current={revision:'production',archive:old,learnedMinutesComparison:{players:40,dates:3,incumbentMAE:4.2,shadowMAE:4.1,incumbent:[{name:'props/all',n:70,days:3,logLoss:.69}],shadow:[{name:'props/all',n:69,days:3,logLoss:.68}]}}
 assert.deepEqual(revisions(current),[current,old])
 const rows=challengerRows(current)
 assert.equal(rows.find(r=>r.label==='Learned minutes').result,'Lower error')
 assert.equal(rows.find(r=>r.label==='Learned minutes · Singles').n,0)
 assert.equal(rows.find(r=>r.label==='Stat ensemble · Singles').n,0)
 assert.equal(challengerRows(old).find(r=>r.label==='Stat ensemble · Singles').market,.685)
})
