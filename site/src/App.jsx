import { useEffect, useState, lazy, Suspense } from 'react'
import StudioNavigation from './StudioNavigation.jsx'
import SubscriberHome from './SubscriberHome.jsx'






import {primaryModel,resolvePage} from './primaryModel.js'

import { newestLiveReport } from './inGameData.js'

import ModelHealth from './ModelHealth.jsx'
import {dashboardProfile} from './dashboardPayload.js'
import {retryDashboardLoad} from './dashboardRetry.js'

const Board = lazy(()=>import('./Board.jsx'))
const Record = lazy(()=>import('./PrimaryRecord.jsx'))
const Combos = lazy(()=>import('./Combos.jsx'))
const V3 = lazy(()=>import('./V3.jsx'))
const V3PlayerDirectory = lazy(()=>import('./V3PlayerDirectory.jsx'))
const PrimaryGames = lazy(()=>import('./PrimaryGames.jsx'))
const InGame = lazy(()=>import('./InGame.jsx'))
const About = lazy(()=>import('./About.jsx'))

const PRIVATE_BOARD = import.meta.env.VITE_PRIVATE_BOARD === 'true'
const WHOP_URL = 'https://whop.com/wraithsznbets'

const PAGES = [
  ['home','Dashboard'],
  ['board', 'Board'],
  ['combos', 'Combos'],
  ['record', 'Record'],
  ['games', 'Game markets'],
  ['ingame', 'In-Game'], 
  ['v3', 'V3 testing'],
  ['v3-record','V3 record'],
  ['players','Players'],
  ['about', 'How it works'],
]

function pageFromHash() {
  return resolvePage(window.location.hash)
}

export default function App() {
  const [page, setPage] = useState(pageFromHash())
  const [loaded, setLoaded] = useState(null)
  const [history,setHistory] = useState(false)
  const [retry,setRetry] = useState(0)
  const profile=PRIVATE_BOARD?'private':dashboardProfile(page,history)
  const site=loaded?.profile===profile?loaded.data:null
  const [error, setError] = useState('')
  const [liveFeed, setLiveFeed] = useState(null)
  const [accessRequired,setAccessRequired] = useState(false)

  useEffect(() => {
    const onHash = () => { setPage(pageFromHash()); setHistory(false); window.scrollTo({ top: 0 }) }
    window.addEventListener('hashchange', onHash)
    return () => window.removeEventListener('hashchange', onHash)
  }, [])

  useEffect(() => {
    let active = true
    let pending = false
    let version = null
    setLoaded(prev=>prev?.profile===profile?prev:null)
    setError('')
    const controller = new AbortController()
    const loadOnce = async () => {
        let url = new URL(PRIVATE_BOARD ? '/api/picks' : 'data/picks.json', document.baseURI)
        let nextVersion = null
        if (!PRIVATE_BOARD) {
          const index = await fetch(new URL('data/dashboard-index.json',document.baseURI),{cache:'no-store',signal:controller.signal})
          // Older deployments and the Vite dev server have no generated index.
          if(index.ok && !index.headers.get('content-type')?.includes('text/html')){
            const manifest=await index.json(),entry=manifest.profiles?.[profile]
            if(manifest.schema!==1||!entry||entry.file!==`dashboard-${profile}.json`||!entry.version)throw new Error('Invalid dashboard index')
            if(version===entry.version)return
            nextVersion=entry.version
            url=new URL('data/'+entry.file,document.baseURI)
          }else if(index.status!==404 && !index.ok)throw new Error('Could not load dashboard index')
        }
        url.searchParams.set('t',nextVersion||Date.now())
        const r = await fetch(url, { cache: 'no-store', signal: controller.signal })
        if (PRIVATE_BOARD && (r.status===401 || r.status===403)) {
          if(active) {setLoaded(null);setAccessRequired(true);setError(r.status===401 ? 'Open this dashboard inside Whop to verify your account.' : 'Your account does not have access to WraithSznBets NBA Props Dashboard.')}
          return
        }
        if (!r.ok) throw new Error(`The board did not load (${r.status}).`)
        const response = await r.json()
        if(nextVersion && (response.version!==nextVersion||!response.data))throw new Error('Dashboard deployment is updating')
        const next=nextVersion?response.data:response
        if (active) {
          version=nextVersion
          setLoaded(prev=>prev?.profile===profile&&(next.generatedAt||'')<(prev.data.generatedAt||'')?prev:{profile,data:next})
          setError('')
          setAccessRequired(false)
        }
    }
    const load = async () => {
      if (pending) return
      pending = true
      try {
        if(PRIVATE_BOARD)await loadOnce()
        else await retryDashboardLoad(loadOnce,controller.signal)
      } catch (e) {
        if (active && e.name !== 'AbortError') {
          if(PRIVATE_BOARD) {setLoaded(null);setError('Could not verify access or load the board. Refresh to try again.')}
          else setError('Could not load the board. Retry now or wait for the automatic refresh.')
        }
      } finally { pending = false }
    }
    load()
    const timer = setInterval(load, 60000)
    const onVisible = () => document.visibilityState === 'visible' && load()
    document.addEventListener('visibilitychange', onVisible)
    return () => {
      active = false
      controller.abort()
      clearInterval(timer)
      document.removeEventListener('visibilitychange', onVisible)
    }
  }, [profile,retry])

  useEffect(() => {
    if (PRIVATE_BOARD || page !== 'ingame') return
    let active = true, pending = false
    const controller = new AbortController()
    const loadLive = async () => {
      if (pending) return
      pending = true
      try {
        const url = new URL('https://raw.githubusercontent.com/rtjohnson0/WraithSeasonModel/live-feed/live-feed/halftime.json')
        url.searchParams.set('t', Date.now())
        const r = await fetch(url, {cache:'no-store', signal:controller.signal})
        if (r.ok) {
          const next = await r.json()
          if (active) setLiveFeed(prev => newestLiveReport(prev, next))
        }
      } catch { /* Last capture expires naturally; never invent live data. */ }
      finally { pending = false }
    }
    loadLive()
    const timer = setInterval(loadLive, 20000)
    return () => { active=false; clearInterval(timer); controller.abort() }
  }, [page])


  const primary=primaryModel(site)
  return (
    <>
      <header className="top">
        <a className="brand" href="#/home" aria-label="WraithPicksSZN home">
          <img src="./brand/logo.jpg" alt="" width="44" height="44" />
          <span>WRAITH<span className="brand-accent">SZN</span><small>THE MODEL DASHBOARD</small></span>
        </a>
        <StudioNavigation pages={PAGES} page={page}/>
      </header>

      {site?.sample && (
        <div className="sample" role="alert">
          Sample data. These plays and results are made up to show the layout. They are not real picks.
        </div>
      )}

      <main id="main-content">
        {error && <div className="notice" role="alert"><p>{error}</p><button type="button" className="record-more" onClick={()=>setRetry(n=>n+1)}>Retry loading</button>{accessRequired && <a className="whop-access" href={WHOP_URL} target="_blank" rel="noopener noreferrer">Open WraithSznBets on Whop ↗</a>}</div>}
        {!site && !error && <div className="board-loading" role="status"><p>Loading today’s board…</p><div /><div /><div /></div>}
        {site && !site.sample && ['board','combos','games','v3','v3-record'].includes(page) && <ModelHealth health={site.modelHealth}/>}
        {site && !primary && ['board','combos','record','games'].includes(page) && <p className="notice" role="status">The V2 board is not available yet. The retired V1 board is not shown as V2.</p>}
        <Suspense fallback={<div className="board-loading" role="status"><p>Opening dashboard…</p><div/><div/><div/></div>}>
        {site && page === 'home' && <SubscriberHome site={site}/>}
        {primary && page === 'board' && <Board site={primary} />}
        {primary && page === 'combos' && <Combos site={primary} />}
        {primary && page === 'record' && <Record site={primary} />}
        {primary && page === 'games' && <PrimaryGames site={primary} />}
        {site && ['v3','v3-record'].includes(page) && <V3 key={page} site={site} initialView={page==='v3-record'?'record':'board'} initialTab={page==='v3-record'&&history?'insights':'props'} onLoadHistory={()=>setHistory(true)} />}
        {site && page === 'players' && <V3PlayerDirectory site={site}/>}
        {site && page === 'ingame' && <InGame site={PRIVATE_BOARD ? site : {...site, halftime:newestLiveReport(site.halftime, liveFeed)}} />}
        {site && page === 'about' && <About site={primary || site} />}
        </Suspense>
      </main>

      <footer className="foot">
        <p>@wraithpicksszn on Instagram, X and Discord.</p>
      </footer>
    </>
  )
}
