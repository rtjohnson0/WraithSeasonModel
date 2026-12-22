// Never infer that an empty board means a successful refresh.
export function captureNotice(attempt){
 if(!attempt)return null
 const {state,sources,ready,games}=attempt
 if(state==='failed')return 'Latest V3 refresh failed. Any remaining current forecasts are from an earlier capture; expired quotes remain research only.'
 if(state==='no-sources')return 'Latest refresh found no usable paired source markets. No new forecasts were published.'
 if(state==='no-eligible')return 'Latest refresh evaluated '+sources+' source markets, but none could be captured with valid, fresh evidence.'
 if(state==='partial'){
  const missing=Object.values(games||{}).filter(g=>g.sources>0&&g.ready===0).length
  return 'Latest refresh captured '+ready+' of '+sources+' source markets.'+(missing?' '+missing+' matchup(s) with source markets had no valid new forecast.':'')+' Main selection is a separate step.'
 }
 return null
}
