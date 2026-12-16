import test from 'node:test'
import assert from 'node:assert/strict'
import {savedQuotes} from './quoteAudit.js'
test('quote comparisons retain different lines but reject future or invalid snapshots',()=>{
 const q={book:'a',line:5.5,overOdds:-110,underOdds:-110,capturedAt:'2026-12-16T18:00:00Z',updatedAt:'2026-12-16T17:59:00Z'}
 const p={line:5.5,side:'UNDER',tip:'2026-12-16T23:00:00Z',logged_at:'2026-12-16T19:00:00Z',book_quotes:[q,{...q,book:'b',line:6.5},{...q,book:'c',capturedAt:'2026-12-16T20:00:00Z'}]}
 const r=savedQuotes(p);assert.equal(r.length,2);assert.equal(r[0].sameLine,true);assert.equal(r[1].sameLine,false);assert.equal(savedQuotes({...p,tip:''}).length,0)
})
