import type { Button } from './api'
import { Mail, FileText, Sheet, Presentation, GraduationCap, Brain, CodeXml, Orbit, SquarePlay,
  ChessKnight, Keyboard, ChartNoAxesCombined, Folder, Globe, AppWindow, Type, LampDesk, Lightbulb, Blinds,
  House, Moon, Sun, Power, Star, Music, Monitor, Sparkles, Mouse, Terminal, Coffee, Heart, Lock, Book, Camera,
  Headphones, Film, Palette, Gamepad2, Rocket, Timer } from '@lucide/svelte'

export const icons: Record<string, typeof Mail> = { mail: Mail, 'file-text': FileText, sheet: Sheet,
  presentation: Presentation, 'graduation-cap': GraduationCap, brain: Brain, 'code-xml': CodeXml,
  orbit: Orbit, play: SquarePlay, 'chess-knight': ChessKnight, keyboard: Keyboard,
  chart: ChartNoAxesCombined, folder: Folder, globe: Globe, app: AppWindow, text: Type,
  lamp:LampDesk, lightbulb:Lightbulb, blinds:Blinds, home:House, moon:Moon, sun:Sun, power:Power, star:Star,
  music:Music, monitor:Monitor, sparkles:Sparkles, mouse:Mouse, terminal:Terminal, coffee:Coffee, heart:Heart,
  lock:Lock, book:Book, camera:Camera, headphones:Headphones, film:Film, palette:Palette, gamepad:Gamepad2, rocket:Rocket, timer:Timer }
export type Rect = {x:number,y:number,width:number,height:number,shape:string,surface?:string}
export type Display = {tiles:Rect[],columns:number[],rows:number[],free:boolean,accent:string,surface:string,background:string,radius:number,gap:number,iconSize:number,fontSize:number,hideLabels:boolean,hideEmpty:boolean,hideClock:boolean,hideMedia:boolean,hideDial:boolean,twelveHour:boolean}
export type Preset = {original?:string,description?:string,name:string,steps:string[]}
export type HomeOptions = { enabled:boolean,presets:Preset[],hidden:string[],order:string[],names:Record<string,string> }
export type Device = {fallback?:Record<string,string>, id:string,name:string,state:string,features:number,position?:number,brightness?:number,color:boolean,dimmable:boolean }
export type Connection = {status:string,devices:Device[]|null}
export type Macro = Button & {action:{type:string,value:string}}
export type Deck = {profile:string,version:number,port:number,live:boolean,workers:number,timeoutMs:number,slots:string[],macros:Macro[],display:Display,home:HomeOptions,images?:Record<string,string>}
export type Settings = {deck:Deck,revision:number,server:string,dev:boolean,path:string}
export type Preview = {pending:string[],profile:string,display:Display,slots:(Button|null)[],home:HomeOptions,selected:number,edit:boolean,resize:boolean,test:boolean,grid:boolean,failure:boolean,view:string}
export const W=1294,H=692,GRID_W=924
export const screenMM=8.7*25.4*67/Math.hypot(67,40)
export function defaults():Display {
  const tiles=Array.from({length:16},(_,i)=>({x:i%4*231,y:Math.floor(i/4)*173,width:231,height:173,shape:'default'}))
  tiles.push({x:924,y:0,width:370,height:392,shape:'default'},{x:924,y:392,width:370,height:300,shape:'default'})
  return {tiles,columns:[231,231,231,231],rows:[173,173,173,173],free:false,accent:'#58a6ff',surface:'#161b22',background:'#0d1117',radius:6,gap:14,iconSize:48,fontSize:21,hideLabels:false,hideEmpty:false,hideClock:false,hideMedia:false,hideDial:false,twelveHour:false}
}
export const clone=<T>(value:T):T=>JSON.parse(JSON.stringify(value))
export const clamp=(n:number,min:number,max:number)=>Math.round(Math.max(min,Math.min(max,n)))
export function project(d:Deck) {
  return d.slots.map(id=>{
    const m=d.macros.find(x=>x.id===id)
    return m?{id:m.id,label:m.label,icon:m.icon,color:m.color,picture:m.picture}:null
  })
}
export function geometry(tiles:Rect[],i:number,op:'move'|'se'|'nw',dx:number,dy:number,snap=true,step=snap?8:1){
  const next=clone(tiles)
  const t=next[i]
  dx=Math.round(dx/step)*step
  dy=Math.round(dy/step)*step
  if(op==='move'){
    t.x=clamp(t.x+dx,0,W-t.width)
    t.y=clamp(t.y+dy,0,H-t.height)
    if(!snap)return next
    const target=tiles.findIndex((other,j)=>i!==j&&t.x+t.width/2>=other.x&&t.x+t.width/2<other.x+other.width&&t.y+t.height/2>=other.y&&t.y+t.height/2<other.y+other.height)
    if(target>=0){
      next[i]=at(t,tiles[target])
      next[target]=at(tiles[target],tiles[i])
    }else if(tiles.some((b,j)=>j!==i&&overlap(t,b)))return clone(tiles)
    return next
  }

  // Moving a shared edge borrows space only from touching neighbours.
  // Limit each change before applying it so a resize can never bury a tile.
  for(const [pos,size,amount,min,limit] of [['x','width',dx,100,W],['y','height',dy,84,H]] as const){
    const fixed=op==='nw'?t[pos]+t[size]:t[pos]
    const end=op==='nw'?t[pos]:t[pos]+t[size]
    const wanted=op==='nw'?clamp(end+amount,0,fixed-min):clamp(end+amount,fixed+min,limit)
    if(!snap){
      t[pos]=Math.min(fixed,wanted);t[size]=Math.abs(wanted-fixed)
      continue
    }
    const horizontal=pos==='x'
    const affected=next.filter(b=>b!==t && (horizontal?b.y<t.y+t.height&&t.y<b.y+b.height:b.x<t.x+t.width&&t.x<b.x+b.width))
    let edge=wanted
    for(const b of affected){
      if(op==='se'&&b[pos]>=end)edge=Math.min(edge,b[pos]+b[size]-min)
      if(op==='nw'&&b[pos]+b[size]<=end)edge=Math.max(edge,b[pos]+min)
    }
    for(const b of affected){
      if(op==='se'&&b[pos]>=end&&b[pos]<edge){b[size]-=edge-b[pos];b[pos]=edge}
      if(op==='nw'&&b[pos]+b[size]<=end&&b[pos]+b[size]>edge)b[size]=edge-b[pos]
    }
    t[pos]=Math.min(fixed,edge);t[size]=Math.abs(edge-fixed)
  }
  return next
}
export function at(tile:Rect,{x,y,width,height}:Rect):Rect {
  return {...tile,x,y,width,height}
}
export function overlap(a:Rect,b:Rect){return a.x<b.x+b.width&&b.x<a.x+a.width&&a.y<b.y+b.height&&b.y<a.y+a.height}

export function friendly(d:Device,h:HomeOptions){return h.names?.[d.id]||d.name}
export function ordered(h:HomeOptions,all:Device[]){
 const index=(d:Device)=>h.order.indexOf(d.id)<0?999:h.order.indexOf(d.id)
 return [...all].sort((a,b)=>index(a)-index(b))
}
export function optionsFor(d?:Device){
 if(!d)return []
 if(d.id.startsWith('cover.'))return ['open','close','position','stop'].filter((_,i)=>d.features & 1<<i)
 if(/^(automation|scene|script)\./.test(d.id))return ['activate']
 return ['toggle','on','off',...(d.dimmable?['brightness']:[]),...(d.color?['color']:[])]
}
