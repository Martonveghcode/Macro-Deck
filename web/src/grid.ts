import {at,clamp,defaults,floatingClock,GRID_W,H,overlap,type Tab,type Display,type Rect} from './model'

export type Tracks = Pick<Display,'columns'|'rows'>

function equal(total:number,n:number){
  const edge=(i:number)=>Math.round(i*total/n)
  return Array.from({length:n},(_,i)=>edge(i+1)-edge(i))
}

export function dividers(sizes:number[]){
  let start=0
  return sizes.slice(0,-1).map(size=>start+=size)
}

export function slide(sizes:number[],index:number,delta:number,min:number){
  const result=sizes.slice()
  const combined=sizes[index]+sizes[index+1]
  result[index]=clamp(sizes[index]+delta,min,combined-min)
  result[index+1]=combined-result[index]
  return result
}

function cells({columns,rows}:Tracks){
  const xs=[0,...dividers(columns)],ys=[0,...dividers(rows)]
  return rows.flatMap((height,r)=>columns.map((width,c)=>({x:xs[c],y:ys[r],width,height,shape:'default'})))
}

// A small vertical nudge shouldn't move a button to the end of its row.
function readingOrder(tiles:Rect[],cols:number){
  const byHeight=tiles.slice(0,-2).map((t,i)=>({t,i}))
    .sort((a,b)=>(a.t.y+a.t.height/2)-(b.t.y+b.t.height/2))
  const order:number[]=[]
  for(let i=0;i<byHeight.length;i+=cols){
    const row=byHeight.slice(i,i+cols).sort((a,b)=>a.t.x-b.t.x)
    order.push(...row.map(cell=>cell.i))
  }
  return order
}

function sidebar(tiles:Rect[],reset=false){
  const widgets=tiles.slice(-2)
  if(!reset&&floatingClock(tiles)>=0){
    const [clock,media]=widgets
    return [clock,media.x>=GRID_W?media:at(media,defaults().tiles[17])]
  }
  if(!reset&&widgets.every(t=>t.x>=GRID_W)&&!overlap(widgets[0],widgets[1]))return widgets
  return defaults().tiles.slice(-2).map((rect,i)=>at(widgets[i],rect))
}

// Dividers change geometry only. Keep the identity, style and visual order of swapped tiles.
export function arrange(tiles:Rect[],tracks:Tracks){
  const positions=cells(tracks)
  const result=tiles.slice(0,-2)
  readingOrder(tiles,tracks.columns.length).forEach((i,k)=>result[i]=at(tiles[i],positions[k]))
  return [...result,...sidebar(tiles)]
}

export function resizeGrid(deck:Tab,cols:number,rows:number,reset=false){
  const d=deck.display, count=cols*rows
  if(!Number.isInteger(cols)||!Number.isInteger(rows)||cols<1||cols>9||rows<1||rows>8||deck.slots.filter(Boolean).length>count)return false
  const tracks={
    columns: !reset&&cols===d.columns.length?d.columns:equal(GRID_W,cols),
    rows: !reset&&rows===d.rows.length?d.rows:equal(H,rows)
  }
  const order=reset?deck.slots.map((_,i)=>i):readingOrder(d.tiles,d.columns.length)
  // Remove empty cells from the end first. Never drop an assigned action.
  for(let i=order.length-1;i>=0&&order.length>count;i--)if(!deck.slots[order[i]])order.splice(i,1)
  const positions=cells(tracks)
  const buttons=positions.map((rect,i)=>i<order.length?at(d.tiles[order[i]],rect):rect)
  deck.slots=positions.map((_,i)=>deck.slots[order[i]]||'')
  d.tiles=[...buttons,...sidebar(d.tiles,reset)]
  Object.assign(d,tracks)
  return true
}

export function setFree(d:Display,free:boolean){
  d.free=free
  const fixed=d.tiles.filter((_,i)=>i!==floatingClock(d.tiles))
  if(!free&&fixed.some((a,i)=>fixed.slice(0,i).some(b=>overlap(a,b))))d.tiles=arrange(d.tiles,d)
}

// Restore the clock to the sidebar only if its new background would cover a control.
export function dockClock(d:Display){
  const i=d.tiles.length-2, clock=d.tiles[i]
  if(d.free||floatingClock(d.tiles)>=0||!d.tiles.some((t,j)=>i!==j&&overlap(clock,t)))return
  const media=d.tiles[i+1]
  const dock=defaults().tiles[16]
  if(media.y>=84)dock.height=media.y
  d.tiles[i]=at(clock,dock)
  setFree(d,false)
}
