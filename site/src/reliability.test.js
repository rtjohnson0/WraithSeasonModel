import test from 'node:test'
import assert from 'node:assert/strict'
import {reliability} from './reliability.js'
test('chosen-side calibration excludes pushes and pending; market comparison uses same questions',()=>{
 const rows=[{entry:{prob:.65,side:'UNDER',date:'a'},marketOver:.4,result:'WIN',actual:2},{entry:{prob:.65,side:'OVER',date:'b'},marketOver:.6,result:'LOSS',actual:0},{entry:{prob:.65},result:'PUSH',actual:1},{entry:{prob:.65},result:'WIN'}]
 const r=reliability(rows);assert.equal(r.n,2);assert.equal(r.days,2);assert.equal(r.bins[0].y,.5);assert.equal(r.bins[0].p,.65);assert.equal(r.matched,2);assert(r.bookBrier<r.modelBrier)
})
test('empty and unsupported book values remain unavailable',()=>{assert.equal(reliability([]).log,null);assert.equal(reliability([{entry:{prob:.6,side:'UNDER'},marketOver:0,result:'WIN',actual:0}]).matched,0)})
