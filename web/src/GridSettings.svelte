<script lang="ts">
  import {untrack} from 'svelte'
  import type {Display} from './model'
  let {display,minimum,apply}:{display:Display,minimum:number,apply:(cols:number,rows:number)=>void}=$props()
  let cols=$state(untrack(()=>display.columns.length)), rows=$state(untrack(()=>display.rows.length))
  const valid=$derived(Number.isInteger(cols)&&cols>=1&&cols<=9&&Number.isInteger(rows)&&rows>=1&&rows<=8)
</script>
<section class="box">
  <div class="field-row">
    <label>Columns<input type="number" min="1" max="9" bind:value={cols}/></label>
    <label>Rows<input type="number" min="1" max="8" bind:value={rows}/></label>
    <button class="subtle" disabled={!valid||cols*rows<minimum} onclick={()=>apply(cols,rows)}>Apply grid</button>
  </div>
  {#if !valid}<p>Choose 1–9 columns and 1–8 rows.</p>
  {:else if cols*rows<minimum}<p role="alert">Your {minimum} buttons need at least {minimum} cells.</p>
  {:else}<p>Drag the blue dividers on the deck. Changing the grid aligns buttons to their cells.</p>{/if}
</section>
