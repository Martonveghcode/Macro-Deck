import { testSilk } from './silk.mjs'
import { testWidgetUpdates } from './widget-updates.mjs'
import { testCalendarPoll } from './calendar-poll.mjs'
import { testWidgets } from './widgets.mjs'
import { testGrid } from './grid.mjs'
import { testTabs } from './tabs.mjs'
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
const app = spawn(process.env.MACRODECK_TEST_EXE||'outputs/MacroDeck.exe',['-config',path,'-open=false','-tray=false'],{windowsHide:true,stdio:['pipe','pipe','inherit'],env:{...process.env,LOCALAPPDATA:fileURLToPath(new URL('../work/test-profile/',import.meta.url)),MACRODECK_HA_TOKEN:''}})
const exit = once(app,'exit')
let browser
try {
  let link
  for await (const line of createInterface({input:app.stdout})) {
    if(line.startsWith('http:')) { link=line; break }
  }
  assert(link,'release server failed to start')
  browser=await chromium.launch()
  await testSilk(browser,link)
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
  assert.deepEqual(await page.locator('.floating-controls button').evaluateAll(nodes=>nodes.map(b=>b.ariaLabel||b.textContent.trim())),['Main','Home','Settings'])
  assert.equal(await page.locator('main > header').count(),0)
  assert.equal(await page.locator('.floating-controls').evaluate(el=>getComputedStyle(el).backgroundColor),'rgba(0, 0, 0, 0)')
  assert.equal(await page.locator('.pad').count(),12)
  assert.equal(await page.locator('.empty').count(),4)
  for(const [width,height] of [[1340,800],[960,573],[1024,520],[800,480],[1920,1080]]){
    await page.setViewportSize({width,height})
    await page.waitForFunction(([w,h])=>Math.abs(document.querySelector('main').clientWidth-w)<1,[width,height])
    const layout=await page.evaluate(()=>{
      const main=document.querySelector('main').getBoundingClientRect()
      const buttons=[...document.querySelectorAll('.board .pad, .board .empty')].map(b=>b.getBoundingClientRect())
      const clipped=[...document.querySelectorAll('main,.board,.clock,.media,.pad,.pad span,.song strong,.song span,.floating-controls')]
        .filter(el=>el.clientWidth+1<el.scrollWidth||el.clientHeight+1<el.scrollHeight).map(el=>[el.tagName,el.className,el.clientWidth,el.scrollWidth,el.clientHeight,el.scrollHeight])
      const rows=new Set(buttons.map(b=>b.top)).size,cols=new Set(buttons.map(b=>b.left)).size
      return {aspect:main.width/main.height, padW:buttons[0].width,padH:buttons[0].height, rows,cols,clipped,
        fits:main.top>=-.5&&main.left>=-.5&&main.bottom<=innerHeight+.5&&main.right<=innerWidth+.5}
    })
    await page.screenshot({path:'work/deck-'+width+'.png'})
    console.log(width,height,layout)
    assert(layout.fits&&Math.abs(layout.aspect-width/height)<.001)
    assert.equal(layout.cols,4);assert.equal(layout.rows,4)
    assert.equal(layout.clipped.length,0); assert(layout.padH>75)
    rows.push([width,height,layout.padW,layout.padH,layout.aspect,layout.rows,layout.cols,layout.clipped.length])
  }
  assert.equal(await page.getByText('No active session').count(),0)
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
  const preset=settings.getByRole('combobox',{name:'Display preset'})
  await preset.selectOption({label:'Echo Show 11'})
  await settings.getByText('Apply size').click()
  await page.waitForFunction(()=>localStorage.getItem('deck.rulerDevice')==='echo11')
  const echo=await page.locator('main').boundingBox()
  assert(Math.abs(echo.width/echo.height-1.6)<.001)
  assert(Math.abs(Math.hypot(echo.width,echo.height)*50/220-10.95*25.4)<.05)
  await settings.getByRole('button',{name:'General',exact:true}).click()
  await settings.getByRole('button',{name:'Appearance',exact:true}).click()
  assert.equal(await preset.inputValue(),'echo11')
  assert.equal(await settings.getByLabel('Ruler width').inputValue(),'220')
  await page.setViewportSize({width:800,height:480})
  await page.getByText(/Scaled to fit/).waitFor()
  const scaled=await page.locator('main').boundingBox()
  assert(Math.abs(scaled.width-768)<.1&&Math.abs(scaled.height-480)<.1)
  await settings.getByRole('button',{name:'16:9 preview'}).click()
  await page.waitForFunction(()=>{const r=document.querySelector('main').getBoundingClientRect();return Math.abs(r.width/r.height-16/9)<.001})
  assert.equal(await page.getByText(/Scaled to fit/).count(),0)
  await settings.getByText('Fit window').click()
  await page.locator('main.preview').waitFor({state:'hidden'})
  assert(Math.abs((await page.locator('main').boundingBox()).width-800)<.1)
  await page.setViewportSize({width:1920,height:1080})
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
  const testDisplay=await page.evaluate(async()=>{const r=await fetch('/api/settings',{headers:{Authorization:'Bearer '+sessionStorage.getItem('deck.key')}});return (await r.json()).deck.display})
  await testCalendarPoll(ctx,link,testDisplay)
  await media.addInitScript(display=>{
    const original=window.fetch
    window.fetch=async (url,options)=>{
      if(url==='/api/media')return new Response(new ReadableStream())
      if(url!=='/api/events') return original(url,options)
      const body=new ReadableStream({
        start(controller){
          const send=(seq,kind,data)=>controller.enqueue(new TextEncoder().encode('data: '+JSON.stringify({seq,kind,data})+'\n\n'))
          const devices=['Desk lamp','Desk lights','Closet lights'].map((name,i)=>({
            id:'light.mock_'+i,name,state:i===1?'on':'off',brightness:i===1?150:0,dimmable:i!==2,color:!i
          }))
          display.mediaFallback='brief'
          display.widgets=[{kind:'news',hideSources:true,id:'brief',frame:{x:960,y:410,width:300,height:180},topic:'Astronomy'},
            {kind:'tasks',id:'todo',taskLists:['demo'],frame:{x:420,y:510,width:315,height:175}},
            {kind:'output',id:'answer',parts:{label:{hidden:true}},frame:{x:50,y:185,width:540,height:340}},
            {kind:'news',id:'prompt',title:'Weather',topic:'Detailed forecast',output:'answer',frame:{x:50,y:535,width:200,height:65}}]
          send(0,'snapshot',{display,profile:'Fixture',live:true,slots:[{label:'Example',id:'example',icon:'app'},...Array(15).fill(null)],results:{},media:{open:false,available:false},
            home:{enabled:true,hidden:[],order:[],presets:[]},connection:{status:'connected',devices}})
          let seq=0
          send(++seq,'media',{open:false,available:false})
          const sample=document.createElement('canvas').toDataURL()
          window.emitPlayback=(playback,artwork=sample)=>send(++seq,'media',{open:playback!=='closed',available:true,playback,title:'Test track',artist:'Test artist',artwork})
          const updateSpotify=parts=>{display.tiles.at(-1).parts=parts;send(++seq,'snapshot',{display,profile:'Fixture',live:true,slots:[{label:'Example',id:'example',icon:'app'},...Array(15).fill(null)],results:{},home:{enabled:true,hidden:[],order:[],presets:[]},connection:{status:'connected',devices}})}
          window.hideSpotifyText=()=>updateSpotify({title:{hidden:true},artist:{hidden:true},previous:{hidden:true},play:{hidden:true},next:{hidden:true}})
          window.showSpotifyControls=()=>updateSpotify({})
          window.emitResult=(id,status)=>send(++seq,'result',{run:1,id,status})
        }
      })
      return new Response(body,{headers:{'Content-Type':'text/event-stream'}})
    }
  },testDisplay)
  let taskWrites=0,capacity=0
  await media.route('**/api/tasks/demo',route=>route.fulfill({json:{title:'Work',tasks:[{id:'one',title:'Review slides'}]}}))
  await media.route('**/api/tasks/demo/one',route=>{
    assert.equal(route.request().method(),'POST')
    return ++taskWrites===1?route.fulfill({status:502,body:'Retry task'}):route.fulfill({status:204})
  })
  media.on('request',req=>{if(req.url().endsWith('/api/news/0/prompt'))capacity=+req.headers()['x-news-words']})
  await media.route('**/api/news/0/prompt',route=>route.fulfill({json:{headline:'Forecast',summary:'## Today\n\n- **Snow**\n- [Details](https://example.org)\n\n<img src=x onerror=alert(1)> [Unsafe](javascript:alert(1))',source:'https://example.org'}}))
  let searches=0
  await media.route('**/api/news/0/brief',route=>{
    searches++
    assert.equal(route.request().postData(),null)
    return route.fulfill({json:{headline:'Sample update',summary:'A test brief. [AP](https://example.org/article) https://example.org',source:''}})
  })
  const controls=[]
  await media.route('**/api/run/*',route=>{
    controls.push(new URL(route.request().url()).pathname)
    return route.fulfill({status:202,json:{run:controls.length}})
  })
  await media.goto(link,{waitUntil:'domcontentloaded'})
  await media.locator('.clock').waitFor()
  assert.equal(await media.locator('.media').count(),0)
  await media.evaluate(()=>window.emitResult('example','success'))
  await media.locator('.pad.feedback svg').waitFor()
  assert.equal(await media.locator('.pad.feedback').innerText(),'')
  assert.equal(searches,0)
  const task=media.getByRole('button',{name:'Complete Review slides'})
  await task.tap()
  await media.getByText('Retry task').waitFor()
  await task.tap()
  await media.getByText('All caught up').waitFor()
  assert.equal(taskWrites,2)
  await media.getByRole('button',{name:'Search news for Weather'}).tap()
  await media.locator('.answer li strong').getByText('Snow').waitFor()
  assert.equal(await media.locator('.answer img,.answer a[href^="javascript:"]').count(),0)
  assert.equal(await media.locator('.answer a').count(),1)
  assert(capacity>20&&capacity<200)
  const output=media.locator('[aria-label="News output"]')
  const outputBox=await output.boundingBox()
  const stamp=await output.locator('footer time').boundingBox()
  const headline=await output.locator(':scope > strong').boundingBox()
  assert(headline.y-outputBox.y<18)
  assert(outputBox.x+outputBox.width-stamp.x-stamp.width<18&&outputBox.y+outputBox.height-stamp.y-stamp.height<18)
  await media.getByRole('button',{name:'Search news for Astronomy'}).tap()
  await media.getByText('Sample update').waitFor()
  assert.equal(searches,1)
  const hiddenLinks=media.locator('[aria-label="News"]:has-text("Sample update")')
  assert.equal(await hiddenLinks.locator('a').count(),0)
  assert(!/example.org|AP/.test(await hiddenLinks.innerText()))
  const replacement=await media.locator('.widget-frame:has([aria-label="Search news for Astronomy"])').boundingBox()
  await media.evaluate(()=>window.emitPlayback('playing'))
  await media.getByText('Test track').waitFor()
  await media.locator('.media img').evaluate(img=>img.decode())
  assert.equal(await media.locator('[aria-label="Search news for Astronomy"]').count(),0)
  const spotifyBox=await media.locator('.widget-frame:has(.media)').boundingBox()
  assert.notEqual(spotifyBox.width,replacement.width)
  assert.notEqual(spotifyBox.height,replacement.height)
  await media.getByText('Test artist').waitFor()
  await media.evaluate(()=>{window.hideSpotifyText();window.emitPlayback('playing','')})
  await media.getByText('Test track').waitFor({state:'visible'})
  await media.evaluate(()=>window.emitPlayback('playing'))
  await media.locator('.media img').waitFor()
  // Restore visible controls for the transport checks.
  await media.evaluate(()=>{window.showSpotifyControls()})
  for(const name of ['Previous track','Pause','Next track']){
    const completed=media.waitForResponse(r=>r.status()===202)
    await media.getByRole('button',{name,exact:true}).tap()
    await completed
  }
  await media.evaluate(()=>window.emitPlayback('paused'))
  await media.getByRole('button',{name:'Play',exact:true}).waitFor()
  assert.deepEqual(controls,['/api/run/media:previous','/api/run/media:toggle','/api/run/media:next'])
  await media.evaluate(()=>window.emitPlayback('closed'))
  await media.getByText('Sample update').waitFor()
  assert.equal(await media.locator('.media').count(),0)
  assert.equal(searches,1)
  const lights=[]
  await media.route('**/api/home/action',route=>{
    lights.push(route.request().postDataJSON().command)
    return route.fulfill({status:202,json:{run:1}})
  })
  await media.getByRole('button',{name:'Home',exact:true}).tap()
  await media.locator('.light-power').first().waitFor()
  assert.equal(await media.locator('button.power,.toggle').count(),0)
  assert.equal(await media.locator('.light-power').count(),3)
  assert.equal(await media.locator('.range input[type=range]').count(),2)
  await media.screenshot({path:'work/light-controls.png'})
  for(const [i,name] of ['Desk lamp','Desk lights','Closet lights'].entries()){
    const power=media.getByRole('button',{name:'Toggle '+name,exact:true})
    assert.equal((await power.textContent()).trim(),i===1?'On':'Off')
    const row=power.locator('..')
    await row.locator('strong').tap()
    assert.equal(lights.length,i)
    await power.hover()
    assert.equal(await row.evaluate(el=>getComputedStyle(el).backgroundColor),'rgba(0, 0, 0, 0)')
    const response=media.waitForResponse(r=>r.url().endsWith('/api/home/action'))
    await power.tap()
    assert.equal(await power.getAttribute('aria-pressed'),String(i!==1))
    await response
    assert.equal(lights[i],'light.mock_'+i+'/toggle')
    for(const state of ['running','success']){
      await media.evaluate(([i,state])=>window.emitResult('home:light.mock_'+i,state),[i,state])
      assert.equal(await media.getByText(/Working|Done/).count(),0)
    }
    await media.evaluate(i=>window.emitResult('home:light.mock_'+i,'failed'),i)
    await row.locator('..').getByText('Failed').waitFor()
    assert.equal(await power.getAttribute('aria-pressed'),String(i===1))
  }
  await media.close()
  console.log('Passed isolated media controls and individual light buttons')
  await testWidgetUpdates(ctx,link)
  await testStudio(ctx,link,path)
  await testGrid(ctx,link,path)
  await testTabs(ctx,link,path)
  await testWidgets(ctx,link,path)
  await writeFile('reports/viewports-v2.csv','width,height,pad_width,pad_height,ratio,rows,columns,clipped\n'+rows.map(a=>a.join(',')).join('\n')+'\n')
  console.log('Passed touch success and failure, SSE reset and reconnect, calibration, layout and idle stream checks in Chromium',browser.version())
} finally {
  if(browser) await browser.close()
  if(app.exitCode===null) app.stdin.end()
  await unlink(path)
  await unlink(path+'.bak').catch(e=>{if(e.code!=='ENOENT')throw e})
  assert.equal((await exit)[0],0)
}
