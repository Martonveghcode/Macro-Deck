// Optional LAN smoke test. Supply the PC's private IPv4 address as the argument.
import {chromium} from '../web/node_modules/playwright/index.mjs'
import {spawn} from 'node:child_process'
import {createInterface} from 'node:readline'
import {createServer} from 'node:net'
import {once} from 'node:events'
import {mkdtemp,readFile,writeFile,rm} from 'node:fs/promises'
import {resolve,join} from 'node:path'
import assert from 'node:assert/strict'

const ip=process.argv[2]
assert(ip,'Specify the local IPv4 address to bind for this test.')
const dir=await mkdtemp(resolve('work/display-'))
const profile=join(dir,'deck.local.json')
const port=createServer().listen(0,'127.0.0.1')
await once(port,'listening')
const deck=JSON.parse(await readFile('config/deck.json','utf8'))
deck.port=port.address().port
deck.live=false
await writeFile(profile,JSON.stringify(deck))
port.close()
await once(port,'close')
const url='http://'+ip+':'+deck.port
const browser=await chromium.launch()
let app,exit
async function start(){
  app=spawn(process.env.MACRODECK_TEST_EXE||'outputs/MacroDeck.exe',['-config',profile,'-tray=false','-open=false'],
    {windowsHide:true,stdio:['pipe','pipe','inherit'],env:{...process.env,LOCALAPPDATA:dir,MACRODECK_HA_TOKEN:''}})
  exit=once(app,'exit')
  for await (const line of createInterface({input:app.stdout})) {
    if(line.startsWith('http:'))return line.replace('/#','/settings#')
  }
  throw Error('App failed to start')
}
async function stop(){
  if(app.exitCode===null)app.stdin.end()
  assert.equal((await exit)[0],0)
}
try {
  const pc=await browser.newPage({viewport:{width:870,height:850}})
  pc.setDefaultTimeout(6000)
  await pc.goto(await start(),{waitUntil:'domcontentloaded'})
  await pc.getByLabel('PC address').selectOption(ip)
  await pc.getByText('Enable and get code').click()
  await pc.getByLabel('Pairing code').waitFor()
  const code=await pc.getByLabel('Pairing code').innerText()
  assert.match(code,/^\d{8}$/)
  const ctx=await browser.newContext({hasTouch:true,viewport:{width:800,height:480}})
  const silk=await ctx.newPage()
  silk.setDefaultTimeout(6000)
  const errors=[]
  silk.on('pageerror',e=>errors.push(e.message))
  await silk.goto(url,{waitUntil:'domcontentloaded'})
  const input=silk.getByLabel('Pairing code')
  await input.waitFor()
  assert.equal((await ctx.request.get(url+'/api/prompt/inbox')).status(),401)
  await silk.screenshot({path:'work/display-login.png'})
  const connect=silk.getByRole('button',{name:'Connect',exact:true})
  await input.fill(code==='00000000'?'11111111':'00000000')
  await connect.tap()
  await silk.getByText(/Incorrect code/).waitFor()
  await input.fill(code)
  await connect.tap()
  await silk.locator('.pad').first().waitFor()
  assert.equal(await silk.locator('.empty,[aria-label="Settings"]').count(),0)
  await silk.locator('.pad').first().tap()
  await silk.getByText('Dry run ✓').first().waitFor()
  assert.equal((await ctx.request.get(url+'/api/settings')).status(),404)
  const inbox=await ctx.newPage()
  await inbox.goto(url+'/api/prompt/inbox',{waitUntil:'domcontentloaded'})
  await inbox.getByText('Local only').waitFor({timeout:5000})
  assert.equal((await ctx.request.get(url+'/prompt/history')).status(),401)
  await inbox.close()
  const state=await ctx.storageState()
  assert(state.cookies.some(c=>c.httpOnly&&c.expires>Date.now()/1000+86400))
  await ctx.close()
  await pc.goto('about:blank')
  await stop()
  await pc.goto(await start(),{waitUntil:'domcontentloaded'})
  const again=await browser.newPage({storageState:state})
  again.setDefaultTimeout(6000)
  await again.goto(url,{waitUntil:'domcontentloaded'})
  await again.locator('.pad').first().waitFor()
  assert.equal(await again.locator('.tools, [aria-label="Sign out"]').count(),0)
  await again.evaluate(()=>fetch('/api/logout',{method:'POST'}))
  await again.reload({waitUntil:'domcontentloaded'})
  await again.getByLabel('Pairing code').waitFor()
  await pc.getByText('Turn off and forget').click()
  await pc.getByText('Enable and get code').waitFor()
  assert.deepEqual(errors,[])
  console.log('Passed LAN pairing, wrong code, dry-run action, private inbox, settings isolation, restart, sign-out and disable')
} finally {
  await browser.close()
  await stop()
  await rm(dir,{recursive:true})
}
