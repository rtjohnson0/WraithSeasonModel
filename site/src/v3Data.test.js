import test from 'node:test'
import assert from 'node:assert/strict'
import {v3Report,v3Rows,v3Summary,V3_POLICY} from './v3Data.js'
test('V3 cannot borrow V2 history or an earlier V3 policy',()=>{assert.equal(v3Report({v2:{record:{wins:100}}}),null);assert.equal(v3Report({v3:{policy:'old'}}),null);assert.equal(v3Report({v3:{policy:V3_POLICY}}).policy,V3_POLICY)})
test('V3 main scope preserves leans in all-directions view',()=>{const r={props:[{entry:{date:'2026-12-14',tier:'PAPER'}},{entry:{date:'2026-12-14',tier:'LEAN'}},{entry:{date:'2026-12-13',tier:'CHECK'}}],combos:[{entry:{tier:'LEAN'}}]};assert.equal(v3Rows(r).length,3);assert.equal(v3Rows(r,'props','main').length,1);assert.equal(v3Rows(r,'props','all','2026-12-14').length,2);assert.equal(v3Rows(r,'combos').length,1)})
test('pending, review, pushes and unknown actuals never boost V3 hit rate',()=>{const s=v3Summary([{result:'WIN',actual:3},{result:'LOSS',actual:1},{result:'PUSH',actual:2},{result:'PENDING'},{result:'REVIEW'},{result:'WIN'}]);assert.deepEqual(s,{wins:1,losses:1,n:2,rate:.5,pending:2,pushes:1});assert.equal(v3Summary([]).rate,null)})
