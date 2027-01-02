import {clamp,overlap,W,H,STOCKS,type Deck,type Item,type Display,type PanelStyle,type Frame,type Tab,type Widget,type StockOptions} from './model'

export const standardSymbols=['^GSPC','^DJI','^IXIC','BTC-USD']
export const names:Record<string,string>={'^GSPC':'S&P 500','^DJI':'Dow','^IXIC':'Nasdaq','BTC-USD':'Bitcoin'}
export const widgetId=()=>'widget-'+crypto.randomUUID().slice(0,12)

export function stockColumns(options:StockOptions,width:number){
  if(options.view==='list')return 1
  const auto=Math.max(1,Math.floor(width/200))
  return Math.min(options.symbols.length,options.columns||auto)
}

const standardMinimum={width:120,height:40}
export const frameMinimum=(kind:Item['kind'])=>kind==='clockr'?{width:32,height:24}:standardMinimum
export function fitFrame(f:Frame,min=standardMinimum):Frame{
  const width=clamp(f.width,min.width,W),height=clamp(f.height,min.height,H)
  return {x:clamp(f.x,0,W-width),y:clamp(f.y,0,H-height),width,height}
}

export type Operation='move'|'nw'|'se'|'ne'|'sw'
export function resizeFrame(f:Frame,op:Operation,dx:number,dy:number,used?:{width:number,height:number},min=standardMinimum):Frame{
  if(op==='move'&&used)return {...f,x:clamp(f.x+dx,0,W-used.width),y:clamp(f.y+dy,used.height-f.height,H-f.height)}
  if(op==='move')return fitFrame({...f,x:f.x+dx,y:f.y+dy},min)
  const left=op.endsWith('w'),top=op.startsWith('n')
  const x=left?clamp(f.x+dx,Math.max(0,f.x+f.width-W),f.x+f.width-min.width):f.x
  const y=top?clamp(f.y+dy,used?f.y+f.height-H:0,f.y+f.height-min.height):f.y
  const width=left?f.width+f.x-x:clamp(f.width+dx,min.width,used?W:W-x)
  const height=top?f.height+f.y-y:clamp(f.height+dy,Math.max(min.height,1-y),Math.min(H,H-y))
  return {x,y,width,height}
}

export function occupied(t:Tab,except?:string):Frame[]{
  const d=t.display
  return [...d.tiles.filter((v,i)=>!d.noGrid&&!!t.slots[i]&&!v.hidden),
    ...items(d).filter(w=>w.id!==except && enabled(d,w) && !replacementFor(d,w.id)).map(w=>w.frame)]
}

// Try the edges of existing items before stacking in an occupied area.
export function position(t:Tab,width:number,height:number,except?:string):Frame{
  const blocks=occupied(t,except)
  const xs=new Set([0,...blocks.map(f=>f.x+f.width),W-width])
  // Prefer positions below the floating navigation, but allow all edges.
  const ys=new Set([70,...blocks.map(f=>f.y+f.height),H-height,0])
  for(const y of ys)for(const x of xs){
    if(x+width>W||y+height>H)continue
    const f={x,y,width,height}
    if(!blocks.some(b=>overlap(f,b)))return f
  }
  return {x:W-width,y:0,width,height}
}

export function newStocks(t:Tab):Widget{
  return {id:widgetId(),kind:'stocks',transparent:true,frame:position(t,176,160),
    stocks:{symbols:[...standardSymbols],view:'list',metric:'change'}}
}

// Older layouts used a reserved shortcut. Keep its exact location and
// watchlist, and free the cell for regular shortcuts on the next save.
export function upgradeWidgets(deck:Deck){
  for(const t of [deck,...(deck.tabs||[])]){
    const i=t.slots.indexOf(STOCKS)
    if(i<0||!deck.markets)continue
    const tile=t.display.tiles[i],wide=tile.width>=400
    const w:Widget={id:widgetId(),kind:'stocks',frame:fitFrame(tile),transparent:tile.surface==='transparent',
      stocks:{symbols:[...deck.markets.symbols],view:wide?'grid':'list',metric:wide?'both':'change'}}
    t.display.widgets??=[]
    t.display.widgets.push(w)
    t.slots[i]=''
  }
}

// Keep existing profiles readable. Built-in widgets store their frame and
// surface in the last two rectangles, independent of the shortcut grid.
export function items(d:Display):Item[]{
  const result:Item[]=[...(d.widgets||[]),
    {kind:'clock',id:'@clock',frame:d.tiles[d.tiles.length-2]},
    {kind:'spotify',id:'@spotify',frame:d.tiles[d.tiles.length-1]}]
  return result.filter(w=>!(w.kind==='clock'||w.kind==='spotify')||!w.frame.hidden)
}
export function enabled(d:Display,w:Item){
  return w.kind==='clock'?!d.hideClock:w.kind==='spotify'?!d.hideMedia:!w.hidden
}
export function panel(w:Item):PanelStyle{
  return w.kind!=='clock'&&w.kind!=='spotify'?w:w.frame
}
export function floating(w:Item){
  return w.kind!=='clock'&&w.kind!=='spotify'?!!w.transparent:w.frame.surface==='transparent'
}
export function tightPanel(w:Item){
  return floating(w)&&['clock','spotify','stocks','mic','battery','usage','clockr'].includes(w.kind)
}
export function setFloating(w:Item,on:boolean){
  if(!on)Object.assign(w.frame,fitFrame(w.frame,frameMinimum(w.kind)))
  if(w.kind!=='clock'&&w.kind!=='spotify')w.transparent=on
  else if(on){
    if(w.frame.surface&&w.frame.surface!=='transparent')w.frame.fill=w.frame.surface
    w.frame.surface='transparent'
  }else delete w.frame.surface
}
export function fill(w:Item){
  return panel(w).fill||((w.kind==='clock'||w.kind==='spotify')&&!floating(w)&&w.frame.surface)||'#161b22'
}
export function radius(w:Item,d:Display){
  const shape='shape' in w.frame?w.frame.shape:''
  return panel(w).radius??(shape==='square'?0:shape==='round'?38:shape==='pill'||shape==='circle'?180:shape?d.radius:12)
}
export const timerActions={start:'Start',stop:'Stop',pause:'Pause',delete:'Delete'}
export const labels={clockr:'ClockR',prompt:'Prompt status',clock:'Clock',spotify:'Spotify',news:'News',output:'Output',stocks:'Stocks',system:'System',calendar:'Calendar',tasks:'Google Tasks',mic:'Microphone',volume:'Volume',battery:'Battery',usage:'Codex'}
export function title(w:Item,list:Item[]){
  if(w.kind==='clockr')return 'ClockR · '+(w.title?.trim()||timerActions[w.timerAction])
  if(w.kind==='clock')return 'Clock'
  if(w.kind==='spotify')return 'Spotify'
  return labels[w.kind]+' '+(list.filter(i=>i.kind===w.kind).findIndex(i=>i.id===w.id)+1)
}
export function replacementFor(d:Display,id:string){
  if(!d.hideMedia&&id===d.mediaFallback)return '@spotify'
  return d.widgets?.find(w=>w.kind==='usage'&&w.onlyOpen&&!w.hidden&&id===w.fallback)?.id
}
export function unlink(d:Display,id:string){
  if(d.mediaFallback===id)delete d.mediaFallback
  for(const w of d.widgets||[]){
    if(w.kind==='usage'&&w.fallback===id)delete w.fallback
    if(w.kind==='news'&&w.output===id)delete w.output
  }
}
export function removeWidget(d:Display,w:Item){
  unlink(d,w.id)
  if(w.kind==='clock'||w.kind==='spotify'){
    // Reserve the legacy grid record so older profiles and grid tools still work.
    w.frame.hidden=true
    if(w.kind==='clock')d.hideClock=true
    else{d.hideMedia=true;delete d.mediaFallback}
  }else d.widgets=d.widgets?.filter(item=>item.id!==w.id)
}
export function visible(d:Display,open:boolean|undefined,editing?:string,usageOpen=true){
  const fallback=d.hideMedia?undefined:d.mediaFallback
  const showPlayer=editing==='@spotify'||(open&&(!fallback||editing!==fallback))
  const showFallback=!!fallback&&(editing===fallback||(!showPlayer&&open===false))
  return items(d).filter(w=>{
    if(w.id===fallback)return showFallback&&(w.kind==='clock'||enabled(d,w))
    if(w.kind==='spotify')return !d.hideMedia&&showPlayer
    const owner=replacementFor(d,w.id)
    if(owner)return editing===w.id||(!usageOpen&&editing!==owner&&(owner!==fallback||showFallback))
    if(w.kind==='usage'&&w.onlyOpen&&w.fallback===editing&&editing)return false
    return enabled(d,w)
  })
}
