import test from 'node:test'
import assert from 'node:assert/strict'
import {playerIndex,playerGames,lineHistory,statValue} from './playerHub.js'
test('roster-only player is searchable, without fabricated forecasts',()=>{const p=playerIndex({props:[]},{players:[{id:1,name:'A',games:[{date:'2026-12-10',points:0,rebounds:3,assists:2}]}]})[0];assert.equal(p.rows.length,0);assert.equal(playerGames(p,'pra')[0].value,5);assert.equal(statValue(p.games[0],'threes'),null);assert.deepEqual(lineHistory(playerGames(p,'points'),0),{over:0,under:0,push:1,n:1})})
test('saved history deduplicates games and excludes capture-day observations',()=>{const row={entry:{player_id:1,player:'A',date:'2026-12-15',stat:'points'},analysis:{recent:[{gameId:1,date:'2026-12-14',value:0},{gameId:2,date:'2026-12-15',value:20}]}};const p=playerIndex({props:[row,row]},null)[0];assert.equal(playerGames(p,'points').length,1)})
