<script lang="ts">
  import type {Widget} from './model'
  import GoogleConnect from './GoogleConnect.svelte'
  let {w}:{w:Widget}=$props()
</script>
{#if w.kind==='calendar'||w.kind==='tasks'}<GoogleConnect {w}/>{/if}
{#if w.kind==='calendar'}
  {const a=$derived(w.agenda)}
  <div class="field-row">
    <label>Time window<select bind:value={a.range}>
      <option value="hour">Next hour</option><option value="two">Next two hours</option>
      <option value="today">Today</option><option value="week">This week</option><option value="seven">Next seven days</option>
    </select></label>
    <label>Agenda layout<select bind:value={a.layout}><option value="list">Agenda</option><option value="columns">Day columns</option><option value="strip">Vertical strip</option></select></label>
    <label>Event limit<input type="number" min="1" max="100" bind:value={a.max}/></label>
  </div>
  {#if a.range==='seven'||a.range==='week'}
    <label class="switcher">Show week navigation<input type="checkbox" bind:checked={a.weekNavigation}/></label>
  {/if}
  <label class="switcher">Show refresh button<input type="checkbox" checked={!a.hideRefresh} onchange={e=>a.hideRefresh=!e.currentTarget.checked}/></label>
{:else if w.kind==='system'}
  {const m=$derived(w.monitor)}
  <div class="row metrics">
    {#each Object.entries({cpu:'CPU',memory:'Memory',gpu:'GPU',vram:'VRAM',down:'Download',up:'Upload'}) as [key,name]}
      {const on=$derived(m.metrics.includes(key))}
      <button class="subtle" aria-pressed={on} disabled={on&&m.metrics.length===1} onclick={()=>m.metrics=on?m.metrics.filter(k=>k!==key):[...m.metrics,key]}>{name}</button>
    {/each}
  </div>
  <div class="field-row">
    <label>Readout<select bind:value={m.mode}><option value="both">Values + charts</option><option value="numbers">Numbers</option><option value="chart">Rolling charts</option></select></label>
    <label>Columns<input type="number" min="1" max="6" bind:value={m.columns}/></label>
    <label>Sample (s)<input type="number" min="1" max="60" bind:value={m.seconds}/></label>
    {#if m.mode!=='numbers'}<label>Samples<input type="number" min="5" max="300" bind:value={m.history}/></label>{/if}
  </div>
  <label class="switcher">Show RAM and VRAM in GB<input type="checkbox" bind:checked={m.absolute}/></label>
{:else if w.kind==='usage'}
  <label class="switcher">Only when Codex or ChatGPT is open<input type="checkbox" bind:checked={w.onlyOpen}/></label>
  <label class="switcher">Show remaining allowance<input type="checkbox" bind:checked={w.remaining}/></label>
  <small>Uses limits from the signed-in Codex CLI. Token counts are for the latest local Codex thread. ChatGPT conversations are excluded.</small>
{:else if w.kind==='mic'}
  <small>Tap to toggle the default Windows microphone. Requires Live mode.</small>
{:else if w.kind==='volume'}
  <label>Volume step (%)<input type="number" min="1" max="50" bind:value={w.step}/></label>
  <small>Controls the default Windows output in Live mode. Hide individual buttons or the slider in Customize elements.</small>
{:else if w.kind==='battery'}
  <label class="switcher">Include disconnected devices<input type="checkbox" bind:checked={w.lastKnown}/></label>
  <label>Device name filter<input maxlength="60" placeholder="All devices" bind:value={w.filter}/></label>
  <small>Only devices that report battery levels to Windows are supported. Last reported levels may be out of date.</small>
{/if}
<style>
  .metrics{flex-wrap:wrap;justify-content:flex-start;gap:6px}
  .metrics button[aria-pressed=true]{color:var(--highlight);background:var(--selection)}
</style>
