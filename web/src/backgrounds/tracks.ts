import type {Pattern} from './options'
import {animate,display,fitCanvas,sceneWidth} from './render'

type Kind='rain'|'embers'|'stars'
// Each repeating track has a height, a starting offset and an ending offset.
const tracks=[
  [235,220,6800],[252,24,13632],[150,16,5416],[253,224,17175],
  [204,19,5119],[134,120,8428],[179,31,9876],[299,235,13391],
  [215,121,14741],[281,224,18770],[158,26,5082],[210,75,6375]
]
const spectrum=[
  ['#ff8c11','#ff7700','#ff9009'],['#9c0e89','#1729ce','#f76612'],['#f97910','#ff8012','#ff740a'],
  ['#f98911','#f86b0e','#fc810e'],['#ea7312','#ff8b06','#ff8009'],['#f98509','#fb7d0f','#ff920d'],
  ['#f98911','#fd7a06','#ea8407'],['#ff7300','#ff8800','#ff7b00'],['#ff9100','#ff8400','#ff8800'],
  ['#ffaa00','#ff7300','#ff7700'],['#ff7b00','#ff8400','#ff9500'],['#ff7b00','#ffa200','#ff8800']
]

// Bake both half-trails and the head together. The original gradients repeated
// every 300 units horizontally, with their two edges three units apart.
function sprite(kind:Kind,colors:string[]){
  const [a,b,c]=colors
  const blur=kind==='stars'?0:kind==='rain'?16:48
  const half=6+3*blur,top=102+3*blur,height=108+6*blur
  const image=document.createElement('canvas')
  const scale=blur?1:2
  image.width=2*half*scale
  image.height=height*scale
  const ctx=image.getContext('2d')!
  ctx.scale(scale,scale)
  ctx.translate(half,top)
  function spot(x:number,w:number,h:number,color:string,head=false){
    ctx.save()
    ctx.translate(x,0)
    ctx.scale(w,h)
    const gradient=ctx.createRadialGradient(0,0,0,0,0,1)
    gradient.addColorStop(head?2/3:0,color)
    gradient.addColorStop(1,color+'00')
    ctx.fillStyle=gradient
    if(head)ctx.fillRect(-1,-1,2,2)
    else ctx.fillRect(x<0?0:-1,-1,1,1)
    ctx.restore()
  }
  const spark=kind==='embers'
  spot(0,spark?4.5:2.25,spark?6:2.25,c||b||a,true)
  spot(1.5,4,100,kind==='stars'?b:a)
  spot(-1.5,4,100,a)
  if(!blur)return {image,half,top,height}

  // Blur once per palette, never across the entire dashboard. A black base
  // lets brightness amplify the faint halo before the stamps are added.
  const glow=document.createElement('canvas')
  glow.width=half*2
  glow.height=height
  const g=glow.getContext('2d',{alpha:false})!
  g.filter='blur('+blur+'px)'
  g.drawImage(image,0,0)
  const tile=document.createElement('canvas')
  const step=spark?8:4
  tile.width=Math.ceil(half*2/step)
  tile.height=Math.ceil(height/step)
  const t=tile.getContext('2d',{alpha:false})!
  t.filter='brightness('+(spark?9:6)+')'
  t.drawImage(glow,0,0,tile.width,tile.height)
  return {image:tile,half,top,height}
}

export function paintTracks(host:HTMLElement,canvas:HTMLCanvasElement,kind:Kind,initial:Pattern){
  const ctx=canvas.getContext('2d',{alpha:false})!
  const stars=kind==='stars'
  const reduce=matchMedia('(prefers-reduced-motion: reduce)').matches
  let view:ReturnType<typeof fitCanvas>
  let time=0,settings=initial
  const cache=new Map<string,ReturnType<typeof sprite>>()
  function lanes(p:Pattern){
    const used=new Set<string>()
    const result=Array.from({length:p.count},(_,i)=>{
      const n=Math.floor(i*tracks.length/p.count)
      const [h,start,end]=tracks[n]
      const colors=stars&&p.original?spectrum[n]:p.colors
      const key=colors.join('')
      used.add(key)
      if(!cache.has(key))cache.set(key,sprite(kind,colors))
      return {x:300*i/p.count,h,start,speed:(end-start)/150,tile:cache.get(key)!}
    })
    for(const key of cache.keys())if(!used.has(key))cache.delete(key)
    return result
  }
  let layers=lanes(settings)
  function resize(quality:number){
    // The dot mask has an eight-unit pitch. The wider ember blur needs
    // just one colour sample per dot, rain gets two along each axis.
    const limit=stars?(display?sceneWidth:1792)*quality:sceneWidth/(kind==='embers'?8:4)
    view=fitCanvas(host,canvas,limit)
  }
  function draw(_now:number,dt:number){
    const {width,height,ratio}=view
    const angle=settings.angle*Math.PI/180
    const c=Math.cos(angle),s=Math.sin(angle)
    const halfW=width/2,halfH=height/2
    const ox=angle?(width+height)/2:halfW,oy=angle?ox:halfH
    const spanX=Math.abs(c)*halfW+Math.abs(s)*halfH
    const spanY=Math.abs(s)*halfW+Math.abs(c)*halfH
    ctx.resetTransform()
    ctx.globalCompositeOperation='source-over'
    ctx.fillStyle='black'
    ctx.fillRect(0,0,canvas.width,canvas.height)
    const sy=canvas.height/height
    ctx.setTransform(c*ratio,s*sy,-s*ratio,c*sy,canvas.width/2,canvas.height/2)
    if(!stars)ctx.globalCompositeOperation='lighter'
    for(const lane of layers){
      const {half,top,height:h,image}=lane.tile
      const x0=lane.x+1.5-ox,y0=lane.start+lane.speed*time-oy
      const startX=x0+Math.ceil((-spanX-half-x0)/300)*300
      const startY=y0+Math.ceil((-spanY-h+top-y0)/lane.h)*lane.h
      const limitX=halfW+Math.abs(c)*half+Math.abs(s)*h/2
      const limitY=halfH+Math.abs(s)*half+Math.abs(c)*h/2
      for(let x=startX;x<=spanX+half;x+=300){
        for(let y=startY;y<=spanY+top;y+=lane.h){
          const mid=y-top+h/2
          if(Math.abs(x*c-mid*s)>limitX || Math.abs(x*s+mid*c)>limitY)continue
          ctx.drawImage(image,x-half,y-top,half*2,h)
        }
      }
    }
    if(reduce || !settings.speed)return false
    time+=dt*settings.speed
    return true
  }
  const loop=animate(host,resize,draw,stars)
  return {update(next:Pattern){settings=next;layers=lanes(next);loop.wake()},destroy:loop.destroy}
}
