// Node-only build helpers. Public data can grow beyond V8's single-string limit.
// Keep the existing profile schema and exact selection/record data intact.
import {createReadStream,createWriteStream,readFileSync,statSync} from 'node:fs'
import {mkdir,writeFile} from 'node:fs/promises'
import {constants} from 'node:buffer'
import {createHash} from 'node:crypto'
import {join} from 'node:path'
import {Readable} from 'node:stream'
import {pipeline} from 'node:stream/promises'
import streamJson from 'stream-json'
import StreamValues from 'stream-json/streamers/StreamValues.js'

export async function readDashboardJson(path,{stringLimit=constants.MAX_STRING_LENGTH}={}){
  // Byte size is a conservative upper bound on decoded UTF-16 length.
  if(statSync(path).size < stringLimit)return JSON.parse(readFileSync(path,'utf8'))
  let result,count=0
  await pipeline(
    createReadStream(path),
    streamJson.parser({streamKeys:false,streamStrings:false,streamNumbers:false}),
    StreamValues.streamValues(),
    async source=>{
      for await(const {value} of source){result=value;count++}
    }
  )
  if(count!==1 || !result || typeof result!=='object' || Array.isArray(result))
    throw new Error('Expected exactly one dashboard JSON object')
  return result
}

// Parsed dashboard values are JSON data plus undefined optional properties.
// Encode bounded subtrees rather than asking V8 to stringify the full report.
export function* jsonChunks(value,depth=0){
  // Large arrays (including archived props) are always split by entry.
  if(value===null || typeof value!=='object' || (depth>=3 && !Array.isArray(value))){
    try{
      yield JSON.stringify(value)??'null'
      return
    }catch(error){
      if(!(error instanceof RangeError) || value===null || typeof value!=='object')throw error
    }
  }
  const array=Array.isArray(value)
  yield array?'[':'{'
  let first=true
  const keys=array?Array.from({length:value.length},(_,i)=>i):Object.keys(value)
  for(const key of keys){
    const item=value[key]
    if(!array && item===undefined)continue
    if(!first)yield ','
    first=false
    if(!array)yield JSON.stringify(key)+':'
    yield* jsonChunks(item,depth+1)
  }
  yield array?']':'}'
}

export async function writeDashboardProfile(path,payload){
  const hash=createHash('sha256')
  let bytes=0,version
  function* wrapped(){
    yield '{"data":'
    // Batch small chunks to avoid thousands of tiny stream writes.
    let batch=''
    for(const chunk of jsonChunks(payload)){
      hash.update(chunk)
      bytes+=Buffer.byteLength(chunk)
      if(batch.length+chunk.length>64*1024){
        if(batch)yield batch
        batch=''
      }
      if(chunk.length>64*1024)yield chunk
      else batch+=chunk
    }
    if(batch)yield batch
    version=hash.digest('hex').slice(0,20)
    yield ',"version":'+JSON.stringify(version)+'}'
  }
  await pipeline(Readable.from(wrapped(),{objectMode:false}),createWriteStream(path))
  return {version,bytes}
}

export async function writeDashboardProfiles(directory,profiles){
  await mkdir(directory,{recursive:true})
  const manifest={}
  for(const [name,payload] of Object.entries(profiles)){
    const file=`dashboard-${name}.json`
    const {version,bytes}=await writeDashboardProfile(join(directory,file),payload)
    manifest[name]={file,version}
    console.log(`[dashboard] ${name}: ${Math.round(bytes/1024)} KiB`)
  }
  // Publish only after every profile has been written successfully.
  await writeFile(join(directory,'dashboard-index.json'),JSON.stringify({schema:1,profiles:manifest}))
}
