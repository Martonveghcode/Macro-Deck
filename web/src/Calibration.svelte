<script lang="ts">
  import {screenMM} from './model'
  let {post,attached}:{post:(data:unknown)=>void,attached:boolean}=$props()
  let pixels=$state(Number(localStorage.getItem('deck.ruler'))||200)
  const target=$derived(pixels*screenMM/50)
  function apply(preview:boolean){
    post({type:'calibrate',pixels,preview})
  }
</script>
<h3>Display calibration</h3>
<section class="box">
  <p>Match the line to 50 mm with a ruler on the same monitor as the deck.</p>
  <div class="scale"><div class="measure" style:width={pixels+'px'}>50 mm</div></div>
  <input aria-label="Ruler width" type="range" min="90" max="550" step="0.5" bind:value={pixels}/>
  <div class="row">
    <small>8.7″ · {Math.round(target)} × {Math.round(target*40/67)} px</small>
    <div class="field-row">
      <button class="plain" disabled={!attached} onclick={()=>apply(false)}>Fit window</button>
      <button class="subtle" disabled={!attached} onclick={()=>apply(true)}>Apply size</button>
    </div>
  </div>
</section>
<style>
  .scale{overflow-x:auto}
  .measure{margin:12px auto 4px;height:18px;border:2px solid var(--highlight);border-top:0;line-height:0;text-align:center;font-size:13px}
</style>
