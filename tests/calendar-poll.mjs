import assert from 'node:assert/strict'

export async function testCalendarPoll(ctx,link,display){
  const page=await ctx.newPage()
  page.setDefaultTimeout(5000)
  await page.clock.install()
  const errors=[]
  page.on('pageerror',e=>errors.push(e.message))
  await page.addInitScript(display=>{
    const original=window.fetch
    const widgets=[
      {kind:'calendar',id:'agenda',agenda:{range:'week',layout:'columns',max:20},frame:{x:10,y:100,width:700,height:400}},
      {kind:'tasks',id:'todo',taskLists:['demo'],frame:{x:740,y:100,width:400,height:400}},
    ]
    const frame={x:150,y:510,width:350,height:180}
    widgets.push({kind:'stocks',id:'prices',frame,stocks:{symbols:['AAPL'],view:'list',metric:'price'}},
      {kind:'stocks',id:'hidden',frame,hidden:true,stocks:{symbols:['MSFT']}},
      {kind:'system',id:'system',frame,monitor:{seconds:2,metrics:['cpu'],history:10,columns:1}},
      ...['mic','volume','battery','usage'].map(kind=>({kind,id:kind,frame,step:5})))
    // Hold one device read open so that two widgets share it. The last
    // subscriber leaving the board must release the pending request.
    widgets.push({kind:'volume',id:'second-volume',frame,step:5})
    window.volumePending=0
    const tabs=[{profile:'Calendar',display:{...display,hideMedia:false,widgets},slots:[]}]
    display.hideMedia=true
    const data={profile:'Other',display,slots:[],tabs,results:{},home:{enabled:false}}
    window.reads=Array(8).fill(0)
    window.streams=0
    window.tickers=[]
    const responses={system:{cpu:42},mic:{muted:true},volume:{volume:40},battery:[],usage:{open:true,limits:{}}}
    window.fetch=async (url,options)=>{
      if(url==='/api/events')return new Response(new ReadableStream({start(controller){
        controller.enqueue(new TextEncoder().encode('data: '+JSON.stringify({seq:0,kind:'snapshot',data})+'\n\n'))
      }}))
      if(url==='/api/media'){
        window.streams++
        options.signal.addEventListener('abort',()=>window.streams--)
        return new Response(new ReadableStream())
      }
      if(url==='/api/markets'){
        window.reads[2]++
        window.tickers.push(JSON.parse(options.body).symbols)
        return Response.json({quotes:[],next:Date.now()+60000})
      }
      const kind=url.split('/').pop()
      if(kind in responses){
        window.reads[3+Object.keys(responses).indexOf(kind)]++
        if(kind==='volume'){
          window.volumePending++
          return new Promise((resolve,reject)=>{
            options.signal.addEventListener('abort',()=>{
              window.volumePending--
              reject(new DOMException('Aborted','AbortError'))
            })
            window.completeVolume=()=>{
              window.volumePending--
              resolve(Response.json(responses[kind]))
            }
          })
        }
        return Response.json(responses[kind])
      }
      if(url==='/api/device/calendar'){window.reads[0]++;return Response.json([])}
      if(url==='/api/tasks/demo'){window.reads[1]++;return Response.json({title:'Work',tasks:[]})}
      return original(url,options)
    }
  },display)
  await page.goto(link,{waitUntil:'domcontentloaded'})
  const select=name=>page.getByRole('button',{name,exact:true}).evaluate(el=>el.click())
  const check=async (count,streams)=>{
    assert.deepEqual(await page.evaluate(()=>window.reads),Array(8).fill(count))
    assert.equal(await page.evaluate(()=>window.streams),streams)
    assert.deepEqual(await page.evaluate(()=>window.tickers),Array(count).fill(['AAPL']))
    assert.deepEqual(errors,[])
  }
  await select('Calendar')
  await page.locator('.agenda').waitFor()
  await select('Other')
  await page.clock.fastForward(310000)
  await check(0,0)
  await select('Calendar')
  await page.clock.fastForward(500)
  await check(1,1)
  assert.equal(await page.evaluate(()=>window.volumePending),1)
  await page.evaluate(()=>window.completeVolume())
  await page.clock.fastForward(301000)
  await check(2,1)
  const hide=value=>page.evaluate(hidden=>{
    Object.defineProperty(document,'hidden',{value:hidden,configurable:true})
    document.dispatchEvent(new Event('visibilitychange'))
  },value)
  await hide(true)
  assert.equal(await page.evaluate(()=>window.volumePending),0)
  await page.clock.fastForward(310000)
  await check(2,0)
  await hide(false)
  await page.clock.fastForward(500)
  await check(3,1)
  await select('Other')
  await page.clock.fastForward(310000)
  await check(3,0)
  assert.equal(await page.evaluate(()=>window.volumePending),0)
  await page.close()
  console.log('Passed duplicate device reads, widget quick switch, active polling, hidden page and inactive tab')
}
