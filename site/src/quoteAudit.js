export function savedQuotes(entry){
 const p=entry||{},tip=Date.parse(p.tip),logged=Date.parse(p.logged_at),cutoff=Math.min(tip,logged)
 if(!Number.isFinite(cutoff)||!['OVER','UNDER'].includes(p.side))return []
 return (Array.isArray(p.book_quotes)?p.book_quotes:[]).filter(q=>{const c=Date.parse(q.capturedAt),u=Date.parse(q.updatedAt);return typeof q.book==='string'&&Number.isFinite(q.line)&&Number.isFinite(c)&&Number.isFinite(u)&&u<=c&&c<=cutoff&&Number.isFinite(q.overOdds)&&Math.abs(q.overOdds)>=100&&Number.isFinite(q.underOdds)&&Math.abs(q.underOdds)>=100}).map(q=>({...q,sameLine:q.line===p.line,selectedOdds:p.side==='UNDER'?q.underOdds:q.overOdds})).sort((a,b)=>Number(b.sameLine)-Number(a.sameLine)||b.selectedOdds-a.selectedOdds)
}
