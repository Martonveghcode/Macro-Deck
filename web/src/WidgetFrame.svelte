<script lang="ts">
  import {X} from '@lucide/svelte'
  import type {Snippet} from 'svelte'
  import {W,H,type Frame} from './model'
  import {resizeFrame,type Operation} from './widgets'
  let {frame,selected=false,edit=false,passive=false,label,select,commit,remove,children}:{
    frame:Frame,remove?:()=>void,selected?:boolean,edit?:boolean,passive?:boolean,label:string,select:()=>void,commit:(value:Frame)=>void,children:Snippet<[Frame]>
  }=$props()
  let root:HTMLElement
  let drag=$state.raw<{id:number,op:Operation,x:number,y:number,scaleX:number,scaleY:number,initial:Frame}>()
  let interim=$state.raw<Frame>()
  const rect=$derived(interim||frame)
  function start(e:PointerEvent,op:Operation){
    if(drag||e.button!==0)return
    e.preventDefault()
    ;(e.currentTarget as HTMLElement).focus({preventScroll:true})
    const area=root.parentElement!.getBoundingClientRect()
    ;(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId)
    drag={id:e.pointerId,op,x:e.clientX,y:e.clientY,scaleX:W/area.width,scaleY:H/area.height,initial:{x:frame.x,y:frame.y,width:frame.width,height:frame.height}}
    select()
  }
  function move(e:PointerEvent){
    if(e.pointerId!==drag?.id)return
    const {initial,op,x,y,scaleX,scaleY}=drag
    interim=resizeFrame(initial,op,(e.clientX-x)*scaleX,(e.clientY-y)*scaleY)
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
    commit(resizeFrame(frame,op,dx*step,dy*step))
  }
  const corners=[['nw','top left'],['ne','top right'],['sw','bottom left'],['se','bottom right']] as const
</script>
<div class={['widget-frame',{selected,edit,passive}]} bind:this={root} style:left={rect.x/W*100+'%'} style:top={rect.y/H*100+'%'}
  style:width={rect.width/W*100+'%'} style:height={rect.height/H*100+'%'}>
  {@render children(rect)}
  {#if edit}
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
  {/if}
</div>
<style>
  .widget-frame{position:absolute;z-index:1}
  .passive{pointer-events:none}
  .edit{outline:1px dashed var(--muted)}
  .edit.selected{z-index:3;outline:2px solid var(--highlight)}
  .widget-frame button{position:absolute;touch-action:none;min-height:0;border-radius:0;padding:0}
  .widget-frame .remove{right:12px;top:3px;background:var(--inset);color:var(--text);border:1px solid var(--line);border-radius:50%;width:1.55em;height:1.55em}
  .remove:hover{color:var(--danger)}
  .grab{inset:0;cursor:grab}
  .grab:active{cursor:grabbing}
  .widget-frame .corner{height:clamp(16px,1.18em,26px);width:clamp(16px,1.18em,26px);border:2px solid var(--inset);border-radius:50%;background:var(--highlight);cursor:nwse-resize}
  .nw,.ne{top:-6px}
  .sw,.se{bottom:-6px}
  .nw,.sw{left:-6px}
  .ne,.se{right:-6px}
  .widget-frame :is(.ne,.sw){cursor:nesw-resize}
</style>
