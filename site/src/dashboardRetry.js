// GitHub Pages can briefly serve a new manifest with an older payload.
// Retry the entire public request (including the manifest) before showing
// a load error. Never use this for the protected Whop endpoint.
function pause(ms,signal){
 return new Promise((resolve,reject)=>{
  if(signal?.aborted){reject(signal.reason??new DOMException('Aborted','AbortError'));return}
  const abort=()=>{clearTimeout(timer);reject(signal.reason??new DOMException('Aborted','AbortError'))}
  const timer=setTimeout(()=>{signal?.removeEventListener('abort',abort);resolve()},ms)
  signal?.addEventListener('abort',abort,{once:true})
 })
}
export async function retryDashboardLoad(load,signal,wait=pause){
 for(const delay of [0,800,1800]){
  if(signal?.aborted)throw signal.reason??new DOMException('Aborted','AbortError')
  if(delay)await wait(delay,signal)
  try{return await load()}catch(error){
   if(error?.name==='AbortError'||signal?.aborted||delay===1800)throw error
  }
 }
}
