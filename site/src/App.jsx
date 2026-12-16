import { useEffect, useState } from 'react'
import SubscriberHome from './SubscriberHome.jsx'
import Board from './Board.jsx'
import Record from './PrimaryRecord.jsx'
import Combos from './Combos.jsx'
import V3 from './V3.jsx'
import V3PlayerDirectory from './V3PlayerDirectory.jsx'
import PrimaryGames from './PrimaryGames.jsx'
import {primaryModel,resolvePage} from './primaryModel.js'
import InGame from './InGame.jsx'
import { newestLiveReport } from './inGameData.js'
import About from './About.jsx'
import ModelHealth from './ModelHealth.jsx'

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
  const [site, setSite] = useState(null)
  const [error, setError] = useState('')
  const [liveFeed, setLiveFeed] = useState(null)
  const [accessRequired,setAccessRequired] = useState(false)

  useEffect(() => {
    const onHash = () => { setPage(pageFromHash()); window.scrollTo({ top: 0 }) }
    window.addEventListener('hashchange', onHash)
    return () => window.removeEventListener('hashchange', onHash)
  }, [])

  useEffect(() => {
    let active = true
    let pending = false
    const controller = new AbortController()
    const load = async () => {
      if (pending) return
      pending = true
      try {
        const url = new URL(PRIVATE_BOARD ? '/api/picks' : 'data/picks.json', document.baseURI)
        url.searchParams.set('t', Date.now())
        const r = await fetch(url, { cache: 'no-store', signal: controller.signal })
        if (PRIVATE_BOARD && (r.status===401 || r.status===403)) {
          if(active) {setSite(null);setAccessRequired(true);setError(r.status===401 ? 'Open this dashboard inside Whop to verify your account.' : 'Your account does not have access to WraithSznBets NBA Props Dashboard.')}
          return
        }
        if (!r.ok) throw new Error(`The board did not load (${r.status}).`)
        const next = await r.json()
        if (active) {
          setSite((prev) => !prev || (next.generatedAt || '') >= (prev.generatedAt || '') ? next : prev)
          setError('')
          setAccessRequired(false)
        }
      } catch (e) {
        if (active && e.name !== 'AbortError') {
          if(PRIVATE_BOARD) {setSite(null);setError('Could not verify access or load the board. Refresh to try again.')}
          else setError('Could not refresh the board. Your last loaded plays are still shown. The dashboard will check again automatically.')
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
  }, [])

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
    const timer = setInterval(loadLive, 60000)
    return () => { active=false; clearInterval(timer); controller.abort() }
  }, [page])

  useEffect(()=>{if(window.innerWidth<=800){document.querySelector('.top nav a[aria-current="page"]')?.scrollIntoView?.({block:'nearest',inline:'center'})}},[page])

  const primary=primaryModel(site)
  return (
    <>
      <header className="top">
        <a className="brand" href="#/home" aria-label="WraithPicksSZN home">
          <img src="./brand/logo.jpg" alt="" width="44" height="44" />
          <span>WRAITH<span className="brand-accent">SZN</span><small>THE MODEL DASHBOARD</small></span>
        </a>
        <nav aria-label="Pages">
          {PAGES.map(([id, label]) => (
            <a key={id} href={`#/${id}`} aria-current={page === id ? 'page' : undefined}>
              {label}
            </a>
          ))}
        </nav>
      </header>

      {site?.sample && (
        <div className="sample" role="alert">
          Sample data. These plays and results are made up to show the layout. They are not real picks.
        </div>
      )}

      <main id="main-content">
        {error && <div className="notice" role="alert"><p>{error}</p>{accessRequired && <a className="whop-access" href={WHOP_URL} target="_blank" rel="noopener noreferrer">Open WraithSznBets on Whop ↗</a>}</div>}
        {!site && !error && <div className="board-loading" role="status"><p>Loading today’s board…</p><div /><div /><div /></div>}
        {site && !site.sample && ['board','combos','games','v3','v3-record'].includes(page) && <ModelHealth health={site.modelHealth}/>}
        {site && !primary && ['board','combos','record','games'].includes(page) && <p className="notice" role="status">The V2 board is not available yet. The retired V1 board is not shown as V2.</p>}
        {site && page === 'home' && <SubscriberHome site={site}/>}
        {primary && page === 'board' && <Board site={primary} />}
        {primary && page === 'combos' && <Combos site={primary} />}
        {primary && page === 'record' && <Record site={primary} />}
        {primary && page === 'games' && <PrimaryGames site={primary} />}
        {site && ['v3','v3-record'].includes(page) && <V3 key={page} site={site} initialView={page==='v3-record'?'record':'board'} />}
        {site && page === 'players' && <V3PlayerDirectory site={site}/>}
        {site && page === 'ingame' && <InGame site={PRIVATE_BOARD ? site : {...site, halftime:newestLiveReport(site.halftime, liveFeed)}} />}
        {site && page === 'about' && <About site={primary || site} />}
      </main>

      <footer className="foot">
        <p>@wraithpicksszn on Instagram, X and Discord.</p>
      </footer>
    </>
  )
}
