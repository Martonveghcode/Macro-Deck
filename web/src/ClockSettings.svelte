<script lang="ts">
  import type {Display} from './model'
  import {dockClock} from './grid'
  let {display=$bindable()}:{display:Display}=$props()
  const tile=$derived(display.tiles[display.tiles.length-2])
  const floating=$derived(tile.surface==='transparent')
  const faces=['classic','minimal','duotone','stacked'] as const
  function float(enabled:boolean){
    if(enabled)tile.surface='transparent'
    else {delete tile.surface;dockClock(display)}
  }
</script>
<section class="box">
  <label class="switcher">Show clock<input type="checkbox" checked={!display.hideClock} onchange={e=>display.hideClock=!e.currentTarget.checked}/></label>
  {#if !display.hideClock}
    <div class="faces" role="group" aria-label="Clock style">
      {#each faces as face}
        <button class={face} aria-pressed={(display.clockStyle||'classic')===face} onclick={()=>display.clockStyle=face}>
          <span aria-hidden="true" style:color={display.clockColor||'#f0f6fc'}>10{face==='stacked'?'':':'}<b
            style:color={face==='duotone'||face==='stacked'?display.clockAccent||display.accent:undefined}>08</b></span>
          {face[0].toUpperCase()+face.slice(1)}
        </button>
      {/each}
    </div>
    <div>
      <label class="switcher">Floating clock<input type="checkbox" checked={floating} onchange={e=>float(e.currentTarget.checked)}/></label>
      <small>Remove the background and drag the clock anywhere in Layout. Buttons underneath still work.</small>
    </div>
    <label class="slider"><span>Clock size</span><input aria-label="Clock size" type="range" min="50" max="120" step="5" value={display.clockSize||100} oninput={e=>display.clockSize=e.currentTarget.valueAsNumber}/><output>{display.clockSize||100}%</output></label>
    <div class="field-row">
      <label>Clock text<input type="color" value={display.clockColor||'#f0f6fc'} oninput={e=>display.clockColor=e.currentTarget.value}/></label>
      <label>Clock accent<input type="color" value={display.clockAccent||display.accent} oninput={e=>display.clockAccent=e.currentTarget.value}/></label>
      <button class="plain" onclick={()=>{delete display.clockColor;delete display.clockAccent}}>Use theme colors</button>
    </div>
    <label class="switcher">Analog dial<input type="checkbox" checked={!display.hideDial} onchange={e=>display.hideDial=!e.currentTarget.checked}/></label>
    <label class="switcher">Show date<input type="checkbox" checked={!display.hideDate} onchange={e=>display.hideDate=!e.currentTarget.checked}/></label>
    <label class="switcher">12-hour time<input type="checkbox" bind:checked={display.twelveHour}/></label>
  {/if}
</section>
<style>
  .faces{display:grid;grid-template-columns:repeat(auto-fit,minmax(78px,1fr));gap:7px}
  .faces button{flex-direction:column;gap:7px;padding:10px 0;background:var(--inset);border:1px solid var(--control-line);border-radius:8px;font-size:12px}
  .faces button[aria-pressed=true]{border-color:var(--highlight);background:var(--selection)}
  .faces span{display:grid;grid-auto-flow:column;align-content:center;height:44px;font-size:23px;font-weight:600;letter-spacing:-.05em}
  b{font-weight:inherit}
  .minimal span{font-weight:300}
  .duotone span,.stacked span{font-weight:750}
  .stacked span{grid-auto-flow:row;line-height:.91}
</style>
