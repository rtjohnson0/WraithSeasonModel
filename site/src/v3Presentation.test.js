import test from 'node:test'
import assert from 'node:assert/strict'
import {priceContext,passesPriceFilter,orderMatchup,matchupPreview} from './v3Presentation.js'
const row=(id,stat,prob,odds)=>({entry:{player_id:id,stat,prob,odds},variants:{minutes:prob,context:prob,opportunity:prob,full:prob}})
test('price comparison is against actual quoted break-even, not no-vig probability',()=>{
 assert.equal(priceContext(row(1,'threes',.7,-250)).breakEven,250/350)
 assert(priceContext(row(1,'threes',.7,-250)).edge<0)
 assert.equal(priceContext(row(2,'points',.55,120)).breakEven,100/220)
 assert.equal(priceContext(row(3,'points',.55,0)).edge,null)
 assert.equal(passesPriceFilter(row(1,'threes',.7,-250),'positive'),false)
 assert.equal(passesPriceFilter(row(1,'threes',.7,-250),'all','200'),false)
})
test('balanced preserves every row, favors positive edges and near-score market diversity',()=>{
 const rows=[row(1,'threes',.70,-250),row(2,'threes',.64,-110),row(3,'threes',.63,-110),row(4,'points',.62,-110),row(5,'rebounds',.55,-110)]
 assert.deepEqual(orderMatchup(rows).map(r=>r.entry.player_id),[2,4,3,5,1])
 assert.deepEqual(orderMatchup(rows,'confidence').map(r=>r.entry.player_id),[1,2,3,4,5])
 assert.equal(orderMatchup(rows,'value')[0].entry.player_id,2)
 assert.equal(rows[0].entry.player_id,1)
 assert.deepEqual(orderMatchup(rows.map(r=>({...r,result:'LOSS'}))).map(r=>r.entry.player_id),[2,4,3,5,1])
})
test('unknown price remains accessible but cannot pass a restrictive price filter',()=>{
 const a=row(1,'points',.65,undefined),b=row(2,'points',.55,-110)
 assert.equal(passesPriceFilter(a),true);assert.equal(passesPriceFilter(a,'all','200'),false)
 assert.deepEqual(orderMatchup([a,b]).map(r=>r.entry.player_id),[2,1])
})

test('balanced uses downside receipts while manual modes preserve raw order',()=>{
 const combo=row(1,'pra',.70,-110),single=row(2,'points',.63,-110)
 const receipt=(edge,stressProbability)=>({selectionEvidence:{guardVersion:'v3-main-risk-v2',breakEven:110/210,edge,stressProbability}})
 combo.next=receipt(.12,.51)
 single.next=receipt(.04,.57)
 const rows=[combo,single]
 assert.equal(orderMatchup(rows)[0],single)
 for(const mode of ['confidence','value'])assert.equal(orderMatchup(rows,mode)[0],combo)
 assert.equal(rows[0],combo)
})

test('preview limits exposure without losing ranked alternatives or using outcomes',()=>{
 const rows=[1,1,2,3,4,5,6].map(id=>row(id,'points',.6,-110))
 rows[2].next={selectionEvidence:{overlap:{}}}
 rows[1].result='WIN'
 const preview=matchupPreview(rows)
 assert.equal(preview.size,4)
 assert.deepEqual(preview.rows.map(r=>r.entry.player_id),[1,3,4,5,1,2,6])
 assert.equal(new Set(preview.rows).size,rows.length)
 assert.equal(matchupPreview(rows,2).size,2)
 assert.equal(matchupPreview([rows[2]]).size,0)
 assert.equal(matchupPreview([]).size,0)
 assert.equal(rows[1].result,'WIN')
})
