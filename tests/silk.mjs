import assert from 'node:assert/strict'

// Interrupt the real clips while a simulated Spotify session is visible.
export async function testSilk(browser,link){
  const errors=[]
  const silk=await browser.newPage({userAgent:'Mozilla/5.0 (Linux; Android) Silk/130.0',hasTouch:true})
  silk.on('pageerror',e=>errors.push(e.message))
  await silk.addInitScript(()=>{
    const original=window.fetch
    window.fetch=(url,options)=>{
      if(url!=='/api/media')return original(url,options)
      return Promise.resolve(new Response(new ReadableStream({
        start(controller){
          window.spotify=playback=>{
            const data={open:true,available:true,title:'Test track',artist:'Test artist',playback}
            controller.enqueue(new TextEncoder().encode('data: '+JSON.stringify({kind:'media',data})+'\n\n'))
          }
        }
      })))
    }
  })
  await silk.goto(link)
  await silk.waitForFunction(()=>window.spotify,undefined,{timeout:5000})
  await silk.getByRole('button',{name:'Main',exact:true}).tap()
  const checkPlaying=()=>silk.waitForFunction(()=>['audio','video'].every(tag=>{
    const clip=document.querySelector(tag)
    return clip&&!clip.paused&&clip.currentTime>0&&!clip.error
  }),undefined,{timeout:6000})
  const pause=()=>silk.evaluate(()=>document.querySelectorAll('audio,video').forEach(el=>el.pause()))
  await checkPlaying()
  await pause()
  await silk.evaluate(()=>window.spotify('playing'))
  await silk.getByText('Test track').waitFor({timeout:3000})
  await checkPlaying()
  await pause()
  await checkPlaying()
  const src=await silk.locator('audio').evaluate(a=>{a.currentTime=a.duration-.1;return a.src})
  await silk.waitForFunction(old=>document.querySelector('audio').src!==old,src,{timeout:3000})
  await checkPlaying()
  await silk.close()
  console.log('Silk playback recovery passed')
  assert.deepEqual(errors,[])
}
