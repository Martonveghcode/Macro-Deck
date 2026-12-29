// Exercise the exact Windows binary with no profile, from a different cwd.
import { chromium } from '../web/node_modules/playwright/index.mjs'
import { spawn, spawnSync } from 'node:child_process'
import { once } from 'node:events'
import { mkdir, mkdtemp, readFile, rmdir } from 'node:fs/promises'
import { resolve } from 'node:path'
import { createInterface } from 'node:readline'
import { createHash } from 'node:crypto'
import assert from 'node:assert/strict'

const exe=resolve(process.env.MACRODECK_TEST_EXE||'outputs/MacroDeck.exe')
await mkdir('work',{recursive:true})
const profile=await mkdtemp(resolve('work/first-run-'))
const env={...process.env,LOCALAPPDATA:profile,MACRODECK_HA_TOKEN:'',MACRODECK_HA_URL:''}
const options={cwd:profile,env,windowsHide:true}
const help=spawnSync(exe,['-help'],{...options,encoding:'utf8',timeout:5000})
assert.match(help.stderr,/-config/)
assert.doesNotMatch(help.stderr,/-(dev|stdio)\b/)
const app=spawn(exe,['-tray=false'],options)
const exit=once(app,'exit')
let browser
try{
  let link
  for await(const line of createInterface({input:app.stdout}))if(line.startsWith('http:')){link=new URL(line);break}
  assert(link,'first run failed')
  const headers={Authorization:'Bearer '+link.hash.slice(1)}
  const settings=await (await fetch(link.origin+'/api/settings',{headers})).json()
  const defaults=JSON.parse(await readFile('config/deck.json','utf8'))
  assert.equal(settings.dev,false)
  assert.equal(settings.deck.live,defaults.live)
  assert.equal(settings.deck.profile,defaults.profile)
  assert.deepEqual(settings.deck.slots,defaults.slots)
  assert.deepEqual(settings.deck.macros,defaults.macros)
  assert.equal(settings.deck.tabs?.length||0,0)
  assert.equal(settings.deck.display.widgets?.length||0,0)
  assert.equal(settings.deck.display.wallpaper?.mode||'solid','solid')
  assert(settings.path.startsWith(profile))
  const google=await (await fetch(link.origin+'/api/google',{headers})).json()
  assert(!google.calendar&&!google.tasks&&!google.pending)
  const files=JSON.parse(await readFile('web/dist/backgrounds.json','utf8'))
  for(const [name,digest] of Object.entries(files)){
    const res=await fetch(link.origin+'/'+name)
    assert.equal(res.status,200,name)
    assert.equal(createHash('sha256').update(Buffer.from(await res.arrayBuffer())).digest('hex'),digest)
  }
  assert.equal((await fetch(link.origin+'/assets/backgrounds/unlisted.js')).status,404)
  browser=await chromium.launch()
  const page=await browser.newPage()
  const errors=[],requests=[]
  page.on('pageerror',e=>errors.push(e.message))
  page.on('request',req=>requests.push(new URL(req.url()).pathname))
  await page.goto(link.href,{waitUntil:'domcontentloaded'})
  await page.locator('.pad').first().waitFor({timeout:5000})
  assert.equal(await page.locator('.pad').count(),defaults.macros.length)
  await page.waitForTimeout(1000)
  assert.deepEqual(requests.filter(p=>/\/backgrounds\/|\/(Studio|News|Calendar|PromptInbox)-/.test(p)),[])
  assert.deepEqual(requests.filter(p=>p.startsWith('/api/')),['/api/events','/api/media'])
  const bytes=await page.evaluate(()=>performance.getEntriesByType('resource').filter(r=>r.name.includes('/assets/')).reduce((n,r)=>n+r.decodedBodySize,0))
  assert.deepEqual(errors,[])
  console.log('Verified factory settings, production flags, external backgrounds and idle requests. Initial dashboard JS and CSS bytes',bytes)
} finally {
  await browser?.close()
  app.stdin.end()
  assert.equal((await exit)[0],0)
  await rmdir(profile)
}
