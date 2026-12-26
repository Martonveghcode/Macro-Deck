// The reference desktop deck is 896 CSS pixels across (11.2 tiles at size 80).
// Screen pixels and GPU resolution change independently of this coordinate space.
export const sceneWidth = 896
export const display = location.hostname !== '127.0.0.1' || /Silk\//i.test(navigator.userAgent)

export function scene(host:HTMLElement) {
  const rect=host.getBoundingClientRect()
  const scale=sceneWidth/Math.max(1,rect.width)
  return {width:sceneWidth,height:Math.max(1,Math.round(rect.height*scale)),scale}
}

export function surface(canvas:HTMLCanvasElement,width:number,height:number) {
  if(canvas.width!==width)canvas.width=width
  if(canvas.height!==height)canvas.height=height
}

export function fitCanvas(host:HTMLElement,canvas:HTMLCanvasElement,limit:number) {
  const view=scene(host)
  const width=Math.max(1,Math.round(Math.min(limit,host.clientWidth*Math.min(devicePixelRatio||1,2))))
  surface(canvas,width,Math.max(1,Math.round(view.height*width/view.width)))
  return {...view,ratio:width/view.width}
}

// Keep input and simulation in scene units even with a reduced back buffer.
export function pointerAt(host:HTMLElement,event:PointerEvent) {
  const rect=host.getBoundingClientRect()
  const scale=sceneWidth/Math.max(1,rect.width)
  const x=event.clientX-rect.left,y=event.clientY-rect.top
  return {x:x*scale,y:y*scale,inside:x>=0 && y>=0 && x<=rect.width && y<=rect.height}
}

// The callback returns false when an effect has settled. A tap, settings change,
// resize or return to the page wakes it without advancing through hidden time.
export function animate(host:HTMLElement, resize:(quality:number)=>void,
                        draw:(now:number,dt:number)=>boolean, adaptive=true) {
  const interval=1000/(display?30:60)
  let visible=false, dirty=true, disposed=false
  let raf=0,last=0,due=0,quality=1,frames=0,elapsed=0
  function wake(){
    if(!raf && visible && !document.hidden && !disposed)raf=requestAnimationFrame(frame)
  }
  function invalidate(){
    dirty=true
    wake()
  }
  function frame(now:number){
    raf=0
    if(!visible || document.hidden || disposed)return
    if(!dirty && now+1<due){wake();return}
    const gap=last?now-last:interval
    last=now
    due=due && Math.abs(now-due)<interval/2?due+interval:now+interval
    // Measure rendered frames, excluding long browser interruptions. Reduce
    // detail only after sustained misses, never resize a simulation every frame.
    if(display && adaptive && quality>0.65){
      elapsed+=gap
      if(++frames===24){
        if(elapsed>frames*43){
          quality=quality===1?0.8:0.65
          dirty=true
        }
        elapsed=frames=0
      }
    }
    if(dirty){dirty=false;resize(quality)}
    if(draw(now,Math.max(0.001,Math.min(0.1,gap/1000))))wake()
    else last=due=0
  }
  function visibility(){
    cancelAnimationFrame(raf)
    raf=last=due=frames=elapsed=0
    wake()
  }
  const intersection=new IntersectionObserver(entries=>{
    visible=entries[entries.length-1].isIntersecting
    visibility()
  })
  const observer=new ResizeObserver(invalidate)
  intersection.observe(host)
  observer.observe(host)
  document.addEventListener('visibilitychange',visibility)
  return {wake,invalidate,destroy(){
    disposed=true
    cancelAnimationFrame(raf)
    observer.disconnect()
    intersection.disconnect()
    document.removeEventListener('visibilitychange',visibility)
  }}
}
