import {test} from 'node:test'
import assert from 'node:assert/strict'
import {mkdtemp,writeFile,readFile,rm} from 'node:fs/promises'
import {tmpdir} from 'node:os'
import {join} from 'node:path'
import {createHash} from 'node:crypto'
import {readDashboardJson,jsonChunks,writeDashboardProfiles} from './publicDashboardBuild.js'

test('oversized input uses streaming parser with same values and rejects malformed data',async()=>{
  const dir=await mkdtemp(join(tmpdir(),'wraith-json-'))
  try{
    const source=join(dir,'picks.json')
    const expected={generatedAt:'now',v3:{props:[{entry:{player:'A 🎯',date:'2026-12-23'},actual:2.5}],archive:{props:[{result:'WIN'}]}}}
    await writeFile(source,JSON.stringify(expected,null,2))
    assert.deepEqual(await readDashboardJson(source),expected)
    assert.deepEqual(await readDashboardJson(source,{stringLimit:1}),expected)
    await writeFile(source,'{"v3": [')
    await assert.rejects(readDashboardJson(source,{stringLimit:1}))
  }finally{await rm(dir,{recursive:true,force:true})}
})

test('profile bytes, optional values and version agree with standard JSON without monolithic serialization',async()=>{
  const dir=await mkdtemp(join(tmpdir(),'wraith-profiles-'))
  try{
    const payload={generatedAt:'now',v3:{props:[{entry:{player:'A 🎯'},analysis:{text:'x'.repeat(100000)},optional:undefined}],archive:{props:[{result:'WIN',actual:0}]}},optional:undefined}
    const canonical=JSON.stringify(payload)
    assert.equal([...jsonChunks(payload)].join(''),canonical)
    await writeDashboardProfiles(dir,{'v3-history':payload})
    const manifest=JSON.parse(await readFile(join(dir,'dashboard-index.json'),'utf8'))
    const result=JSON.parse(await readFile(join(dir,manifest.profiles['v3-history'].file),'utf8'))
    const expected=createHash('sha256').update(canonical).digest('hex').slice(0,20)
    assert.equal(result.version,expected)
    assert.equal(manifest.profiles['v3-history'].version,expected)
    assert.deepEqual(result.data,JSON.parse(canonical))
  }finally{await rm(dir,{recursive:true,force:true})}
})
