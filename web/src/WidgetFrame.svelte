<script lang="ts">
  import {X} from '@lucide/svelte'
  import type {Snippet} from 'svelte'
  import {W,H,type Frame,type Item} from './model'
  import {frameMinimum,resizeFrame,type Operation} from './widgets'
  let {frame,kind,tight=false,selected=false,edit=false,passive=false,label,select,commit,remove,children}:{
    frame:Frame,kind:Item['kind'],tight?:boolean,remove?:()=>void,selected?:boolean,edit?:boolean,passive?:boolean,label:string,select:()=>void,commit:(value:Frame)=>void,children:Snippet<[Frame]>
  }=$props()
  const minimum=$derived(frameMinimum(kind))
  const fitControl=$derived(kind==='clockr'&&tight)
  let root:HTMLElement
  let measured=$state.raw<{width:number,height:number}>()
  // Floating widgets have intrinsic, changing dimensions. Measure
  // their unscaled content, keep its bottom-left corner fixed, and wrap the
  // edit handles around just that area. Explicit frames remain resize limits.
  $effect(()=>{
    if(!tight)return
    const panel=root.querySelector<HTMLElement>('.widget-body>:is(.panel,.stocks)')
    if(!panel)return
    const measure=()=>{
      const width=panel.offsetWidth,height=panel.offsetHeight
      if(!width||!height){
        measured=undefined
        root.style.removeProperty('--used-w')
        root.style.removeProperty('--used-h')
        return
      }
      const scale=Math.min(fitControl?Infinity:1,root.clientWidth/width,root.clientHeight/height)
      const board=root.parentElement!.getBoundingClientRect()
      measured={width:Math.min(W,Math.ceil(width*scale*W/board.width)),height:Math.min(H,Math.ceil(height*scale*H/board.height))}
      panel.style.setProperty('--fit',String(scale))
      root.style.setProperty('--used-w',width*scale+'px')
      root.style.setProperty('--used-h',height*scale+'px')
    }
    const observer=new ResizeObserver(measure)
    observer.observe(root);observer.observe(panel)
    measure()
    return ()=>{
      observer.disconnect()
      measured=undefined
      panel.style.removeProperty('--fit')
      root.style.removeProperty('--used-w')
      root.style.removeProperty('--used-h')
    }
  })
  let drag=$state.raw<{id:number,op:Operation,x:number,y:number,scaleX:number,scaleY:number,initial:Frame}>()
  let interim=$state.raw<Frame>()
  const rect=$derived.by(()=>{
    const f=interim||frame
    return tight&&measured?resizeFrame(f,'move',0,0,measured,minimum):f
  })
  // Start the drag at the visible edges, even if a saved floating frame
  // has spare room. Keep the opposite corner anchored as the control scales.
  function initialFrame(op:Operation):Frame{
    if(!fitControl||!measured||op==='move')return {x:rect.x,y:rect.y,width:rect.width,height:rect.height}
    return {x:rect.x,y:rect.y+rect.height-measured.height,...measured}
  }
  function resize(f:Frame,op:Operation,dx:number,dy:number){
    if(fitControl&&op!=='move'){
      const dw=op.endsWith('w')?-dx:dx,dh=op.startsWith('n')?-dy:dy
      const factor=Math.max(minimum.width/f.width,minimum.height/f.height,
        1+(Math.abs(dw)>=Math.abs(dh)?dw/f.width:dh/f.height))
      dx=(op.endsWith('w')?-1:1)*f.width*(factor-1)
      dy=(op.startsWith('n')?-1:1)*f.height*(factor-1)
    }
    return resizeFrame(f,op,dx,dy,measured,minimum)
  }
  function start(e:PointerEvent,op:Operation){
    if(drag||e.button!==0)return
    e.preventDefault()
    ;(e.currentTarget as HTMLElement).focus({preventScroll:true})
    const area=root.parentElement!.getBoundingClientRect()
    ;(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId)
    drag={id:e.pointerId,op,x:e.clientX,y:e.clientY,scaleX:W/area.width,scaleY:H/area.height,initial:initialFrame(op)}
    select()
  }
  function move(e:PointerEvent){
    if(e.pointerId!==drag?.id)return
    const {initial,op,x,y,scaleX,scaleY}=drag
    interim=resize(initial,op,(e.clientX-x)*scaleX,(e.clientY-y)*scaleY)
  }
  function finish(e:PointerEvent){
    if(e.pointerId!==drag?.id)return
    if(interim&&e.type==='pointerup')commit(interim)
    drag=undefined;interim=undefined
  }
  function key(e:KeyboardEvent,op:Operation){
    if(e.key==='Delete'&&remove){remove();return}
    const dx=Number(e.key==='ArrowRight')-Number(e.key==='ArrowLeft')
    const dy=Number(e.key==='ArrowDown')-Number(e.key==='ArrowUp')
    if(!dx&&!dy)return
    e.preventDefault()
    const step=e.shiftKey?10:1
    commit(resize(initialFrame(op),op,dx*step,dy*step))
  }
  const corners=[['nw','top left'],['ne','top right'],['sw','bottom left'],['se','bottom right']] as const
</script>
<div class={['widget-frame',{selected,edit,passive,tight,fitControl}]} bind:this={root} style:left={rect.x/W*100+'%'} style:top={rect.y/H*100+'%'}
  style:width={rect.width/W*100+'%'} style:height={rect.height/H*100+'%'}>
  {@render children(rect)}
  {#if edit}
    <div class="bounds">
    <button class="grab" aria-label={'Move '+label} onpointerdown={e=>start(e,'move')} onpointermove={move}
      onpointerup={finish} onpointercancel={finish} onlostpointercapture={finish} onclick={select} onkeydown={e=>key(e,'move')}></button>
    {#if selected}
      {#if remove}
        <button class="remove" aria-label={'Remove '+label+' from dashboard'} title="Remove from dashboard" onclick={remove}><X/></button>
      {/if}
      {#each corners as [op,name]}
        <button class={'corner '+op} aria-label={'Resize '+label+' '+name} onpointerdown={e=>start(e,op)}
          onpointermove={move} onpointerup={finish} onpointercancel={finish} onlostpointercapture={finish} onkeydown={e=>key(e,op)}></button>
      {/each}
    {/if}
    </div>
  {/if}
</div>
<style>
  .widget-frame{position:absolute;z-index:1}
  .passive{pointer-events:none}
  .bounds{position:absolute;bottom:0;left:0;width:var(--used-w,100%);height:var(--used-h,100%);outline:1px dashed var(--muted);outline-offset:-1px}
  .tight{pointer-events:none}
  .tight .bounds{pointer-events:auto;z-index:2}
  .tight:not(.edit,.passive) :global(:is(.panel,.stocks)){pointer-events:auto}
  .edit.selected{z-index:3}
  .selected .bounds{outline:2px solid var(--highlight);outline-offset:-2px}
  .widget-frame button{position:absolute;touch-action:none;min-height:0;border-radius:0;padding:0}
  .widget-frame .remove{right:28px;top:3px;background:var(--inset);color:var(--text);border:1px solid var(--line);border-radius:50%;width:1.55em;height:1.55em}
  .remove:hover{color:var(--danger)}
  .grab{inset:0;cursor:grab}
  .grab:active{cursor:grabbing}
  .widget-frame .corner{height:clamp(16px,1.18em,26px);width:clamp(16px,1.18em,26px);border:2px solid var(--inset);border-radius:50%;background:var(--highlight);cursor:nwse-resize}
  .fitControl .corner{width:min(16px,35%);height:min(16px,46%);border-width:1px}
  .fitControl .remove{top:auto;bottom:100%;right:0}
  .nw,.ne{top:0}
  .sw,.se{bottom:0}
  .nw,.sw{left:0}
  .ne,.se{right:0}
  .widget-frame :is(.ne,.sw){cursor:nesw-resize}
</style>
