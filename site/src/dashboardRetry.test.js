import test from 'node:test'
import assert from 'node:assert/strict'
import {retryDashboardLoad} from './dashboardRetry.js'
test('retries a transient deployment mismatch by rerunning the entire public request',async()=>{
 let calls=0;const waits=[]
 const result=await retryDashboardLoad(async()=>{if(++calls===1)throw Error('Dashboard deployment is updating');return 'latest'},new AbortController().signal,async ms=>waits.push(ms))
 assert.equal(result,'latest');assert.equal(calls,2);assert.deepEqual(waits,[800])
})
test('persistent error is bounded to three attempts',async()=>{
 let calls=0;const waits=[]
 await assert.rejects(retryDashboardLoad(async()=>{calls++;throw Error('network')},new AbortController().signal,async ms=>waits.push(ms)),/network/)
 assert.equal(calls,3);assert.deepEqual(waits,[800,1800])
})
test('aborted navigation never retries or publishes another request',async()=>{
 let calls=0;const c=new AbortController()
 await assert.rejects(retryDashboardLoad(async()=>{calls++;c.abort();throw c.signal.reason},c.signal),{name:'AbortError'})
 assert.equal(calls,1)
})
