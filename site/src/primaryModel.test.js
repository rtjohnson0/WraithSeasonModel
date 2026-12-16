import test from 'node:test'
import assert from 'node:assert/strict'
import {primaryModel,resolvePage} from './primaryModel.js'
test('V2 promotion preserves records and never mixes V1 history',()=>{
 const v2={board:{date:'2026-12-14',games:[]},record:{wins:12},combos:{rows:[1]}}
 const site={v2,board:{date:'old'},record:{wins:999},gameChallenger:{policy:'game-pace-v1',date:'2026-12-14',games:[1]},gameChallengerRecord:[{policy:'game-pace-v1',market:'spread'},{policy:'legacy',market:'total'}]}
 const p=primaryModel(site)
 assert.equal(p.board,v2.board);assert.equal(p.record,v2.record);assert.equal(p.combos,v2.combos)
 assert.equal(p.gameMarkets,site.gameChallenger);assert.equal(p.gameRecord.length,1)
 assert.equal(site.record.wins,999)
})
test('missing or stale V2 data cannot substitute V1',()=>{
 assert.equal(primaryModel({board:{games:[1]}}),null)
 const p=primaryModel({v2:{board:{date:'2026-12-14'}},gameChallenger:{policy:'game-pace-v1',date:'2026-12-13',games:[1]},gameMarkets:{games:[2]}})
 assert.equal(p.gameMarkets,null)
})
test('legacy links reach primary V2 or V3 without exposing retired V1',()=>{
 assert.equal(resolvePage('#/v2'),'board');assert.equal(resolvePage('#/lab'),'v3');assert.equal(resolvePage('#/games'),'games');assert.equal(resolvePage('#/record'),'record')
})
test('V3 results have their own direct route',()=>assert.equal(resolvePage('#/v3-record'),'v3-record'))

test('player research has its own direct route',()=>assert.equal(resolvePage('#/players'),'players'))
