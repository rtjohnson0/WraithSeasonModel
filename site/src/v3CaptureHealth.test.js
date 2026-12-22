import {test} from 'node:test'
import assert from 'node:assert/strict'
import {captureNotice} from './v3CaptureHealth.js'
test('capture health distinguishes failure, empty inputs and partial coverage',()=>{
 assert.equal(captureNotice(null),null)
 assert.equal(captureNotice({state:'ready'}),null)
 assert.match(captureNotice({state:'failed'}),/earlier capture/)
 assert.match(captureNotice({state:'no-sources'}),/no usable/)
 assert.match(captureNotice({state:'no-eligible',sources:12}),/12 source markets/)
 assert.match(captureNotice({state:'partial',sources:12,ready:5,games:{1:{sources:7,ready:0},2:{sources:5,ready:5}}}),/1 matchup/)
})
