import test from 'node:test'
import assert from 'node:assert/strict'
import {v3Report,v3Rows,v3Summary,V3_POLICY} from './v3Data.js'
test('V3 cannot borrow V2 history or an earlier V3 policy',()=>{assert.equal(v3Report({v2:{record:{wins:100}}}),null);assert.equal(v3Report({v3:{policy:'old'}}),null);assert.equal(v3Report({v3:{policy:V3_POLICY}}).policy,V3_POLICY)})
test('V3 main scope preserves leans in all-directions view',()=>{const r={props:[{entry:{date:'2026-12-14',tier:'PAPER'}},{entry:{date:'2026-12-14',tier:'LEAN'}},{entry:{date:'2026-12-13',tier:'CHECK'}}],combos:[{entry:{tier:'LEAN'}}]};assert.equal(v3Rows(r).length,3);assert.equal(v3Rows(r,'props','main').length,1);assert.equal(v3Rows(r,'props','all','2026-12-14').length,2);assert.equal(v3Rows(r,'combos').length,1)})
test('pending, review, pushes and unknown actuals never boost V3 hit rate',()=>{const s=v3Summary([{result:'WIN',actual:3},{result:'LOSS',actual:1},{result:'PUSH',actual:2},{result:'PENDING'},{result:'REVIEW'},{result:'WIN'}]);assert.deepEqual(s,{wins:1,losses:1,n:2,rate:.5,pending:2,pushes:1});assert.equal(v3Summary([]).rate,null)})

test('V3 rows can search and filter combo types without deleting risky leans',async()=>{const {filterV3Rows}=await import('./v3Data.js');const rows=[{entry:{player:'John Collins',team:'LAC',stat:'pr',side:'OVER'},result:'PENDING'},{entry:{player:'Stephen Curry',team:'GSW',stat:'pra',side:'UNDER'},result:'WIN'}];assert.equal(filterV3Rows(rows,{query:'collins',stat:'pr',side:'OVER'}).length,1);assert.equal(filterV3Rows(rows,{outcome:'WIN'}).length,1);assert.equal(rows.length,2)})
test('V3 game groups follow tip time and put main tests first without losing others',async()=>{const {groupV3Rows}=await import('./v3Data.js');const make=(game,tip,tier,prob)=>({entry:{date:'2026-12-14',game_id:game,tip,tier,prob,player:'Test'}});const rows=[make(2,'2026-12-15T02:00:00Z','PAPER',.56),make(1,'2026-12-15T00:00:00Z','LEAN',.7),make(1,'2026-12-15T00:00:00Z','PAPER',.55)];const groups=groupV3Rows(rows,[{id:1,away:'NYK',home:'BOS'}]);assert.equal(groups[0].matchup,'NYK @ BOS');assert.equal(groups[0].rows.length,2);assert.equal(groups[0].rows[0].entry.tier,'PAPER');assert.equal(groups[1].key,'2026-12-14/2')})

test('featured shortlist is capped at 15 by frozen score, independent of outcomes',async()=>{
 const {v3FeaturedRows}=await import('./v3Data.js')
 const props=Array.from({length:400},(_,i)=>({entry:{player_id:i+1,date:'2026-12-14',stat:'points',tier:'PAPER',prob:.6+i*.0001},variants:{minutes:.6+i*.0001,context:.6+i*.0001,opportunity:.6+i*.0001,full:.6+i*.0001},result:i%2?'WIN':'LOSS'}))
 const before=JSON.stringify(props),a=v3FeaturedRows({props},'props','main','2026-12-14')
 assert.equal(a.length,15);assert.equal(a[0].entry.player_id,400);assert.equal(a[14].entry.player_id,386);assert.equal(JSON.stringify(props),before)
 const flipped=props.map(r=>({...r,result:r.result==='WIN'?'LOSS':'WIN'}))
 assert.deepEqual(v3FeaturedRows({props:flipped}).map(r=>r.entry.player_id),a.map(r=>r.entry.player_id))
})

test('all V3 record revisions remain accessible and latest completed revision opens first',async()=>{
 const {v3Revisions,v3ResultRevision}=await import('./v3Data.js')
 const oldest={props:[{result:'WIN',actual:1}]},joint={props:[{result:'LOSS',actual:2}],archive:oldest},fresh={props:[{result:'PENDING'}],archive:joint}
 assert.deepEqual(v3Revisions(fresh).map(r=>r.id),['current','archive','archive-2'])
 assert.equal(v3ResultRevision(fresh),'archive');assert.equal(v3Revisions(fresh)[2].report,oldest)
 fresh.archive.archive.archive=fresh;assert.equal(v3Revisions(fresh).length,3)
})

test('V3 search matches multiple terms across saved player, market and matchup fields',async()=>{const {filterV3Rows}=await import('./v3Data.js');const rows=[{entry:{player:'John Collins',team:'LAC',stat:'rebounds',matchup:'LAC @ BOS'}},{entry:{player:'John Smith',team:'NYK',stat:'points'}}];assert.deepEqual(filterV3Rows(rows,{query:'  collins BOS rebounds '}),[rows[0]]);assert.equal(filterV3Rows(rows,{query:'john missing'}).length,0);assert.equal(filterV3Rows(rows,{query:'   '}).length,2)})

test('matchup board retains every qualifying row across a large slate',async()=>{
 const {v3BoardRows,v3GameGroups,filterV3Rows}=await import('./v3Data.js')
 const make=(game,i,prob,tier='PAPER')=>({entry:{date:'2026-12-16',game_id:game,tip:'2026-12-17T0'+game+':00:00Z',player_id:game*100+i,player:'Player '+i,stat:'points',tier,prob},variants:{minutes:prob,context:prob,opportunity:prob,full:prob},result:i%2?'WIN':'LOSS'})
 const props=[...Array.from({length:30},(_,i)=>make(1,i,.60+i*.001)),...Array.from({length:7},(_,i)=>make(2,i,.56+i*.001)),make(3,0,.54),make(2,99,.9,'CHECK')]
 const main=v3BoardRows({props},'props','main','2026-12-16'),groups=v3GameGroups(main)
 assert.deepEqual(groups.map(g=>g.rows.length),[30,7]);assert.equal(groups[0].rows[0].entry.player_id,129);assert.equal(groups[1].rows[0].entry.player_id,206)
 assert.deepEqual(v3GameGroups(filterV3Rows(main,{query:'Player 6'})).map(g=>g.rows.length),[3,1])
 assert.deepEqual(v3GameGroups(filterV3Rows(main,{query:'Player 6'})).map(g=>g.rows.map(r=>r.entry.player_id)),[[126,116,106],[206]])
 const flipped=props.map(r=>({...r,result:r.result==='WIN'?'LOSS':'WIN'}))
 assert.deepEqual(v3GameGroups(v3BoardRows({props:flipped})).map(g=>g.rows.map(r=>r.entry.player_id)),groups.map(g=>g.rows.map(r=>r.entry.player_id)))
 assert.equal(v3Rows({props},'props','shortlist').length,0)
})

test('main risk guard is honored in live view without rewriting frozen classifications',async()=>{
 const {v3BoardRows}=await import('./v3Data.js')
 const row={entry:{date:'2026-12-21',tier:'PAPER',prob:.65,player_id:1},variants:{minutes:.65,context:.65,opportunity:.65,full:.65},next:{selectionEvidence:{mainBlocked:true,guardVersion:'v3-main-risk-v1'}}}
 const report={date:'2026-12-21',props:[row],liveProps:[row]}
 assert.equal(v3BoardRows(report,'props','main',report.date).length,0)
 assert.equal(v3BoardRows(report,'props','leans',report.date).length,1)
 assert.equal(v3Rows(report,'props','main',report.date).length,1)
})

test('research pool shares current capture with main board and frozen records stay independent',async()=>{
 const {v3ResearchRows,v3HasLiveRows,v3BoardRows,v3Dates}=await import('./v3Data.js')
 const date='2026-12-21', make=(minutes,block)=>({entry:{date,tier:'PAPER',prob:.65,proj_min:minutes},variants:{minutes:.65,context:.65,opportunity:.65,full:.65},next:{selectionEvidence:{mainBlocked:block}}})
 const frozen=make(14,false),latest=make(26,true),past={entry:{date:'2026-12-20',tier:'PAPER'}}
 const r={date,props:[frozen,past],liveProps:[latest],liveCombos:[]}
 assert.equal(v3HasLiveRows(r,'props',date),true)
 assert.deepEqual(v3ResearchRows(r,'props',date),[latest])
 assert.deepEqual(v3BoardRows(r,'props','main',date),[])
 assert.deepEqual(v3BoardRows(r,'props','leans',date),[latest])
 assert.deepEqual(v3Rows(r,'props','all',date),[frozen])
 assert.deepEqual(v3ResearchRows(r,'props','2026-12-20'),[past])
 assert.deepEqual(v3ResearchRows({...r,liveProps:[]},'props',date),[])
 assert.deepEqual(v3ResearchRows(r,'combos',date),[])
 assert.deepEqual(v3Dates({date,liveProps:[],props:[past]}),[date,'2026-12-20'])
})

test('live matchup coverage provides distinct-player secondary ideas without changing main or frozen selection',async()=>{
 const {v3CoverageGroups,v3BoardRows,v3Rows}=await import('./v3Data.js')
 const date='2026-12-22',tip='2026-12-23T00:00:00Z'
 const row=(game,player,prob,tier='LEAN',edge=.01,odds=-110)=>({entry:{date,game_id:game,player_id:player,player:'Player '+player,tip,stat:'points',tier,prob,odds},variants:{minutes:prob,context:prob,opportunity:prob,full:prob},next:{selectionEvidence:{edge,mainBlocked:tier!=='PAPER'}}})
 const main=row(1,1,.64,'PAPER'), duplicate=row(1,1,.60), alternative=row(1,2,.58), second=row(2,3,.57), third=row(2,4,.56)
 const check=row(3,5,.8,'CHECK'),negative=row(3,6,.59,'LEAN',-.01),missing=row(3,7,.60,'LEAN',undefined,0)
 const liveProps=[main,duplicate,alternative,second,third,check,negative,missing]
 const report={date,liveAt:'2026-12-22T22:00:00Z',liveProps,props:[main],gameBoard:{date,games:[1,2,3,4,5].map(id=>({id,away:'A'+id,home:'B'+id,tip:id===5?'2026-12-22T21:00:00Z':tip}))}}
 const before=JSON.stringify(report)
 const groups=v3CoverageGroups(report,'props',date,v3BoardRows(report,'props','main',date))
 assert.deepEqual(groups.map(g=>[g.key,g.rows.length,g.secondary.map(r=>r.entry.player_id)]),[[date+'/1',1,[2]],[date+'/2',0,[3,4]],[date+'/3',0,[]],[date+'/4',0,[]]])
 assert.deepEqual(v3BoardRows(report,'props','main',date),[main])
 assert.deepEqual(v3Rows(report,'props','main',date),[main])
 assert.equal(JSON.stringify(report),before)
 assert.equal(v3CoverageGroups({...report,liveProps:[]},'props',date,[]).flatMap(g=>g.secondary).length,0)
 assert.equal(v3CoverageGroups({...report,liveProps:undefined},'props',date,[main]).length,1)
})

test('adaptive prior evidence prioritizes qualifying secondary options but never overrides price or main filters',async()=>{
 const {v3CoverageGroups,v3BoardRows}=await import('./v3Data.js')
 const date='2026-12-22',tip='2026-12-23T00:00:00Z'
 const row=(id,prob,qualified,edge=.01)=>({entry:{date,tip,game_id:1,player_id:id,player:'Player '+id,tier:'LEAN',stat:'points',prob,odds:-110},variants:{minutes:prob,context:prob,opportunity:prob,full:prob},next:{selectionEvidence:{edge,mainBlocked:true,adaptive:{qualified}}}})
 const a=row(1,.65,false),b=row(2,.56,true),c=row(3,.64,false),bad=row(4,.7,true,-.02)
 const report={date,liveProps:[a,b,c,bad]}
 const groups=v3CoverageGroups(report,'props',date,v3BoardRows(report,'props','main',date),'confidence')
 assert.deepEqual(groups[0].secondary.map(r=>r.entry.player_id),[2,1])
 assert.equal(groups[0].rows.length,0)
})

test('watchlist provides outcome-blind research coverage but cannot promote or duplicate players',async()=>{
 const {v3CoverageGroups,v3BoardRows}=await import('./v3Data.js')
 const date='2026-12-22',tip='2026-12-23T00:00:00Z'
 const row=(id,edge,opts={})=>({entry:{date,game_id:1,player_id:id,player:'Player '+id,tip,stat:'points',tier:'LEAN',prob:.60,odds:-110,...opts},variants:{minutes:.60,context:.60,opportunity:.60,full:.60},next:{selectionEvidence:{edge,mainBlocked:true}},result:'WIN'})
 const props=[row(1,.01),row(2,-.02),row(3,-.01),row(4,-.01,{tier:'CHECK'}),row(5,-.01,{odds:0}),row(1,-.02,{stat:'rebounds'})]
 const report={date,liveAt:'2026-12-22T20:00:00Z',liveProps:props}
 const before=JSON.stringify(report),group=v3CoverageGroups(report,'props',date,v3BoardRows(report,'props','main',date))[0]
 assert.deepEqual(group.secondary.map(r=>r.entry.player_id),[1])
 assert.deepEqual(group.watchlist.map(r=>r.entry.player_id),[2,3])
 assert.equal(group.rows.length,0);assert.equal(JSON.stringify(report),before)
 assert.deepEqual(v3CoverageGroups({...report,liveProps:props.map(r=>({...r,result:'LOSS'}))},'props',date,[])[0].watchlist.map(r=>r.entry.player_id),[2,3])
 assert.equal(v3CoverageGroups({...report,liveProps:[]},'props',date,[]).length,0)
})
test('expired saved research never qualifies as live picks or modifies historical record',async()=>{
 const {v3SavedRows,v3ResearchRows,v3BoardRows,v3Rows}=await import('./v3Data.js')
 const date='2026-12-22', row={entry:{date,tier:'PAPER',prob:.75},variants:{minutes:.75,context:.75,opportunity:.75,full:.75}}
 const r={date,props:[row],liveProps:[],liveCombos:[],savedProps:[row],savedCombos:[row]}
 assert.deepEqual(v3SavedRows(r,'props',date),[row])
 assert.deepEqual(v3SavedRows(r,'combos',date),[row])
 assert.deepEqual(v3SavedRows(r,'props','2026-12-21'),[])
 assert.deepEqual(v3ResearchRows(r,'props',date),[])
 assert.deepEqual(v3BoardRows(r,'props','main',date),[])
 assert.deepEqual(v3BoardRows(r,'props','leans',date),[])
 assert.deepEqual(v3Rows(r,'props','all',date),[row])
})
test('browser quote expiry reclassifies fresh rows and removes started games',async()=>{
 const {partitionV3LiveReport,v3SavedRows,v3ResearchRows}=await import('./v3Data.js')
 const date='2026-12-22',now=Date.parse('2026-12-22T20:00:00Z')
 const row=(q,tip='2026-12-23T00:00:00Z')=>({entry:{date,quote_at:q,source_updated_at:q,tip}})
 const a=row('2026-12-22T19:45:00Z'),b=row('2026-12-22T19:29:00Z'),c=row('2026-12-22T19:45:00Z','2026-12-22T19:55:00Z')
 const original={date,liveProps:[a,b,c],liveCombos:[],props:[a]}
 const result=partitionV3LiveReport(original,now)
 assert.deepEqual(v3ResearchRows(result,'props',date),[a])
 assert.deepEqual(v3SavedRows(result,'props',date),[b])
 assert.equal(original.liveProps.length,3);assert.equal(result.props,original.props)
})
test('selection funnel explains every row and sparse games retain research context',async()=>{
 const {v3SelectionFunnel,v3CoverageGroups}=await import('./v3Data.js')
 const date='2026-12-22',tip='2026-12-23T00:00:00Z'
 const row=(id,tier,reason,prob=.51)=>({entry:{date,tip,game_id:1,player_id:id,stat:'points',tier,odds:-120,prob},variants:{minutes:prob,context:prob,opportunity:prob,full:prob},next:{selectionEvidence:{mainBlocked:!!reason,guardReason:reason,edge:-.02}}})
 const props=[row(1,'LEAN','Conservative price margin'),row(2,'LEAN','Adverse workload'),row(3,'CHECK',''),row(4,'LEAN',''),row(5,'PAPER','',.6)]
 assert.deepEqual(v3SelectionFunnel(props),{total:5,main:1,check:1,price:1,workload:1,evidence:0,score:1})
 const report={date,liveAt:'2026-12-22T19:00:00Z',liveProps:props.slice(0,4)}
 const g=v3CoverageGroups(report,'props',date,[])[0]
 assert.equal(g.researchOnly.length,2);assert.equal(g.secondary.length+g.rows.length+g.watchlist.length,0)
 assert.ok(g.researchOnly.every(r=>r.entry.tier!=='CHECK'))
})
test('related alternative remains in research and leans but never qualifies as another main',async()=>{
 const {v3BoardRows}=await import('./v3Data.js')
 const date='2026-12-22',r={entry:{date,tier:'LEAN',prob:.65},variants:{minutes:.65,context:.65,opportunity:.65,full:.65},next:{selectionEvidence:{overlap:{primaryStat:'pra'}}}}
 const report={date,liveProps:[r]}
 assert.deepEqual(v3BoardRows(report,'props','main',date),[])
 assert.deepEqual(v3BoardRows(report,'props','leans',date),[r])
})


test('saved forecasts share matchup navigation without becoming qualifying plays',async()=>{
 const {v3GameGroups,v3MergeSavedGroups}=await import('./v3Data.js')
 const date='2026-12-22',games=[{id:1,home:'BOS',away:'NYK'},{id:2,home:'LAL',away:'DEN'}]
 const forecast=(id,game,hour)=>({entry:{date,game_id:game,player_id:id,player:'Player '+id,stat:'points',tip:date+'T'+hour+':00:00Z',prob:.60,side:'OVER',tier:'PAPER'}})
 const main=forecast(1,1,'20'),saved=[forecast(2,1,'20'),forecast(3,2,'21')]
 const original=v3GameGroups([main],games),groups=v3MergeSavedGroups(original,saved,games)
 assert.deepEqual(groups.map(g=>[g.matchup,g.rows.length,g.saved.length]),[['NYK @ BOS',1,1],['DEN @ LAL',0,1]])
 assert.equal(original[0].saved,undefined)
 assert.equal(groups[0].rows[0],main)
})
