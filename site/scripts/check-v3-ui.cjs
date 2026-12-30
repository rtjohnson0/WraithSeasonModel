const fs=require('node:fs'),path=require('node:path'),os=require('node:os'),assert=require('node:assert/strict');
const site=path.resolve(__dirname,'..'),temp=fs.mkdtempSync(path.join(os.tmpdir(),'v3-ui-'));
process.env.NODE_PATH=path.join(site,'node_modules');require('module').Module._initPaths();
const React=require('react'),{act}=React,{JSDOM}=require('jsdom'),esbuild=require('esbuild');
const dom=new JSDOM('<div id="root"></div>',{url:'https://preview.test/#/v3'});
global.window=dom.window;global.document=dom.window.document;global.navigator=dom.window.navigator;global.IS_REACT_ACT_ENVIRONMENT=true;
const {createRoot}=require('react-dom/client');
esbuild.buildSync({entryPoints:[path.join(site,'src/V3.jsx')],outfile:path.join(temp,'V3.cjs'),bundle:true,platform:'node',format:'cjs',jsx:'automatic',packages:'external',loader:{'.scss':'empty'}});
const V3=require(path.join(temp,'V3.cjs')).default,root=createRoot(document.getElementById('root'));
const row=(id,tier,result,actual,stat='points')=>({entry:{player:'Stephen Curry',team:'GSW',player_id:id,game_id:7,stat,date:'2026-12-14',tip:'2026-12-14T23:00:00Z',logged_at:'2026-12-14T18:00:00Z',side:'OVER',line:20.5,prob:tier==='PAPER'?.57:.54,proj_mean:22,proj_min:33,odds:-110,book:'test',tier},result,actual,variants:tier==='PAPER'?{minutes:.54,context:.55,opportunity:.56,full:.57}:{minutes:.52,context:.53,opportunity:.54,full:.54},opportunityGames:[0,0,6,10],matchupGames:10,trainingN:120});
const game=market=>({policy:'v3-game-calibration-v1',date:'2026-12-14',at:'2026-12-14T18:00:00Z',tip:'2026-12-14T23:00:00Z',game_id:7,home:'BOS',away:'NYK',market,side:market==='total'?'Over':'NYK',line:market==='spread'?-5.5:market==='total'?210.5:0,odds:-110,book:'test',prob:.57,rawProb:.55,marketProb:.52,tier:'LEAN',result:'PENDING'});
const source={v2:{record:{wins:999},board:{date:'2026-12-14'}},v3:{policy:'v3-opportunity-v1',date:'2026-12-14',props:[row(1,'PAPER','WIN',25),row(2,'LEAN','LOSS',19)],combos:['pr','pa','pra','ra'].map((stat,i)=>row(i+1,'LEAN','PENDING',undefined,stat)),games:['moneyline','spread','total'].map(game),gameBoard:{games:[{id:7,away:'NYK',home:'BOS'}]},scores:[],ablations:[],losses:{}}};
for (const r of [...source.v3.props,...source.v3.combos]) r.analysis={recent:Array.from({length:10},(_,i)=>({date:`2026-12-${String(i+1).padStart(2,'0')}`,value:15+i,minutes:28+i,opp:'BOS'})),baselineMinutes:31,locationMinutes:32,projectedMinutes:33,minutesStatDelta:1.2,components:[{stat:'points',projection:22,perMinute:.667,v2PerMinute:.65}],scenarios:[{name:'Lower workload',minutes:28,projection:18.7,probability:.48},{name:'V3 forecast',minutes:33,projection:22,probability:.57},{name:'Higher workload',minutes:37,projection:24.7,probability:.64}]};
source.v3.props[0].upgrade={revision:'v3-context-opportunities-v2',legacyOver:.56,workload:{games:20,Low:25,High:38,spreadKnown:true,blowoutProbability:.3,meanShift:-.5,risk:['Expanded workload risk']},opportunities:[{stat:'threes',games:10,available:true,expectedChances:6,conversion:.38,rateFactor:1.02}],lineupKnown:true,lineupN:20,lineupActive:false};
source.v3.diagnostics={asOf:'2026-12-15T12:00:00Z',decisions:1,excluded:0,groups:[{name:'stat/threes',wins:0,losses:1,n:1,minutesBias:-3,statBias:-1,volumeN:1,volumeDelta:-.5,conversionDelta:-.5}],reviews:[{key:'one',date:'2026-12-14',player:'Test Review',side:'OVER',line:1.5,stat:'threes',cause:'opportunity_volume',minutesDelta:-.3,volumeDelta:-.7,conversionDelta:-.2,rateDelta:.2,trackingComponents:1}],games:[],note:'Exact error accounting.'};
function click(text){const b=[...document.querySelectorAll('button')].find(b=>b.textContent===text);assert(b,text);act(()=>b.dispatchEvent(new window.MouseEvent('click',{bubbles:true})));}
function tab(label){const b=[...document.querySelectorAll('.v3-tabs button')].find(b=>b.querySelector('span:nth-child(2)').textContent===label);assert(b,label);act(()=>b.dispatchEvent(new window.MouseEvent('click',{bubbles:true})));}
function select(label,value){const el=document.querySelector(`select[aria-label="${label}"]`);assert(el,label);act(()=>{el.value=value;el.dispatchEvent(new window.Event('change',{bubbles:true}));});}

source.v3.props[0].actualMinutes=35;
source.v3.props[0].analysis.opponentHistory={opponent:'BOS',frozen:true,games:[{date:'2025-11-01',gameId:100,opp:'BOS',value:25,minutes:32,home:false,prior:true},{date:'2026-11-01',gameId:101,opp:'BOS',value:19,minutes:29,home:true}]};
source.v3.props[1].analysis.opponentHistory={opponent:'BOS',frozen:true,games:[]};
act(()=>root.render(React.createElement(V3,{site:source})));
assert.equal(document.querySelectorAll('.v3-tabs button').length,6);
assert.equal(document.querySelectorAll('.v3-pick').length,1);
assert(document.querySelector('a[href="#/v3-record"]'));
assert(document.querySelector('.v3-board-score').textContent.includes('Wraith Score'));
assert.equal(document.querySelector('.v3-pick .playbtn').getAttribute('aria-expanded'),'false');assert(!document.querySelector('.v3-prop-analysis'));
assert.equal(document.querySelectorAll('.form-result').length,5);click('Last 10');assert.equal(document.querySelectorAll('.form-result').length,10);
const expand=card=>act(()=>card.querySelector('.playbtn').dispatchEvent(new window.MouseEvent('click',{bubbles:true})));
expand(document.querySelector('.v3-pick'));
assert(document.querySelector('.v3-prop-analysis').textContent.includes('Minutes → this exact line'));
assert(document.querySelector('.v3-opponent-history').textContent.includes('Last 5 vs BOS'));
assert(document.querySelector('.v3-opponent-history').textContent.includes('2 games available'));
assert.equal(document.querySelectorAll('.v3-h2h-table tbody tr').length,2);
assert(document.querySelector('.v3-opponent-history').textContent.includes('1/2 hits'));
expand(document.querySelector('.v3-pick'));assert(!document.querySelector('.v3-prop-analysis'));
click('Riskier leans');assert.equal(document.querySelectorAll('.v3-pick').length,1);expand(document.querySelector('.v3-pick'));assert(document.querySelector('.v3-opponent-history').textContent.includes('No verified previous games'));click('Main plays');
click('Results & record');assert.equal(document.querySelectorAll('.result-card').length,2);assert.equal(document.querySelectorAll('.v3-pick').length,0);
assert.equal(document.querySelector('.v3-summary strong').textContent,'1–1');assert(document.querySelector('.result-card .result-values').textContent.includes('Minutes played35'));
assert(document.body.textContent.includes('Finished with 25'));select('Result filter','LOSS');assert.equal(document.querySelectorAll('.result-card').length,1);assert(document.querySelector('.result-card').textContent.includes('Miss'));
tab('Combos');assert.equal(document.querySelectorAll('.result-card').length,4);for(const stat of ['pr','pa','pra','ra']){select('Market filter',stat);assert.equal(document.querySelectorAll('.result-card').length,1)};
for(const label of ['Moneyline','Spreads','Totals']){tab(label);assert.equal(document.querySelectorAll('.game-result').length,0);click('Forecasts');assert.equal(document.querySelectorAll('.v3-game-card').length,1);click('Evaluation');assert(document.querySelector('.v3-market-panels').textContent.includes('V3 vs V2'));}
const shortlist=structuredClone(source);shortlist.v3.props=Array.from({length:400},(_,i)=>({...row(10+i,'LEAN','PENDING'),entry:{...row(10+i,'LEAN','PENDING').entry,player:`Player ${i}`,game_id:i<200?7:8,tip:i<200?'2026-12-14T23:00:00Z':'2026-12-15T02:00:00Z',prob:.62+i*.0001},variants:{minutes:.60+i*.0001,context:.61+i*.0001,opportunity:.62+i*.0001,full:.62+i*.0001}}));
shortlist.v3.gameBoard.games.push({id:8,away:'LAL',home:'DEN'});
act(()=>root.render(React.createElement(V3,{site:shortlist,key:'shortlist'})));
const groups=()=>[...document.querySelectorAll('.v3-game-group')];
const counts=()=>groups().map(g=>g.querySelectorAll('.v3-pick').length);
assert.deepEqual(counts(),[4,4]);assert(document.querySelector('.v3-featured-note').textContent.includes('400 qualifying props across 2 matchups'));
assert(groups()[0].querySelector('.v3-pick').textContent.includes('Player 199'));assert(groups()[1].querySelector('.v3-pick').textContent.includes('Player 399'));
click('Show 6 more for NYK @ BOS (196 remaining)');assert.deepEqual(counts(),[10,4]);click('Show 6 more for LAL @ DEN (196 remaining)');assert.deepEqual(counts(),[10,10]);
const collapse=groups()[0].querySelectorAll('.v3-matchup-actions button')[1];assert.equal(collapse.textContent,'Collapse matchup');act(()=>collapse.dispatchEvent(new window.MouseEvent('click',{bubbles:true})));assert.deepEqual(counts(),[4,10]);
select('Minimum Wraith Score','70');assert.equal(document.querySelectorAll('.v3-pick').length,0);select('Minimum Wraith Score','55');assert.deepEqual(counts(),[4,4]);
click('Research pool');assert.deepEqual(counts(),[4,4]);assert(document.querySelector('.v3-section-heading h2').textContent.includes('400'));
click('Show 6 more for NYK @ BOS (196 remaining)');assert.deepEqual(counts(),[10,4]);
const archived=structuredClone(source);archived.v3.archive=structuredClone(source.v3);archived.v3.props=shortlist.v3.props.slice(0,20);archived.v3.props[0].entry.date='2026-12-15';archived.v3.archive.props[0].actualMinutes=0;
act(()=>root.render(React.createElement(V3,{site:archived,initialView:'record',key:'record-route'})));
assert.equal(document.querySelectorAll('.v3-pick').length,0);assert.equal(document.querySelectorAll('.result-card').length,2);click('Current V3 revision');assert.equal(document.querySelectorAll('.result-card').length,1);click('Earlier V3 record');assert.equal(document.querySelector('.v3-summary strong').textContent,'1–1');assert(document.querySelector('.result-card').textContent.includes('Minutes played0'));
click('Current V3 revision');assert.equal(document.querySelector('.v3-summary strong').textContent,'—');
// Records default to a completed date instead of hiding last night's results behind today's pending slate.
const completed=structuredClone(source);completed.v3.props.push({...row(99,'LEAN','PENDING'),entry:{...row(99,'LEAN','PENDING').entry,date:'2026-12-15'}});
act(()=>root.render(React.createElement(V3,{site:completed,initialView:'record',key:'completed-default'})));assert.equal(document.querySelectorAll('.result-card').length,2);assert.equal(document.querySelector('.v3-summary strong').textContent,'1–1');
const days=document.querySelectorAll('.v3-history-days button')
assert.equal(days.length,2)
assert.equal(days[1].getAttribute('aria-pressed'),'true')
const original=document.querySelector('.v3-original-play')
assert(original)
act(()=>original.querySelector('summary').click())
assert(original.open)
act(()=>days[0].click())
assert.equal(document.querySelectorAll('.result-card').length,1)
act(()=>days[1].click())
assert.equal(document.querySelectorAll('.result-card').length,2)
tab('Insights');assert(document.body.textContent.includes('Minutes, opportunities or conversion?'));
const zero=structuredClone(source);zero.v3.props=[{...source.v3.props[0],actual:0,actualMinutes:undefined,entry:{...source.v3.props[0].entry,side:'UNDER',line:1.5}}];
act(()=>root.render(React.createElement(V3,{site:zero,initialView:'record',key:'zero-actual'})));assert(document.querySelector('.result-card').textContent.includes('Finished with 0'));assert(document.querySelector('.result-card').textContent.includes('Minutes played—'));assert(document.querySelector('.result-card').textContent.includes('Actual minutes unavailable'));

act(()=>root.render(React.createElement(V3,{site:{v2:source.v2},key:'empty'})));assert(document.body.textContent.includes('Waiting for its first eligible pregame capture'));assert(!document.body.textContent.includes('999'));
const three=structuredClone(archived);three.v3.revision='v3-production-repair-v1';three.v3.archive.revision='v3-joint-role-v1';three.v3.archive.archive=structuredClone(source.v3);act(()=>root.render(React.createElement(V3,{site:three,initialView:'record',key:'three-records'})));assert.equal(document.querySelectorAll('.result-card').length,2);click('Initial V3 archive');assert.equal(document.querySelector('.v3-summary strong').textContent,'1–1');

// A current slate displays secondary options on the main board without changing main counts.
const sparse=structuredClone(source),current=sparse.v3.date,tip='2026-12-14T23:00:00Z';
sparse.v3.liveAt='2026-12-14T18:00:00Z';
sparse.v3.gameBoard={date:current,games:[{id:7,away:'NYK',home:'BOS',tip},{id:8,away:'LAL',home:'DEN',tip},{id:9,away:'CHI',home:'ORL',tip}]};
const secondary=(id,game)=>({...row(id,'LEAN','PENDING'),entry:{...row(id,'LEAN','PENDING').entry,game_id:game,player:'Secondary '+id,prob:.56},variants:{minutes:.55,context:.56,opportunity:.56,full:.56},next:{selectionEvidence:{edge:.005,mainBlocked:true,guardReason:'Below main margin'}}});
sparse.v3.liveProps=[source.v3.props[0],secondary(101,7),secondary(102,8),secondary(103,8)].map(r=>({...r,entry:{...r.entry,quote_at:'2026-12-14T17:55:00Z',source_updated_at:'2026-12-14T17:50:00Z'}}));
const realNow=Date.now;Date.now=()=>Date.parse('2026-12-14T18:00:00Z');
act(()=>root.render(React.createElement(V3,{site:sparse,key:'sparse-live'})));
assert.equal(groups().length,3);assert.equal(document.querySelectorAll('.v3-pick').length,4);
assert(document.querySelector('.v3-live-strip').textContent.includes('1 main plays'));
assert(document.querySelector('.v3-slate-status').textContent.includes('Current slate ready'));
assert(document.querySelector('.v3-slate-status').textContent.includes('Model leans'));
assert.equal(groups()[0].querySelectorAll('.v3-grid').length,2);
assert(groups()[1].textContent.includes('Secondary matchup options'));
expand(groups()[1].querySelector('.v3-pick'));assert(groups()[1].textContent.includes('Detailed joint-rotation evidence is unavailable for this capture'));assert(groups()[1].textContent.includes('Opponent history is unavailable'));
assert(groups()[1].textContent.includes('Below main margin'));
assert(groups()[2].textContent.includes('No qualifying main or secondary option'));
select('Minimum Wraith Score','70');assert.equal(document.querySelectorAll('.v3-pick').length,0);
select('Minimum Wraith Score','55');click('Results & record');assert.equal(document.querySelectorAll('.result-card').length,2);

// On a static deployed board, the browser must age the same current snapshot
// into visible expired research, with no main or secondary qualification.
Date.now=()=>Date.parse('2026-12-14T18:31:00Z');
act(()=>root.render(React.createElement(V3,{site:sparse,key:'expired-live'})));
assert(document.querySelector('.v3-slate-status').textContent.includes('Quotes expired'));
assert.equal(document.querySelectorAll('.v3-pick').length,0);
const researchButtons=[...document.querySelectorAll('.v3-matchup-actions button')].filter(b=>b.textContent.startsWith('Show research for '));
assert.equal(researchButtons.length,2); // Third game has no quotes.
for(const button of researchButtons){
 assert.equal(button.getAttribute('aria-expanded'),'false');
 act(()=>button.dispatchEvent(new window.MouseEvent('click',{bubbles:true})));
 assert.equal(button.getAttribute('aria-expanded'),'true');
}
assert.equal(document.querySelectorAll('.v3-pick').length,4);
assert.equal(document.querySelectorAll('[aria-label="Expired quote research"] .v3-pick').length,4);
assert(document.querySelector('[aria-label="Expired quote research"]').textContent.includes('Not current plays'));
assert.equal(groups().length,3);
const expiredToggle=document.querySelector('[aria-label="Expired quote research"] .v3-compact-toggle');
act(()=>expiredToggle.dispatchEvent(new window.MouseEvent('click',{bubbles:true})));
assert(document.querySelector('[aria-label="Expired quote research"] .v3-analysis'));
assert(document.querySelector('[aria-label="Expired quote research"] .v3-tier').textContent.includes('Expired quote research'));

Date.now=realNow;
window.matchMedia=()=>({matches:true});
// The archive tests above mutate a shared shortlist row's date. Isolate this slate.
const mobileSlate=structuredClone(shortlist);for(const r of mobileSlate.v3.props)r.entry.date='2026-12-14';
act(()=>root.render(React.createElement(V3,{site:mobileSlate,key:'mobile-board'})));
assert.equal(document.querySelectorAll('.v3-pick').length,8);
const matchup=document.querySelector('select[aria-label="Matchup filter"]');assert.equal(matchup.options.length,3);
select('Matchup filter',matchup.options[2].value);assert.equal(groups().length,1);assert.equal(document.querySelectorAll('.v3-pick').length,4);
const toggle=()=>document.querySelector('.v3-compact-toggle');act(()=>toggle().dispatchEvent(new window.MouseEvent('click',{bubbles:true})));assert.equal(document.querySelectorAll('.v3-pick').length,4);assert(document.querySelector('.v3-analysis'));assert(document.querySelector('.v3-prop-analysis'));act(()=>toggle().dispatchEvent(new window.MouseEvent('click',{bubbles:true})));assert.equal(document.querySelectorAll('.v3-pick').length,4);assert(!document.querySelector('.v3-analysis'));
select('Matchup filter','all');assert.equal(groups().length,2);
click('Research pool');assert.equal(groups().length,2);assert.equal(document.querySelectorAll('.v3-pick').length,8);
click('Show 6 more for NYK @ BOS (196 remaining)');
assert.deepEqual(groups().map(g=>g.querySelectorAll('.v3-pick').length),[10,4]);
click('Results & record');assert.equal(groups().length,2);assert.deepEqual(groups().map(g=>g.querySelectorAll('.result-card').length),[6,6]);

act(()=>root.unmount());fs.rmSync(temp,{recursive:true,force:true});console.log('V3 UI passed: 400 qualifying rows, four initially per matchup, independent expansion, frozen records, actuals/minutes, latest completed defaults, combos, game markets, filters, Last 10 and direct record mode.');

