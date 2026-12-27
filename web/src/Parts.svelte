<script lang="ts">
  import {RotateCcw,Shapes} from '@lucide/svelte'
  import {parts,type DesignKind} from './design'
  import type {PanelStyle,Part} from './model'
  import IconPack from './IconPack.svelte'
  let {kind,style:target}:{kind:DesignKind,style:PanelStyle}=$props()
  let key=$state(''),showPack=$state(false)
  const names=$derived(Object.entries(parts[kind]))
  const id=$derived(names.some(([k])=>k===key)?key:names[0][0])
  const p=$derived(target.parts?.[id]||{})
  const icon=$derived(id==='icon'||(kind==='volume'&&['down','up'].includes(id))||(kind==='spotify'&&['previous','next','play'].includes(id))||(kind==='dashboard'&&['home','settings'].includes(id))||kind==='news'&&id==='refresh')
  const shortcut=$derived(kind==='button'&&id==='icon')
  const mediaKey=$derived(kind==='spotify'&&icon)
  const ownVisibility=$derived((kind==='clock'&&id!=='minutes')||(kind==='dashboard'&&id==='empty')||(kind==='system'&&['cpu','memory','gpu','vram','down','up'].includes(id)))
  function change(values:Part){
    target.parts??={}
    target.parts[id]={...p,...values}
  }
  function toggle(k:string){
    target.parts??={}
    const old=target.parts[k]||{}
    target.parts[k]={...old,hidden:!old.hidden}
  }
  function reset(){
    if(target.parts)delete target.parts[id]
    showPack=false
  }
</script>
<details class="parts">
  <summary><Shapes/> Customize elements</summary>
  <div class="body">
    <div class="chips">
      {#each names as [k,name]}
        <button class={{muted:target.parts?.[k]?.hidden}} aria-pressed={id===k} onclick={()=>{key=k;showPack=false}}>{name}</button>
      {/each}
    </div>
    <div class="row">
      {#if !ownVisibility}<label class="switcher">Show element<input type="checkbox" checked={!p.hidden} onchange={()=>toggle(id)}/></label>{/if}
      <button class="plain" onclick={reset}><RotateCcw/>Reset element</button>
    </div>
    {#if !p.hidden}
      <div class="field-row">
        <label>Scale (%)<input type="number" min="10" max="400" value={p.scale??100} onchange={e=>change({scale:Math.max(10,Math.min(400,Math.round(+e.currentTarget.value)))})}/></label>
        {#if !shortcut&&!mediaKey}<label>Color<input type="color" value={p.color||'#f0f6fc'} oninput={e=>change({color:e.currentTarget.value})}/></label>{/if}
        <label>Opacity<input type="number" min="0" max="100" value={p.opacity??100} oninput={e=>change({opacity:+e.currentTarget.value})}/></label>
        {#if !icon}<label>Weight<select value={p.weight??0} onchange={e=>change({weight:+e.currentTarget.value})}>
          <option value={0}>Default</option>{#each [300,400,500,600,700,800] as v}<option value={v}>{v}</option>{/each}
        </select></label>{/if}
      </div>
      <div class="field-row">
        {#if kind!=='spotify'||id!=='play'}<label>Element fill<input type="color" value={p.background||'#161b22'} oninput={e=>change({background:e.currentTarget.value})}/></label>
        <button class="plain" onclick={()=>change({background:undefined})}>Clear fill</button>{/if}
        <label>Inset<input type="number" min="0" max="80" value={p.padding??0} oninput={e=>change({padding:+e.currentTarget.value})}/></label>
        <label>Rounding<input type="number" min="0" max="180" value={p.radius??0} oninput={e=>change({radius:+e.currentTarget.value})}/></label>
      </div>
      <div class="field-row">
        <label>Horizontal offset<input type="number" min="-500" max="500" value={p.offsetX??0} onchange={e=>change({offsetX:+e.currentTarget.value})}/></label>
        <label>Vertical offset<input type="number" min="-500" max="500" value={p.offsetY??0} onchange={e=>change({offsetY:+e.currentTarget.value})}/></label>
      </div>
      {#if shortcut}<small>Choose the symbol and icon color in Buttons.</small>{/if}
      {#if icon&&!shortcut}
        <div class="row"><button class="subtle" onclick={()=>showPack=!showPack}>Material icons</button>
          {#if p.glyph}<button class="plain" onclick={()=>change({glyph:undefined})}>Restore icon</button>{/if}
        </div>
        {#if showPack}<IconPack pick={glyph=>change({glyph})}/>{/if}
      {/if}
    {/if}
  </div>
</details>
<style>
  .parts{width:100%;border-top:1px solid var(--line);padding-top:12px}
  summary :global(svg){vertical-align:middle;margin-right:5px}
  .body{display:grid;gap:12px;padding-top:14px;grid-template-columns:minmax(0,1fr)}
  .chips{display:flex;flex-wrap:wrap;gap:5px}
  .chips button{font-size:13px;border:1px solid var(--line);background:var(--bg);padding:4px 10px;min-height:32px}
  .chips .muted{text-decoration:line-through;color:var(--muted)}
  .chips button[aria-pressed=true]{border-color:var(--highlight);color:var(--highlight)}
  .row .switcher{flex:0 0 auto}
</style>
