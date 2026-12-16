import test from 'node:test'
import assert from 'node:assert/strict'
import {reviewedLosses,lossClusters} from './lossReview.js'
test('decomposes verified loss only and separates missing workload',()=>{
 const entry={player:'A',date:'2026-12-15',game_id:1,player_id:2,side:'UNDER',line:10,proj_min:20,proj_mean:9}
 const rows=reviewedLosses({props:[{entry,result:'LOSS',actual:15,actualMinutes:25},{entry,result:'LOSS',actual:15},{entry,result:'WIN',actual:8,actualMinutes:25}]})
 assert.equal(rows.length,2);assert.equal(rows[0].adjusted,11.25);assert.equal(rows[0].rateError,3.75);assert.equal(rows[0].crossed,true);assert.equal(rows[1].valid,false);assert.equal(lossClusters(rows)[0].n,2)
})
test('a mean already on the losing side is not a minutes-driven crossing',()=>{
 const entry={player:'B',date:'2026-12-15',game_id:1,side:'OVER',line:10,proj_min:20,proj_mean:9}
 assert.equal(reviewedLosses({props:[{entry,result:'LOSS',actual:5,actualMinutes:15}]})[0].crossed,false)
})
