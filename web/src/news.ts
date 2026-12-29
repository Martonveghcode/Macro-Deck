import {part} from './design'
import {W,H,type Widget} from './model'

type Destination=Extract<Widget,{kind:'output'|'news'}>
const sample=('World leaders met on Wednesday to discuss the latest trade figures and energy prices. Officials said that demand could rise again next month as new measures take effect. Local authorities reported progress across several regions, although the outlook remains uncertain. ').repeat(100).trim().split(' ')

// Use browser line breaking, including custom zoom, font weight and insets.
// The settings popup and the live display measure against the same board.
export function newsCapacity(w:Destination,board:HTMLElement|null,sources:boolean){
  const area=board?.getBoundingClientRect()
  const font=(board?parseFloat(getComputedStyle(board).fontSize):20)*.88
  const inset=(w.padding!=null?w.padding/20:w.transparent?0:.7)*font
  const gap=(w.gap??11)/20*font
  const width=Math.max(1,w.frame.width*(area?.width??1340)/W-2*inset-(w.transparent?0:2))
  const height=w.frame.height*(area?.height??800)/H-2*inset-(w.transparent?0:2)
  const box=document.createElement('div')
  box.style.cssText='position:fixed;left:0;top:0;visibility:hidden;pointer-events:none;overflow-wrap:anywhere;width:'+width+'px;font-size:'+font+'px'
  document.body.append(box)
  function row(key:string,css:string,label:string){
    const el=document.createElement('div')
    el.style.cssText=css+';'+part(w,key)
    el.textContent=label
    box.append(el)
    return el
  }
  if(w.kind==='news')row('','line-height:1.3',w.title||w.topic)
  else if(!w.parts?.label?.hidden)row('label','font-weight:600',w.title||'Briefing')
  row('headline','font-size:1.28em;line-height:1.15;font-weight:bold;letter-spacing:-.02em','Today’s top stories')
  const body=row('summary','line-height:1.48','')
  if(sources&&!w.parts?.source?.hidden)row('source','font-weight:600;line-height:1.3','example.com')
  else if(!w.parts?.time?.hidden)row('time','font-size:.8em','12:00')
  const gaps=([...box.children].filter(e=>e.getBoundingClientRect().height||e===body).length-1)*gap
  function fits(n:number,paragraphs:boolean){
    body.replaceChildren()
    const step=paragraphs?Math.ceil(n/3):n
    for(let i=0;i<n;i+=step){
      const p=document.createElement('div')
      if(i)p.style.marginTop='.6em'
      p.textContent=sample.slice(i,Math.min(i+step,n)).join(' ')+(sources?' AP':'')
      body.append(p)
    }
    return box.getBoundingClientRect().height+gaps<=height
  }
  function count(paragraphs:boolean){
    let lo=0,hi=4000
    while(lo<hi){
      const n=Math.ceil((lo+hi)/2)
      if(fits(n,paragraphs))lo=n
      else hi=n-1
    }
    return lo
  }
  const max=w.parts?.summary?.hidden?0:count(false)
  const target=max?Math.min(max,Math.floor(count(true)*.94)):0
  box.remove()
  return {max,target}
}
