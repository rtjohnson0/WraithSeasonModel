// node site/src/v3VolumeReplay.mjs dashboard-core.json dashboard-v3-record.json YYYY-MM-DD YYYY-MM-DD
// Retrospective singles diagnostic. V2 settled volume is only known after grading.
// Do not use this cap for live decisions or interpret this as the published V3 card.
import {readFileSync} from 'node:fs'
import {pathToFileURL} from 'node:url'
import {orderMatchup,priceContext} from './v3Presentation.js'
import {wraithModelScore} from './v3Score.js'

export function replay(days,rows,start,end,mode){
 const daily=[],total={}
 for(const {date,wins,losses} of days){
  if(date<start||date>end||!(wins+losses))continue
  const pool=rows.filter(r=>r.entry.date===date)
  if(!pool.length)throw Error('Missing V3 singles for '+date)
  const eligible=pool.filter(r=>Date.parse(r.entry.logged_at)<Date.parse(r.entry.tip)
    &&priceContext(r).edge!==null&&wraithModelScore(r)!==null)
  const picks=orderMatchup(eligible,mode).slice(0,wins+losses)
  const day={v2Wins:wins,v2Losses:losses,excluded:pool.length-eligible.length,
   shortage:wins+losses-picks.length,v3Wins:0,v3Losses:0,unresolved:0,units:0}
  // Grade after selection. Never backfill a missing outcome.
  for(const {result,entry:{odds}} of picks){
   if(result==='WIN'){day.v3Wins++;day.units+=odds>0?odds/100:-100/odds}
   else if(result==='LOSS'){day.v3Losses++;day.units--}
   else day.unresolved++
  }
  for(const [k,x] of Object.entries(day))total[k]=(total[k]??0)+x
  daily.push({date,...day})
 }
 if(!daily.length)throw Error('No graded V2 dates in range')
 return [...daily,{date:'Total',...total}]
}

if(process.argv[1]&&import.meta.url===pathToFileURL(process.argv[1]).href){
 const [core,record,start,end]=process.argv.slice(2)
 if(!start||!end||start>end)throw Error('Supply core and record exports, start and end dates')
 const read=file=>JSON.parse(readFileSync(file,'utf8')).data
 const days=read(core).v2.record.daily,rows=read(record).v3.props
 for(const mode of ['confidence','balanced','value']){
  console.log(mode,'retrospective V2 settled volume, V3 singles only, one unit per graded quote')
  console.table(replay(days,rows,start,end,mode))
 }
}
