import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import {readFileSync,existsSync} from 'node:fs'
import {createHash} from 'node:crypto'
import {dashboardPayloads} from './src/dashboardPayload.js'

function publicDashboardPayloads(){
  return {name:'public-dashboard-payloads',apply:'build',generateBundle(){
    const path=new URL('./public/data/picks.json',import.meta.url)
    if(!existsSync(path))return
    const site=JSON.parse(readFileSync(path,'utf8')),profiles={}
    for(const [name,payload] of Object.entries(dashboardPayloads(site))){
      const data=JSON.stringify(payload),version=createHash('sha256').update(data).digest('hex').slice(0,20)
      const file=`dashboard-${name}.json`
      profiles[name]={file,version}
      this.emitFile({type:'asset',fileName:'data/'+file,source:JSON.stringify({version,data:payload})})
      console.log(`[dashboard] ${name}: ${Math.round(Buffer.byteLength(data)/1024)} KiB`)
    }
    this.emitFile({type:'asset',fileName:'data/dashboard-index.json',source:JSON.stringify({schema:1,profiles})})
  }}
}

// base './' keeps every asset path relative, so the build works from a GitHub Pages project
// path such as https://name.github.io/repo/ as well as from a custom domain.
const privateBoard=process.env.VITE_PRIVATE_BOARD==='true'
if (privateBoard && !process.env.WRAITH_PRIVATE_PUBLIC_DIR) throw new Error('Use npm run build:private to exclude premium data.')
export default defineConfig({
  base: privateBoard ? '/' : './',
  publicDir: privateBoard ? process.env.WRAITH_PRIVATE_PUBLIC_DIR : 'public',
  plugins: [react(), ...(!privateBoard ? [publicDashboardPayloads()] : []), ...(privateBoard ? [{ name:'private-base', transformIndexHtml(){return [{tag:'base',attrs:{href:'/'},injectTo:'head-prepend'}]} }] : [])],
})
