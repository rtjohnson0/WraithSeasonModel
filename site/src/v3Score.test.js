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
test('lean shortlist is capped by date/game and player, while every forecast remains tracked',()=>{
 const rows=[row(1,.68,'PAPER'),row(2,.64),row(2,.63,'LEAN',1,'assists'),row(3,.62,'CHECK'),row(4,.61),row(5,.52,'LEAN',2)]
 const report={props:rows},before=JSON.stringify(report),leans=v3BoardRows(report,'props','leans')
 assert.deepEqual(leans.map(r=>r.entry.player_id),[2,3,5]);assert.equal(v3BoardRows(report,'props','main').length,1)
 assert.equal(v3Rows(report).length,6);assert.equal(JSON.stringify(report),before)
})
test('curation ignores results and preserves independent record totals',()=>{
 const report={props:[row(1,.6,'PAPER'),row(2,.54),row(3,.53),row(4,.51)]}
 const ids=()=>v3BoardRows(report,'props','leans').map(r=>r.entry.player_id)
 const before=ids();report.props.forEach((r,i)=>{r.result=i===3?'WIN':'LOSS';r.actual=i===3?50:0})
 assert.deepEqual(ids(),before);assert.equal(v3Summary(v3Rows(report)).n,4)
 const combo={combos:report.props.map(r=>({...r,entry:{...r.entry,stat:'pra'}}))}
 assert.equal(v3BoardRows(combo,'combos','leans').length,2)
})
