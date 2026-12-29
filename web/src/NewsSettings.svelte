<script lang="ts">
  import {newsCapacity} from './news'
  import {onMount} from 'svelte'
  import {api} from './api'
  import type {Widget} from './model'
  let {widget,widgets}:{widget:Extract<Widget,{kind:'news'}>,widgets:Widget[]}=$props()
  let models=$state(['gpt-6.2-sol','gpt-6.1-terra','gpt-6-sol','gpt-6-luna'])
  onMount(()=>{void api<string[]>('news/models').then(data=>models=data).catch(()=>{})})
  const outputs=$derived(widgets.filter(w=>w.kind==='output'))
  let resize=$state(0)
  const words=$derived.by(()=>{
    void resize
    const target=outputs.find(o=>o.id===widget.output)||widget
    return newsCapacity(target,window.opener?.document.querySelector('.board'),!widget.hideSources)
  })
  onMount(()=>{
    const board=window.opener?.document.querySelector('.board')
    if(!board)return
    const observer=new ResizeObserver(()=>resize++)
    observer.observe(board)
    return ()=>observer.disconnect()
  })
</script>
<label>Button title<input maxlength="80" placeholder="Morning briefing" bind:value={widget.title}/></label>
<label>News prompt<textarea maxlength="4000" rows="5" bind:value={widget.topic}></textarea></label>
<div class="field-row">
  <label>Model<select aria-label="Model" value={widget.model||'gpt-6-luna'} onchange={e=>widget.model=e.currentTarget.value}>
    {#each [...new Set([...models,widget.model||'gpt-6-luna'])] as id}<option value={id}>{id.replace(/^gpt-/,'').replaceAll('-',' ')}</option>{/each}
  </select></label>
  <label>Show answer in<select aria-label="Show answer in" value={widget.output||''} onchange={e=>widget.output=e.currentTarget.value}>
    <option value="">This card</option>
    {#each outputs as output,i}<option value={output.id}>{output.title||'Output '+(i+1)}{output.hidden?' (hidden)':''}</option>{/each}
  </select></label>
</div>
<div class="capacity">
  {#if words.target}
    <b>About {words.target} words in three paragraphs</b>
    <small>Up to about {words.max} words in one paragraph. Headline length, links and formatting affect the fit. Longer answers scroll.</small>
  {:else}
    <small>Too little room for a briefing. Enlarge the box or reduce the text size.</small>
  {/if}
</div>
<label class="switcher">Show sources<input type="checkbox" checked={!widget.hideSources} onchange={e=>widget.hideSources=!e.currentTarget.checked}/></label>
<label class="switcher">Use various sources<input type="checkbox" checked={!!widget.siteCount} onchange={e=>widget.siteCount=e.currentTarget.checked?3:undefined}/></label>
{#if widget.siteCount}
  <label>Target number of sites<select bind:value={widget.siteCount}>
    {#each Array(9) as _,i}<option value={i+2}>{i+2}</option>{/each}
  </select></label>
  <small>Requests independent publishers where available, even when citations are hidden.</small>
{/if}
<small>Add an output box to share answers across buttons. Each tap in Live mode runs a web search with your signed-in Codex account.</small>
<style>
  .capacity{display:grid;gap:4px;padding:10px 12px;border-left:3px solid var(--highlight);background:var(--selection);border-radius:4px}
  textarea{resize:vertical;font:inherit;color:inherit;background:var(--bg);border:1px solid var(--line);border-radius:6px;padding:8px;width:100%}
</style>
