import { testGrid } from './grid.mjs'
import { testStudio } from './studio.mjs'
import { chromium } from '../web/node_modules/playwright/index.mjs'
import { spawn } from 'node:child_process'
import { createInterface } from 'node:readline'
import { once } from 'node:events'
import { fileURLToPath } from 'node:url'
import { mkdir, writeFile, readFile, unlink } from 'node:fs/promises'
import { createServer } from 'node:net'
import assert from 'node:assert/strict'

process.chdir(fileURLToPath(new URL('../', import.meta.url)))
await mkdir('work',{recursive:true})
await mkdir('reports',{recursive:true})
const port = createServer().listen(0,'127.0.0.1')
await once(port,'listening')
const config = JSON.parse(await readFile('config/deck.json','utf8'))
config.port = port.address().port
config.live = false
const path = 'work/layout-' + process.pid + '.local.json'
await writeFile(path, JSON.stringify(config), {flag:'wx'})
port.close()
await once(port,'close')
const app = spawn(process.env.MACRODECK_TEST_EXE||'outputs/MacroDeck.exe',['-config',path,'-open=false','-stdio'],{windowsHide:true,stdio:['pipe','pipe','inherit']})
const exit = once(app,'exit')
let browser
try {
  let link
  for await (const line of createInterface({input:app.stdout})) {
    if(line.startsWith('http:')) { link=line; break }
  }
  assert(link,'release server failed to start')
  browser=await chromium.launch()
  const ctx=await browser.newContext({hasTouch:true})
  const page=await ctx.newPage()
  const errors=[],rows=[]
  const urls=[]
  page.setDefaultTimeout(5000)
  page.on('pageerror',e=>errors.push(e.message))
  page.on('request',req=>urls.push(new URL(req.url()).pathname))
  await page.goto(link,{waitUntil:'domcontentloaded'})
  await page.waitForSelector('.pad')
  assert.equal(new URL(page.url()).hash,'')
  assert.deepEqual(await page.locator('header button').evaluateAll(nodes=>nodes.map(b=>b.ariaLabel||b.textContent.trim())),['Main','Home','Settings'])
  assert.equal(await page.locator('header :is(h1,.mode,.connection,.live-badge)').count(),0)
  assert.equal(await page.locator('.pad').count(),12)
  assert.equal(await page.locator('.empty').count(),4)
  for(const [width,height] of [[1340,800],[960,573],[1024,520],[800,480],[1920,1080]]){
    await page.setViewportSize({width,height})
    await page.waitForFunction(([w,h])=>Math.abs(document.querySelector('main').clientWidth-Math.min(w,h*67/40))<1,[width,height])
    const layout=await page.evaluate(()=>{
      const main=document.querySelector('main').getBoundingClientRect()
      const buttons=[...document.querySelectorAll('.board .pad, .board .empty')].map(b=>b.getBoundingClientRect())
      const clipped=[...document.querySelectorAll('main,.board,.clock,.media,.pad,.pad span,.song strong,.song span,header')]
        .filter(el=>el.clientWidth+1<el.scrollWidth||el.clientHeight+1<el.scrollHeight).map(el=>el.className)
      const rows=new Set(buttons.map(b=>b.top)).size,cols=new Set(buttons.map(b=>b.left)).size
      return {aspect:main.width/main.height, padW:buttons[0].width,padH:buttons[0].height, rows,cols,clipped,
        fits:main.top>=-.5&&main.left>=-.5&&main.bottom<=innerHeight+.5&&main.right<=innerWidth+.5}
    })
    await page.screenshot({path:'work/deck-'+width+'.png'})
    console.log(width,height,layout)
    assert(layout.fits&&Math.abs(layout.aspect-67/40)<.001)
    assert.equal(layout.cols,4);assert.equal(layout.rows,4)
    assert.equal(layout.clipped.length,0); assert(layout.padH>75)
    rows.push([width,height,layout.padW,layout.padH,layout.aspect,layout.rows,layout.cols,layout.clipped.length])
  }
  if(await page.getByText('No active session').count()){
    assert.equal(await page.locator('.transport button:disabled').count(),3)
  }
  const pad=page.locator('.pad').first()
  await pad.tap()
  await page.getByText('Dry run ✓').waitFor()
  await page.getByText('Dry run ✓').waitFor({state:'hidden'})
  const popup=page.waitForEvent('popup')
  await page.getByRole('button',{name:'Settings',exact:true}).click()
  const settings=await popup
  settings.setDefaultTimeout(5000)
  await settings.getByRole('button',{name:'Appearance'}).click()
  await settings.getByLabel('Ruler width').fill('220')
  await settings.getByText('Apply size').click()
  await page.locator('main.preview').waitFor()
  const box=await page.locator('main').boundingBox()
  assert(Math.abs(box.width-220*25.4*8.7/50*67/Math.hypot(67,40))<.1)
  await settings.getByText('Fit window').click()
  await page.locator('main.preview').waitFor({state:'hidden'})
  await settings.getByRole('button',{name:'Done',exact:true}).click()
  const before=urls.filter(x=>x==='/api/events').length
  await page.route('**/api/events',route=>route.abort('connectionreset'),{times:1})
  await page.reload({waitUntil:'domcontentloaded'})
  await page.waitForSelector('.pad')
  assert.equal(await page.locator('.feedback').count(),0)
  const attempts=urls.filter(x=>x==='/api/events').length
  assert.equal(attempts,before+2)
  await page.route('**/api/run/*',route=>route.fulfill({status:429,body:'busy'}),{times:1})
  await pad.tap()
  await page.getByText('Busy').waitFor()
  assert.equal(await page.locator('.pad.bad').count(),1)
  await page.waitForTimeout(1100)
  assert.equal(urls.filter(x=>x==='/api/events').length,attempts)
  assert.deepEqual(errors,[])

  // An isolated browser fixture exercises the UI without controlling Spotify.
  const media=await ctx.newPage()
  media.setDefaultTimeout(4000)
  await media.addInitScript(()=>{
    const original=window.fetch
    window.fetch=async (url,options)=>{
      if(url!=='/api/events') return original(url,options)
      const body=new ReadableStream({
        start(controller){
          const send=(seq,kind,data)=>controller.enqueue(new TextEncoder().encode('data: '+JSON.stringify({seq,kind,data})+'\n\n'))
          send(0,'snapshot',{profile:'Fixture',live:false,slots:Array(16).fill(null),results:{},media:{available:false}})
          let seq=0
          window.emitPlayback=playback=>send(++seq,'media',{available:true,playback,title:'Test track',artist:'Test artist'})
        }
      })
      return new Response(body,{headers:{'Content-Type':'text/event-stream'}})
    }
  })
  const controls=[]
  await media.route('**/api/run/*',route=>{
    controls.push(new URL(route.request().url()).pathname)
    return route.fulfill({status:202,json:{run:controls.length}})
  })
  await media.goto(link,{waitUntil:'domcontentloaded'})
  await media.getByText('No active session').waitFor()
  await media.evaluate(()=>window.emitPlayback('playing'))
  await media.getByText('Test track').waitFor()
  await media.getByText('Test artist').waitFor()
  for(const name of ['Previous track','Pause','Next track']){
    const completed=media.waitForResponse(r=>r.status()===202)
    await media.getByRole('button',{name,exact:true}).tap()
    await completed
  }
  await media.evaluate(()=>window.emitPlayback('paused'))
  await media.getByRole('button',{name:'Play',exact:true}).waitFor()
  assert.deepEqual(controls,['/api/run/media:previous','/api/run/media:toggle','/api/run/media:next'])
  await media.close()
  console.log('Passed isolated media metadata, state and control fixture')
  await testStudio(ctx,link,path)
  await testGrid(ctx,link,path)
  await writeFile('reports/viewports-v2.csv','width,height,pad_width,pad_height,ratio,rows,columns,clipped\n'+rows.map(a=>a.join(',')).join('\n')+'\n')
  console.log('Passed touch success and failure, SSE reset and reconnect, calibration, layout and idle stream checks in Chromium',browser.version())
} finally {
  if(browser) await browser.close()
  if(app.exitCode===null) app.stdin.end('stop\n')
  await unlink(path)
  await unlink(path+'.bak').catch(e=>{if(e.code!=='ENOENT')throw e})
  assert.equal((await exit)[0],0)
}
