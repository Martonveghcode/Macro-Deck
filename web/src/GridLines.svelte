<script lang="ts">
  import {dividers,slide,type Tracks} from './grid'
  import {W,H,GRID_W} from './model'
  let {tracks,preview,commit}:{tracks:Tracks,preview:(v?:Tracks)=>void,commit:(v:Tracks)=>void}=$props()
  let drag=$state.raw<{id:number,index:number,key:keyof Tracks,origin:number,scale:number,start:Tracks}>()
  let next=$state.raw<Tracks>()
  let overlay:HTMLDivElement
  function begin(e:PointerEvent,key:keyof Tracks,index:number){
    if(drag||e.button!==0)return
    e.preventDefault()
    ;(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId)
    const b=overlay.getBoundingClientRect()
    const col=key==='columns'
    drag={id:e.pointerId,index,key,origin:col?e.clientX:e.clientY,scale:col?GRID_W/b.width:H/b.height,start:{columns:tracks.columns,rows:tracks.rows}}
  }
  function move(e:PointerEvent){
    if(!drag||drag.id!==e.pointerId)return
    const {index,key,start,origin,scale}=drag,col=key==='columns'
    next={...start,[key]:slide(start[key],index,((col?e.clientX:e.clientY)-origin)*scale,col?100:84)}
    preview(next)
  }
  function cancel(){
    next=undefined;drag=undefined;preview()
  }
  function end(e:PointerEvent){
    if(!drag||drag.id!==e.pointerId)return
    if(next&&e.type!=='pointercancel')commit(next)
    cancel()
  }
  function nudge(e:KeyboardEvent,key:keyof Tracks,i:number){
    const col=key==='columns'
    const dir=e.key===(col?'ArrowLeft':'ArrowUp')?-1:e.key===(col?'ArrowRight':'ArrowDown')?1:0
    if(!dir)return
    e.preventDefault()
    commit({columns:tracks.columns,rows:tracks.rows,[key]:slide(tracks[key],i,dir*(e.shiftKey?10:1),col?100:84)})
  }
</script>
<svelte:window onpointermove={move} onpointerup={end} onpointercancel={end} onkeydown={e=>{if(e.key==='Escape')cancel()}}/>
<div bind:this={overlay} class="grid-lines" style:width={GRID_W/W*100+'%'}>
  {#each dividers((next||tracks).columns) as edge,i}
    <button class="divider col" aria-label={'Resize column '+(i+1)} style:left={edge/GRID_W*100+'%'}
      onpointerdown={e=>begin(e,'columns',i)} onkeydown={e=>nudge(e,'columns',i)}></button>
  {/each}
  {#each dividers((next||tracks).rows) as edge,i}
    <button class="divider row" aria-label={'Resize row '+(i+1)} style:top={edge/H*100+'%'}
      onpointerdown={e=>begin(e,'rows',i)} onkeydown={e=>nudge(e,'rows',i)}></button>
  {/each}
</div>
<style>
  .grid-lines{position:absolute;inset:0 auto 0 0;z-index:5;pointer-events:none;outline:1px dashed var(--highlight)}
  .divider{position:absolute;pointer-events:auto;color:var(--highlight);touch-action:none}
  .col{top:0;bottom:0;width:1em;transform:translateX(-50%);cursor:col-resize}
  .row{left:0;right:0;height:1em;transform:translateY(-50%);cursor:row-resize}
  .divider:before,.divider:after{content:'';position:absolute;background:currentColor;border-radius:4px}
  .col:before{width:2px;height:100%}.row:before{height:2px;width:100%}
  .divider:after{border:2px solid var(--inset)}
  .col:after{width:.32em;height:1.55em;top:.9em}.row:after{height:.32em;width:1.55em;left:.9em}
  .divider:is(:hover,:active,:focus-visible){color:var(--text);z-index:2}
</style>
