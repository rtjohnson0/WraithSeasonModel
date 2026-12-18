import {useState,useEffect} from 'react'
import './studio-navigation.scss'
const groups=[['Dashboard',['home','board','combos','v3','ingame']],['Research',['players','games']],['Performance',['record','v3-record']],['Help',['about']]]
export default function StudioNavigation({pages,page}){
 const [open,setOpen]=useState(false)
 useEffect(()=>setOpen(false),[page])
 const indexed=new Map(pages),sections=groups.map(([label,ids])=>[label,ids.filter(id=>indexed.has(id))]).filter(([,ids])=>ids.length),unknown=pages.filter(([id])=>!groups.some(([,ids])=>ids.includes(id)))
 if(unknown.length)sections.push(['More',unknown.map(([id])=>id)])
 const quick=['board','v3','players','v3-record'].filter(id=>indexed.has(id));if(quick.length<4&&indexed.has('home'))quick.unshift('home')
 const quickLabel={board:'V2 board',v3:'V3 board',players:'Players','v3-record':'Results',home:'Home'}
 const links=ids=>ids.map(id=><a key={id} href={'#/'+id} aria-current={page===id?'page':undefined} onClick={()=>setOpen(false)}>{indexed.get(id)}</a>)
 return <div className="studio-navigation"><nav className="studio-desktop" aria-label="Pages">{sections.map(([label,ids])=><div className="studio-nav-group" key={label}><span>{label}</span><div>{links(ids)}</div></div>)}</nav><div className="studio-mobile"><span className="studio-current">{indexed.get(page)||'Wraith'}</span><button type="button" aria-expanded={open} aria-controls="studio-menu" onClick={()=>setOpen(v=>!v)}>{open?'Close menu':'All sections'}</button></div>{open&&<nav id="studio-menu" className="studio-menu" aria-label="All sections">{sections.map(([label,ids])=><section key={label}><strong>{label}</strong>{links(ids)}</section>)}</nav>}<nav className="studio-bottom" aria-label="Quick navigation">{quick.map(id=><a key={id} href={'#/'+id} aria-label={indexed.get(id)} aria-current={page===id?'page':undefined} onClick={()=>setOpen(false)}>{quickLabel[id]||indexed.get(id)}</a>)}<button aria-expanded={open} aria-controls={open?'studio-menu':undefined} type="button" onClick={()=>setOpen(v=>!v)}>More</button></nav></div>
}
