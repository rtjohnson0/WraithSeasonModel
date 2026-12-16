const valid=p=>Number.isFinite(p)&&p>=0&&p<=1
const loss=(p,y)=>-Math.log(Math.max(.001,Math.min(.999,y?p:1-p)))
export function reliability(rows){
 const graded=rows.filter(r=>['WIN','LOSS'].includes(r.result)&&Number.isFinite(r.actual)&&valid(r.entry?.prob))
 const bins=Array.from({length:10},(_,i)=>({lower:i/10,upper:(i+1)/10,n:0,p:0,y:0,dates:new Set()}))
 let brier=0,log=0,matched=0,modelLoss=0,bookLoss=0,modelBrier=0,bookBrier=0
 for(const r of graded){const p=r.entry.prob,y=r.result==='WIN'?1:0,b=bins[Math.min(9,Math.floor(p*10))];b.n++;b.p+=p;b.y+=y;b.dates.add(r.entry.date);brier+=(p-y)**2;log+=loss(p,y)
 const q=r.entry.side==='UNDER'?1-r.marketOver:r.marketOver
 if(Number.isFinite(r.marketOver)&&r.marketOver>0&&r.marketOver<1&&['OVER','UNDER'].includes(r.entry.side)){matched++;modelLoss+=loss(p,y);bookLoss+=loss(q,y);modelBrier+=(p-y)**2;bookBrier+=(q-y)**2}}
 return {n:graded.length,days:new Set(graded.map(r=>r.entry.date)).size,brier:graded.length?brier/graded.length:null,log:graded.length?log/graded.length:null,bins:bins.filter(b=>b.n).map(b=>({...b,days:b.dates.size,p:b.p/b.n,y:b.y/b.n})),matched,modelLoss:matched?modelLoss/matched:null,bookLoss:matched?bookLoss/matched:null,modelBrier:matched?modelBrier/matched:null,bookBrier:matched?bookBrier/matched:null}
}
