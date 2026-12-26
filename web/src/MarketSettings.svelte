<script lang="ts">
 import {Plus,X} from '@lucide/svelte'
 import type {Markets} from './model'
 let {settings=$bindable()}:{settings:Markets}=$props()
</script>
<section class="box">
  <h3>Stocks</h3>
  <small>Use Yahoo Finance symbols. This watchlist applies to every stocks widget.</small>
  <div class="symbols">
    {#each settings.symbols as symbol,i}
      <div>
        <input aria-label={'Symbol '+(i+1)} maxlength="17" value={symbol} oninput={e=>settings.symbols[i]=e.currentTarget.value.toUpperCase().trim()}/>
        <button class="small" aria-label={'Remove symbol '+(i+1)} disabled={settings.symbols.length===1} onclick={()=>settings.symbols.splice(i,1)}><X/></button>
      </div>
    {/each}
  </div>
  <div class="field-row">
    <label>Refresh interval (minutes)<input type="number" min="5" max="1440" bind:value={settings.minutes}/></label>
    <button class="subtle" disabled={settings.symbols.length>=12} onclick={()=>settings.symbols.push('')}><Plus/>Add symbol</button>
  </div>
  <small>Save to fetch quotes. Prices may be delayed. The PC shares cached results with paired screens.</small>
</section>
<style>
  .symbols{display:grid;grid-template-columns:repeat(auto-fit,minmax(140px,1fr));gap:8px}
  .symbols div{display:flex}
</style>
