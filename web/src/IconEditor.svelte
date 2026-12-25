<script lang="ts">
  import {ImagePlus,RotateCcw,Move,Trash2} from '@lucide/svelte'
  import {icons,clamp,type Macro} from './model'
  import {compress,frame} from './picture'
  import Photo from './Photo.svelte'
  let {macro,images}:{macro:Macro,images:Record<string,string>}=$props()
  let input:HTMLInputElement
  let busy=$state(false),error=$state('')
  let drag:{id:number,x:number,y:number,left:number,top:number}|undefined
  let p=$derived(macro.picture)
  const names=$derived(Object.keys(images).sort())
  async function pick(){
    const file=input.files?.[0]
    if(!file)return
    busy=true;error=''
    const selected=macro
    try{selected.picture=frame(await compress(file))}
    catch(e){error=e instanceof Error?e.message:'Could not read the image.'}
    finally{busy=false;input.value=''}
  }
  function start(e:PointerEvent){
    if(!p||e.button!==0)return
    e.preventDefault()
    ;(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId)
    drag={id:e.pointerId,x:e.clientX,y:e.clientY,left:p.x,top:p.y}
  }
  function pan(e:PointerEvent){
    if(!p||!drag||e.pointerId!==drag.id)return
    const width=(e.currentTarget as HTMLElement).clientWidth
    p.x=clamp(drag.left+(e.clientX-drag.x)*100/width,-100,100)
    p.y=clamp(drag.top+(e.clientY-drag.y)*100/width,-100,100)
  }
</script>
<div class="field-row">
  <button class="subtle" disabled={busy} onclick={()=>input.click()}><ImagePlus/>{busy?'Compressing…':p?'Replace image':'Import image'}</button>
  <input hidden style="display:none" type="file" bind:this={input} accept="image/png,image/jpeg,image/webp,image/avif,image/bmp,image/gif" onchange={pick} aria-label="Custom icon file"/>
  {#if names.length}
    <select aria-label="App icons" value={names.find(n=>images[n]===p?.data)||''} onchange={e=>{if(e.currentTarget.value)macro.picture=frame(images[e.currentTarget.value])}}>
      <option value="" disabled>App icons…</option>
      {#each names as n}<option value={n}>{n}</option>{/each}
    </select>
  {/if}
  {#if p}<button class="small" title="Use a built-in icon" aria-label="Remove image" onclick={()=>delete macro.picture}><Trash2/></button>{/if}
</div>
{#if error}<p class="danger" role="alert">{error}</p>{/if}
{#if p}
  <div class="framing">
    <button class="crop" aria-label="Drag to frame image" onpointerdown={start} onpointermove={pan} onpointerup={()=>drag=undefined} onpointercancel={()=>drag=undefined}><Photo picture={p}/></button>
    <div class="field-stack">
      <label class="slider"><span>Icon size</span><input aria-label="Icon size" type="range" min="50" max="200" bind:value={p.size}/><output>{p.size}%</output></label>
      <label class="slider"><span>Zoom</span><input aria-label="Zoom" type="range" min="25" max="400" bind:value={p.zoom}/><output>{p.zoom}%</output></label>
      <label class="slider"><span>Horizontal</span><input aria-label="Horizontal" type="range" min="-100" max="100" bind:value={p.x}/><output>{p.x}</output></label>
      <label class="slider"><span>Vertical</span><input aria-label="Vertical" type="range" min="-100" max="100" bind:value={p.y}/><output>{p.y}</output></label>
    </div>
  </div>
  <div class="row"><small><Move/> Drag to frame · {(p.data.length*.75/1024).toFixed(1)} KB WebP</small>
    <button class="plain" onclick={()=>macro.picture=frame(p!.data)}><RotateCcw/>Reset frame</button>
  </div>
{:else}
  <div class="field-row">
    <label>Icon<select bind:value={macro.icon}>{#each Object.keys(icons) as icon}<option value={icon}>{icon}</option>{/each}</select></label>
    <label>Icon color<input type="color" bind:value={macro.color}/></label>
  </div>
  <small>Import a picture from this PC. Large images are resized to at most 384 pixels and compressed locally.</small>
{/if}
<style>
  .field-row .subtle{flex:none}
  .framing{display:flex;align-items:center;gap:22px}
  .framing .crop{--photo-size:100%;width:136px;aspect-ratio:1;cursor:grab;touch-action:none;border:1px dashed #7b8b97;border-radius:4px;background:#14171c;overflow:hidden}
  .framing .crop:active{cursor:grabbing}
  .framing .slider{grid-template-columns:66px minmax(66px,1fr) 40px;gap:10px}
  .row small :global(svg){vertical-align:middle}
  @media(max-width:550px){.framing{flex-direction:column}.framing .field-stack{width:100%}}
</style>
