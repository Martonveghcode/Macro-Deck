import { chromium } from '../web/node_modules/playwright/index.mjs'
import { spawn } from 'node:child_process'
import { createInterface } from 'node:readline'
import { once } from 'node:events'
import { readFile, writeFile, unlink } from 'node:fs/promises'
import { resolve } from 'node:path'
import { createServer } from 'node:net'
import assert from 'node:assert/strict'

const listener=createServer().listen(0,'127.0.0.1')
await once(listener,'listening')
const deck=JSON.parse(await readFile('config/deck.json','utf8'))
deck.port=listener.address().port
deck.live=false
listener.close()
const path='work/prompt-test-'+process.pid+'.local.json'
await writeFile(path,JSON.stringify(deck),{flag:'wx'})
const app=spawn(process.env.MACRODECK_TEST_EXE||'outputs/MacroDeck.exe',['-config',path,'-tray=false'],{windowsHide:true,stdio:['pipe','pipe','inherit'],env:{...process.env,LOCALAPPDATA:resolve('work/test-profile'),MACRODECK_HA_TOKEN:''}})
const exit=once(app,'exit')
let browser
try{
  let link
  for await (const line of createInterface({input:app.stdout}))if(line.startsWith('http:')){link=line;break}
  assert(link)
  const origin=new URL(link).origin
  browser=await chromium.launch()
  const ctx=await browser.newContext({viewport:{width:1340,height:800}})
  ctx.setDefaultTimeout(7500)
  const page=await ctx.newPage()
  const button=(p,name)=>p.getByRole('button',{name,exact:true})
  const errors=[]
  ctx.on('weberror',error=>errors.push(error.error().message))
  await page.goto(link,{waitUntil:'domcontentloaded'})
  const popup=page.waitForEvent('popup')
  await button(page,'Settings').click()
  const editor=await popup
  await button(editor,'Widgets').click()
  await button(editor,'Add Prompt status').click()
  await page.locator('.prompt-status').waitFor()
  const saving=editor.waitForResponse(r=>r.url().endsWith('/api/settings')&&r.request().method()==='PUT')
  await button(editor,'Save changes').click()
  const saved=await saving
  assert.equal(saved.status(),200,await saved.text())
  await button(editor,'Done').click()
  const inbox=page.waitForEvent('popup')
  await button(page,'Open prompt inbox').click()
  const inboxPage=await inbox
  await inboxPage.setViewportSize({width:530,height:670})
  await inboxPage.getByText('Local only').waitFor()
  await inboxPage.screenshot({path:'work/inbox-empty.png'})
  assert.equal(new URL(inboxPage.url()).pathname,'/prompt/inbox')
  assert.equal(await inboxPage.locator('form,input').count(),0)
  assert.equal((await fetch(origin+'/prompt',{method:'POST',body:'Write a short packing list'})).status,201)
  await page.locator('.prompt-status').getByText('Received').waitFor()
  await inboxPage.getByText('Write a short packing list').waitFor()
  assert.equal(await (await fetch(origin+'/prompt')).text(),'Write a short packing list')
  for(let i=1;i<=11;i++){
    const res=await fetch(origin+'/prompt',{method:'POST',body:'Test '+i})
    assert.equal(res.status,201)
  }
  const last=await (await fetch(origin+'/prompt',{method:'POST',body:'Plan a morning hike near the lake'})).json()
  await inboxPage.getByText('Plan a morning hike near the lake').waitFor()
  assert.equal(await inboxPage.locator('li').count(),9)
  assert.equal(await inboxPage.getByText('Test 3',{exact:true}).count(),1)
  await inboxPage.screenshot({path:'work/inbox-full.png'})
  for(const status of ['working','finished','failed']){
    const res=await fetch(origin+'/prompt/'+last.id,{method:'PATCH',headers:{'Content-Type':'application/json'},body:JSON.stringify({status})})
    assert.equal(res.status,200)
    const label=status[0].toUpperCase()+status.slice(1)
    await page.locator('.prompt-status').getByText(label).waitFor()
    await inboxPage.locator('section').getByText(label).waitFor()
    if(status==='finished')await page.locator('.prompt-status').screenshot({path:'work/prompt-widget.png'})
  }
  assert.deepEqual(errors,[])
  console.log('Passed inbox, live widget, history rollover, task states and dry-run profile save')
} finally {
  if(browser) await browser.close()
  if(app.exitCode===null)app.stdin.end()
  await exit
  await unlink(path)
  await unlink(path+'.bak').catch(e=>{if(e.code!=='ENOENT')throw e})
}
