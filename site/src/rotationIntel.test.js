import test from 'node:test'
import assert from 'node:assert/strict'
import {playerWorkloads} from './rotationIntel.js'
test('earliest saved workload selected once, missing minutes never become errors',()=>{const p={date:'2026-12-16',game_id:1,player_id:2,proj_min:30,logged_at:'2026-12-16T16:00:00Z',stat:'points'};const a={entry:p,result:'WIN',actual:2,actualMinutes:34};const b={entry:{...p,proj_min:40,logged_at:'2026-12-16T17:00:00Z'}};assert.equal(playerWorkloads([b,a])[0].error,4);assert.equal(playerWorkloads([{...a,actualMinutes:0}])[0].error,null)})
