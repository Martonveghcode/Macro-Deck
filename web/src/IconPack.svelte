<script module lang="ts">
  import {api} from './api'
  let pack=$state.raw<Record<string,string>>({})
  function validate(data:unknown){
    if(!data||typeof data!=='object')throw Error('Choose an MDI JSON file.')
    const paths=Object.entries(data).filter(([name,d])=>/^[a-z0-9-]+$/.test(name)&&typeof d==='string'&&d.length<=20000&&/^[Mm][MmLlHhVvCcSsQqTtAaZz0-9eE+., -]+$/.test(d))
    if(!paths.length)throw Error('No supported SVG paths in this file.')
    pack=Object.fromEntries(paths)
  }
</script>
<script lang="ts">
  import {onMount} from 'svelte'
  let {pick}:{pick:(path:string)=>void}=$props()
  let filter=$state(''),limit=$state(60),error=$state(''),file:HTMLInputElement
  const names=$derived(Object.keys(pack).filter(name=>name.includes(filter.trim().toLowerCase().replaceAll(' ','-'))))
  async function load(custom?:File){
    try{
      error=''
      if(custom&&custom.size>24*1024*1024)throw Error('Maximum size is 24 MB.')
      validate(custom?JSON.parse(await custom.text()):await api('icons'))
    }catch(e){error=(e as Error).message}
  }
  onMount(()=>{if(!Object.keys(pack).length)void load()})
</script>
<div class="field-stack">
  <div class="row"><input type="search" placeholder="Search Material Design icons" aria-label="Search icons" bind:value={filter} oninput={()=>limit=60}/>
    <button class="plain" onclick={()=>file.click()}>Choose pack</button>
    <input type="file" accept=".json" style="display:none" bind:this={file} onchange={()=>load(file.files?.[0])}/>
  </div>
  {#if error}<small>{error}</small>{/if}
  <small>{names.length.toLocaleString()} icons · Select a symbol to apply it</small>
  <div class="pack">
    {#each names.slice(0,limit) as key}
      <button title={key} aria-label={'Use '+key} onclick={()=>pick(pack[key])}><svg viewBox="0 0 24 24" fill="currentColor"><path d={pack[key]}/></svg></button>
    {/each}
    {#if names.length>limit}<button class="more" onclick={()=>limit+=120}>Show more</button>{/if}
  </div>
</div>
<style>
  .row input{flex:1}
  .pack{display:grid;grid-template-columns:repeat(auto-fill,minmax(42px,1fr));gap:4px;max-height:210px;overflow:auto}
  .pack button{background:var(--bg)}
  .pack button:hover{color:var(--highlight)}
  .more{grid-column:1/-1}
  svg{width:24px;height:24px}
</style>
