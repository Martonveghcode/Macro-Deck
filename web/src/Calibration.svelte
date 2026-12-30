<script lang="ts">
  import {calibratedSize,screenKey,screens} from './model'
  let {post,attached}:{post:(data:unknown)=>void,attached:boolean}=$props()
  let pixels=$state(Number(localStorage.getItem('deck.ruler'))||200)
  let preset=$state(screenKey(localStorage.getItem('deck.rulerDevice')))
  const device=$derived(screens[preset])
  const target=$derived(calibratedSize(preset,pixels))
  function apply(preview:boolean){
    post({type:'calibrate',pixels,preview,preset})
  }
</script>
<h3>Display calibration</h3>
<section class="box">
  <div class="row">
    <select aria-label="Display preset" bind:value={preset}>
      {#each Object.entries(screens) as [key,screen]}
        <option value={key}>{screen.name}</option>
      {/each}
    </select>
    <small>{device.inches}″ · {device.width} × {device.height}</small>
  </div>
  <p>Match the line to 50 mm with a ruler on the same monitor as the deck.</p>
  <div class="scale"><div class="measure" style:width={pixels+'px'}>50 mm</div></div>
  <input aria-label="Ruler width" type="range" min="90" max="550" step="0.5" bind:value={pixels}/>
  <p>Use 16:9 preview to fit a widescreen dashboard inside the browser window.</p>
  <div class="row">
    <small>On this monitor · {Math.round(target.width)} × {Math.round(target.height)} px</small>
    <div class="field-row">
      <button class="plain" disabled={!attached} onclick={()=>apply(false)}>Fit window</button>
      <button class="plain" disabled={!attached} onclick={()=>post({type:'widescreen'})}>16:9 preview</button>
      <button class="subtle" disabled={!attached} onclick={()=>apply(true)}>Apply size</button>
    </div>
  </div>
</section>
<style>
  .scale{overflow-x:auto}
  .measure{margin:12px auto 4px;height:18px;border:2px solid var(--highlight);border-top:0;line-height:0;text-align:center;font-size:13px}
</style>
