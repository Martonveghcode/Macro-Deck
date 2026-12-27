<script lang="ts">
  import {Copy, Scan} from '@lucide/svelte'
  import type {Rect} from './model'
  let {tile=$bindable(),theme}:{tile:Rect,theme:string}=$props()
  const choices=['default','square','round','pill','circle','logo']
  const shapeName=(id:string)=>id==='logo'?'Fit to logo':id[0].toUpperCase()+id.slice(1)
  const mode=$derived(!tile.surface?'theme':tile.surface==='transparent'?'transparent':'color')
  let copied=$state('')
  function surface(value:string){
    if(value==='theme')delete tile.surface
    else tile.surface=value==='color'?theme:'transparent'
  }
  function choose(shape:string){
    if(shape==='logo'&&tile.shape!=='logo'&&!tile.surface)tile.surface='transparent'
    tile.shape=shape
  }
  async function copyPrompt(){
    try{
      await navigator.clipboard.writeText('Prepare the attached logo as a transparent PNG for a Macro Deck button. Preserve the original artwork, colors, aspect ratio and transparent cutouts. Remove only the surrounding background. Center the logo and crop closely with an even 3% clear margin. Use a maximum side of 384 px. Do not add a tile, frame, text or shadow.')
      copied='Copied'
    }catch{copied='Clipboard unavailable'}
  }
</script>
  <div class="shape-row">
    {#each choices as shape}
      <button aria-pressed={tile.shape===shape} onclick={()=>choose(shape)}>
        {#if shape==='logo'}<Scan/>{:else}<i class={shape}></i>{/if}{shapeName(shape)}
      </button>
    {/each}
  </div>
<div class="field-row">
  <label>{tile.shape==='logo'?'Logo edge':'Background'}
    <select value={mode} onchange={e=>surface(e.currentTarget.value)}>
      <option value="theme">Theme</option>
      <option value="transparent">Transparent</option>
      <option value="color">Custom color</option>
    </select>
  </label>
  {#if mode==='color'}<label>Color<input type="color" aria-label="Tile color" bind:value={tile.surface}/></label>{/if}
</div>
{#if tile.shape==='logo'}
  <div class="row"><small>Use a transparent image to follow the logo outline.</small>
    <button class="plain" onclick={copyPrompt}><Copy/>{copied||'Copy AI prompt'}</button>
  </div>
{/if}
