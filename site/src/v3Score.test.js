import test from 'node:test'
import assert from 'node:assert/strict'
import {wraithModelScore,compareV3Strength} from './v3Score.js'
import {v3BoardRows,v3Rows,v3Summary} from './v3Data.js'
const row=(id,prob=.6,tier='LEAN',game=1,stat='points')=>({entry:{date:'2026-12-14',game_id:game,player_id:id,player:`Player ${id}`,prob,tier,stat,side:'OVER'},variants:{minutes:prob-.04,context:prob-.02,opportunity:prob-.01,full:prob}})
test('Wraith score follows backend rank arithmetic and stays separate from hit probability',()=>{
 const r=row(1,.64);const s=wraithModelScore(r)
 assert(Math.abs(s.value-62)<1e-8);assert(Math.abs(s.penalty-2)<1e-8);assert.equal(s.probability,.64)
 const under={...r,entry:{...r.entry,side:'UNDER'},variants:Object.fromEntries(Object.entries(r.variants).map(([k,p])=>[k,1-p]))};assert.equal(wraithModelScore(under).value,s.value)
 const fragile=row(2,.66);fragile.variants.minutes=.5
 assert(compareV3Strength(r,fragile)<0)
 assert.equal(wraithModelScore({entry:{prob:.6},variants:{full:.6}}),null)
})
test('score qualification has no game, player or combo quota and retains all research',()=>{
 const rows=[row(1,.68,'PAPER'),row(2,.64),row(2,.63,'LEAN',1,'assists'),row(3,.62,'CHECK'),row(4,.61),row(5,.54,'LEAN',1),row(6,.51,'LEAN',1)]
 const report={props:rows},before=JSON.stringify(report)
 assert.deepEqual(v3BoardRows(report,'props','main').map(r=>r.entry.player_id),[1,2,2,4])
 assert.deepEqual(v3BoardRows(report,'props','leans').map(r=>r.entry.player_id),[3,5])
 assert.equal(v3Rows(report).length,7);assert.equal(JSON.stringify(report),before)
 const combo={combos:rows.map(r=>({...r,entry:{...r.entry,stat:'pra'}}))};assert.equal(v3BoardRows(combo,'combos','main').length,4)
})
test('curation ignores results and preserves independent record totals',()=>{
 const report={props:[row(1,.6,'PAPER'),row(2,.54),row(3,.53),row(4,.51)]}
 const ids=()=>v3BoardRows(report,'props','leans').map(r=>r.entry.player_id)
 const before=ids();report.props.forEach((r,i)=>{r.result=i===3?'WIN':'LOSS';r.actual=i===3?50:0})
 assert.deepEqual(ids(),before);assert.equal(v3Summary(v3Rows(report)).n,4)
 const combo={combos:report.props.map(r=>({...r,entry:{...r.entry,stat:'pra'}}))}
 assert.equal(v3BoardRows(combo,'combos','leans').length,1)
})

test('frozen main-paper records do not expand when a legacy lean qualifies by current score',()=>{const r={props:[row(1,.65,'PAPER'),row(2,.64,'LEAN'),row(3,.63,'LEAN')]};assert.equal(v3BoardRows(r).length,3);assert.equal(v3Rows(r,'props','main').length,1)})

test('supported negative selection evidence demotes without changing frozen records',()=>{
 const blocked=row(1,.70,'LEAN'),sparse=row(2,.68,'LEAN'),supported=row(3,.65,'PAPER')
 blocked.next={selectionEvidence:{support:150,dates:8,eligible:false}}
 sparse.next={selectionEvidence:{support:12,dates:3,eligible:false}}
 supported.next={selectionEvidence:{support:150,dates:8,eligible:true}}
 const report={props:[blocked,sparse,supported]}
 assert.deepEqual(v3BoardRows(report,'props','main').map(r=>r.entry.player_id),[2,3])
 assert.deepEqual(v3BoardRows(report,'props','leans').map(r=>r.entry.player_id),[1])
 assert.equal(v3Rows(report,'props','main').length,1)
})
