// Data is never intercepted or cached. Keep only this site's offline shell.
const SHELL = 'wraith-shell-v2'
self.addEventListener('install', () => self.skipWaiting())
self.addEventListener('activate', (e) => {
  e.waitUntil(caches.keys().then(ks=>Promise.all(ks.filter(k=>k.startsWith('wraith-shell-')&&k!==SHELL).map(k=>caches.delete(k)))).then(()=>self.clients.claim()))
})
self.addEventListener('fetch', (e) => {
  const req=e.request,url=new URL(req.url)
  if(req.method!=='GET'||url.origin!==self.location.origin||!url.href.startsWith(self.registration.scope)||/\/(data|api|internal)\//.test(url.pathname))return
  e.respondWith(fetch(req).then(res=>{
    if(res.ok&&!res.headers.get('cache-control')?.includes('no-store')){
      const copy=res.clone()
      caches.open(SHELL).then(c=>c.put(req,copy)).catch(()=>{})
    }
    return res
  }).catch(async()=>{const cached=await caches.open(SHELL).then(c=>c.match(req));return cached||Response.error()}))
})
