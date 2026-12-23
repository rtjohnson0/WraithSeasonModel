import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import {existsSync} from 'node:fs'
import {resolve} from 'node:path'
import {readDashboardJson,writeDashboardProfiles} from './src/publicDashboardBuild.js'
import {dashboardPayloads} from './src/dashboardPayload.js'

function publicDashboardPayloads(){
  return {name:'public-dashboard-payloads',apply:'build',async writeBundle(options){
    const path=new URL('./public/data/picks.json',import.meta.url)
    if(!existsSync(path))return
    const site=await readDashboardJson(path)
    // Write directly to the output directory, avoiding Rollup's in-memory asset
    // strings and retaining the established manifest/profile contract.
    await writeDashboardProfiles(resolve(options.dir,'data'),dashboardPayloads(site))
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
