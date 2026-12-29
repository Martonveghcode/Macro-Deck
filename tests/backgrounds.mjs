import {chromium} from '../web/node_modules/playwright/index.mjs'
import {spawn} from 'node:child_process'
import {once} from 'node:events'
import {createInterface} from 'node:readline'
import {mkdir,mkdtemp,readFile,writeFile,unlink,rmdir} from 'node:fs/promises'
import {resolve,join} from 'node:path'
import {createServer} from 'node:net'
import assert from 'node:assert/strict'

// Use a private, dry-run profile for each launch. The second launch also
// exercises real file reads without opening Windows dialogs during tests.
await mkdir('work',{recursive:true})
const dir=await mkdtemp(resolve('work/background-'))
const profile=join(dir,'deck.local.json')
const files=['a.png','b.png','deck.local.json','deck.local.json.bak']
const errors=[],actions=[]
const browser=await chromium.launch({args:['--enable-unsafe-swiftshader']})
const button=(p,name)=>p.getByRole('button',{name,exact:true})
async function run(deck,check,contextOptions={}){
  const port=createServer().listen(0,'127.0.0.1')
  await once(port,'listening')
  deck.port=port.address().port
  deck.live=false
  await writeFile(profile,JSON.stringify(deck))
  port.close()
  await once(port,'close')
  const app=spawn(process.env.MACRODECK_TEST_EXE||'outputs/MacroDeck.exe',['-config',profile,'-tray=false','-open=false'],{windowsHide:true,stdio:['pipe','pipe','inherit'],env:{...process.env,LOCALAPPDATA:dir,MACRODECK_HA_TOKEN:''}})
  const exit=once(app,'exit')
  const ctx=await browser.newContext({hasTouch:true,viewport:{width:720,height:440},...contextOptions})
  await ctx.addInitScript(()=>{
    // Observe real renderer work, without depending on the CSS representation.
    const proto=CanvasRenderingContext2D.prototype, draw=proto.drawImage, clear=proto.fillRect
    proto.fillRect=function(...args){
      if(this.canvas.classList.contains('tracks'))this.canvas.stamps=0
      return clear.apply(this,args)
    }
    proto.drawImage=function(...args){
      if(this.canvas.classList.contains('tracks')){
        this.canvas.stamps++
        this.canvas.draws=(this.canvas.draws||0)+1
      }
      return draw.apply(this,args)
    }
    const gl=WebGL2RenderingContext.prototype, triangles=gl.drawArrays
    gl.drawArrays=function(...args){
      this.canvas.draws=(this.canvas.draws||0)+1
      return triangles.apply(this,args)
    }
  })
  ctx.setDefaultTimeout(12000)
  ctx.on('page',p=>p.on('pageerror',e=>errors.push(e.message)))
  ctx.on('request',r=>{if(r.url().includes('/api/run/'))actions.push(r.url())})
  try{
    let link
    for await(const line of createInterface({input:app.stdout}))if(line.startsWith('http:')){link=line;break}
    assert(link,'release server failed to start')
    const page=await ctx.newPage()
    await page.goto(link,{waitUntil:'domcontentloaded'})
    await page.locator('.pad').first().waitFor()
    const popup=page.waitForEvent('popup')
    await button(page,'Settings').click()
    const studio=await popup
    await studio.setViewportSize({width:870,height:850})
    const click=name=>button(studio,name).click()
    await click('Background')
    await check(page,studio,click)
    assert.deepEqual(errors,[])
    assert.deepEqual(actions,[])
  }finally{
    await ctx.close()
    if(app.exitCode===null)app.stdin.end()
    assert.equal((await exit)[0],0)
  }
}
async function slide(studio,name,n){
  await studio.getByRole('slider',{name,exact:true}).evaluate((el,n)=>{
    el.value=String(n)
    el.dispatchEvent(new Event('input',{bubbles:true}))
  },n)
}
async function save(s,click){
  const answer=s.waitForResponse(r=>r.url().endsWith('/api/settings')&&r.request().method()==='PUT')
  await click('Save changes')
  const result=await answer
  assert.equal(result.status(),200,await result.text())
  await click('Done')
}
async function canvasReady(p,kind,count=1){
  await p.locator('[data-effect="'+kind+'"]').first().scrollIntoViewIfNeeded()
  await p.waitForFunction(([kind,count])=>{
    const nodes=[...document.querySelectorAll('[data-effect="'+kind+'"] canvas')]
    return nodes.length===count&&nodes.every(c=>c.draws>0&&c.width>0&&c.height>0&&
      Math.abs(c.width/c.height-c.clientWidth/c.clientHeight)<0.04&&c.getContext('webgl2')?.getError()===0)
  },[kind,count])
}
async function checkNoise(p,percent){
  await p.waitForFunction(percent=>{
    const canvas=document.querySelector('[data-effect="heat"] canvas')
    if(!canvas?.draws)return false
    const gl=canvas.getContext('webgl2')
    const program=gl.getParameter(gl.CURRENT_PROGRAM)
    if(!program)return false
    const grain=gl.getUniform(program,gl.getUniformLocation(program,'uGrain'))
    const expected=percent/100*Math.min(1,Math.sqrt(canvas.width/896))
    return Math.abs(grain-expected)<1e-6
  },percent)
}
async function checkHeatMotion(p,direction){
  const heat=p.locator('[data-effect="heat"] canvas')
  const time=()=>heat.evaluate(c=>{
    const gl=c.getContext('webgl2'),program=gl.getParameter(gl.CURRENT_PROGRAM)
    return gl.getUniform(program,gl.getUniformLocation(program,'uTime'))
  })
  await p.waitForTimeout(100)
  const initial=await time()
  await p.waitForTimeout(250)
  assert.equal(Math.sign(await time()-initial),direction)
}
try{
  const fresh=JSON.parse(await readFile('config/deck.json','utf8'))
  fresh.home={enabled:false,presets:[{name:'One'},{name:'Two'},{name:'Three'}],hidden:[],order:[]}
  await run(fresh,async(page,s,click)=>{
    assert.equal(await page.locator('.backdrop').count(),0)
    await click('Circles')
    await page.waitForFunction(()=>document.querySelector('.discs')?.getAnimations()[0]?.playState==='paused')
    await checkRingScale(page,80)
    await slide(s,'Circle size',96)
    await page.waitForFunction(()=>getComputedStyle(document.querySelector('.discs')).backgroundSize.includes('96px'))
    await click('Digital rain')
    await slide(s,'Speed',2)
    await page.waitForFunction(()=>document.querySelector('.rain canvas')?.draws>400)
    await slide(s,'Speed',0)
    await page.waitForTimeout(200)
    const paused=await page.locator('.tracks').evaluate(c=>c.draws)
    await page.waitForTimeout(200)
    assert.equal(await page.locator('.tracks').evaluate(c=>c.draws),paused)
    await slide(s,'Speed',2)
    await page.waitForFunction(n=>document.querySelector('.tracks')?.draws>n,paused)
    await click('Embers')
    await page.locator('.embers .screen').waitFor()
    await click('Shooting stars')
    await slide(s,'Star density',4)
    await s.getByLabel('Stars',{exact:true}).fill('#123456')
    await page.waitForFunction(()=>{
      const c=document.querySelector('.stars canvas')
      if(!c||!c.stamps||c.stamps>55)return false
      const data=c.getContext('2d').getImageData(0,0,c.width,c.height).data
      for(let i=0;i<data.length;i+=4){
        if(data[i]===18&&data[i+1]===52&&data[i+2]===86)return true
      }
      return false
    })
    for(const [name,kind] of [['ASCII gradient','ascii'],['Heatwave','heat'],['Liquid Ether','liquid']]){
      await click(name)
      if(kind!=='ascii')await s.getByLabel('Animate only on press').check()
      await canvasReady(page,kind)
      await canvasReady(s,kind)
      if(kind==='heat'){
        await checkNoise(page,25)
        await checkNoise(s,8)
        await slide(s,'Echo noise',0)
        await checkNoise(s,0)
        await checkNoise(page,25)
        await slide(s,'PC noise',0)
        await checkNoise(page,0)
        await slide(s,'PC noise',13)
        await checkNoise(page,13)
        await checkNoise(s,0)
        const separate=s.getByLabel('Separate Echo speed')
        await slide(s,'Animation speed',-2)
        await separate.check()
        assert.equal(await s.getByLabel('Echo speed',{exact:true}).inputValue(),'-2')
        await slide(s,'Echo speed',0)
        await s.locator('.sample').tap()
        await checkHeatMotion(s,0)
        await s.screenshot({path:'work/heat-noise-settings.png'})
      }
      await page.locator('.pad').first().tap()
      await page.getByText('Dry run ✓').waitFor()
      if(kind==='heat'){
        await checkHeatMotion(page,-1)
        const ripple=s.getByLabel('Ripple on press')
        await ripple.uncheck()
        await page.locator('.pad').first().tap()
        await checkHeatMotion(page,-1)
        const pulse=await page.locator('[data-effect="heat"] canvas').evaluate(c=>{
          const gl=c.getContext('webgl2'),prog=gl.getParameter(gl.CURRENT_PROGRAM)
          return gl.getUniform(prog,gl.getUniformLocation(prog,'uWaves[0]'))[1]
        })
        assert.equal(pulse,0)
      }
      assert.equal(await s.locator('.sample span').count(),0)
      await page.getByText('Dry run ✓').waitFor({state:'hidden'})
    }
    await click('Shooting stars')
    await s.getByLabel('Pixel Snow').check()
    await click('Behind')
    await canvasReady(page,'snow')
    assert.equal(await page.locator('.snow-front').count(),0)
    await click('In front')
    await page.locator('.snow-front canvas').waitFor()
    assert.equal(await page.locator('.backdrop [data-effect="snow"]').count(),0)
    await click('Both')
    await slide(s,'In front',35)
    await canvasReady(page,'snow',2)
    await page.locator('.pad').first().tap()
    await page.getByText('Dry run ✓').waitFor()
    await save(s,click)
    await page.screenshot({path:join(dir,'a.png')})
    await page.screenshot({path:join(dir,'b.png'),clip:{x:0,y:0,width:300,height:200}})
  })
  async function checkRingScale(p,size){
    await p.waitForFunction(size=>{
      const el=document.querySelector('.discs')
      if(!el)return false
      const step=parseFloat(getComputedStyle(el).backgroundSize)
      const scale=el.getBoundingClientRect().width/el.offsetWidth
      const periods=el.closest('main').getBoundingClientRect().width/(step*scale)
      return Math.abs(periods-896/size)<0.02
    },size)
  }
  const deck=JSON.parse(await readFile(profile,'utf8'))
  const w=deck.display.wallpaper
  assert.deepEqual([w.heat.noise,w.heat.echoNoise],[13,0])
  assert.deepEqual([w.heat.speed,w.heat.echoSpeed],[-2,0])
  assert.equal(w.heat.clickWave,false)
  assert.deepEqual([w.mode,w.rain.speed,w.stars.count,w.stars.colors[2],w.snow.foreground,w.heat.pressOnly,w.liquid.pressOnly],
    ['stars',2,4,'#123456',35,true,true])
  w.folder={id:'folder_test_source_001',path:dir}
  w.image={id:'image_test_source_001',path:join(dir,'a.png')}
  await run(deck,async(page,s,click)=>{
    await canvasReady(page,'snow',2)
    assert.equal(await s.getByRole('slider',{name:'In front',exact:true}).inputValue(),'35')
    await s.getByLabel('Pixel Snow').uncheck()
    await click('Image')
    const checkImage=width=>page.waitForFunction(width=>document.querySelector('.backdrop img')?.naturalWidth===width,width)
    await checkImage(720)
    await click('Slideshow')
    const interval=s.getByLabel('Change every (seconds)')
    await interval.fill('1')
    await interval.blur()
    await checkImage(300)
    await checkImage(720)
    const hide=value=>page.evaluate(hidden=>{
      Object.defineProperty(document,'hidden',{value:hidden,configurable:true})
      document.dispatchEvent(new Event('visibilitychange'))
    },value)
    let reads=0
    page.on('request',req=>{if(req.url().includes('/api/background/'))reads++})
    await hide(true)
    await page.waitForTimeout(2200)
    assert.equal(reads,0,'hidden slideshow kept fetching')
    await hide(false)
    await checkImage(300)
    assert.equal(reads,1,'slideshow did not resume cleanly')
    await save(s,click)
    await page.reload({waitUntil:'domcontentloaded'})
    await checkImage(720)
    await checkImage(300)
  })
  // Exercise the display budgets on the packaged frontend without binding
  // a LAN address. Chromium supplies the browser, not a physical Echo GPU.
  w.snow.enabled=false
  w.mode='rings'
  w.rings.size=80
  await run(deck,async(page,s,click)=>{
    for(const [width,height] of [[896,560],[1280,800],[1920,1200]]){
      await page.setViewportSize({width,height})
      await page.waitForFunction(width=>document.querySelector('main')?.clientWidth===width,width)
      await checkRingScale(page,80)
    }
    await click('Shooting stars')
    await page.waitForFunction(()=>document.querySelector('.stars canvas')?.draws>100)
    assert((await page.locator('.stars canvas').evaluate(c=>c.width))<=896)
    await s.getByLabel('Pixel Snow').check()
    await canvasReady(page,'snow',2)
    assert.deepEqual(await page.locator('[data-effect="snow"] canvas').evaluateAll(cs=>cs.map(c=>c.width)),[299,299])
    await s.getByLabel('Pixel Snow').uncheck()
    for(const [name,kind,max] of [['Heatwave','heat',448],['Liquid Ether','liquid',512],['ASCII gradient','ascii',896]]){
      await click(name)
      if(kind==='heat'){
        assert.equal(await s.getByLabel('Ripple on press').isChecked(),false)
        await s.getByLabel('Ripple on press').check()
      }
      if(kind!=='ascii')await s.getByLabel('Animate only on press').uncheck()
      await canvasReady(page,kind)
      const canvas=page.locator('[data-effect="'+kind+'"] canvas')
      assert(await canvas.evaluate((el,max)=>el.width<=max,max))
      if(kind==='heat'){
        await checkNoise(page,0)
        await checkHeatMotion(page,0)
        await slide(s,'Echo speed',1.5)
        await checkHeatMotion(page,1)
        await s.getByLabel('Separate Echo speed').uncheck()
        await checkHeatMotion(page,-1)
        await slide(s,'Animation speed',0)
        await checkHeatMotion(page,0)
        await slide(s,'PC noise',87)
        await checkNoise(page,0)
        await slide(s,'Echo noise',16)
        await checkNoise(page,16)
        await click('Reset effect')
        await checkNoise(page,8)
        await checkHeatMotion(page,1)
      }
      await page.locator('.backdrop').evaluate(el=>el.style.transform='translateY(200vh)')
      await page.waitForTimeout(200)
      const paused=await canvas.evaluate(c=>c.draws)
      await page.waitForTimeout(150)
      assert.equal(await canvas.evaluate(c=>c.draws),paused)
      await page.locator('.backdrop').evaluate(el=>el.style.transform='')
      await page.waitForFunction(n=>document.querySelector('.backdrop canvas')?.draws>n,paused)
    }
    await slide(s,'Dim background',100)
    await page.locator('.backdrop canvas').waitFor({state:'detached'})
  },{userAgent:'Mozilla/5.0 (Linux; Android) Silk/130.0',deviceScaleFactor:1.25})
  console.log('Passed background effects, independent PC and Echo grain, preview taps, snow placement, saved settings, folder cycling, display scaling, render limits and offscreen pause')
}finally{
  await browser.close()
  for(const name of files)await unlink(join(dir,name)).catch(e=>{if(e.code!=='ENOENT')throw e})
  await rmdir(dir)
}
