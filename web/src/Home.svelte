<script lang="ts">
  import {LampDesk,Sunset,Power,Lightbulb,Blinds,ArrowUp,ArrowDown,Square,SlidersHorizontal,Sparkles,ChevronRight,CloudOff,Sun,Palette} from '@lucide/svelte'
  import {friendly,ordered,statusLabel,type HomeOptions,type Connection} from './model'
  import type {Result} from './api'
  let {options,connection,feedback,online,run,configure}:{
    options:HomeOptions,connection?:Connection,feedback:Record<string,Result>,online:boolean,
    run:(id:string,cmd:string)=>void,configure:()=>void
  }=$props()
  const status=$derived(connection?.status||'unpaired')
  const disabled=$derived(!online||status!=='connected')
  const devices=$derived(ordered(options,connection?.devices||[]).filter(d=>!options.hidden.includes(d.id)))
  const lights=$derived(devices.filter(d=>/^(light|switch)\./.test(d.id)&&d.state!=='unavailable'))
  const covers=$derived(devices.filter(d=>d.id.startsWith('cover.')))
  const scenes=$derived(devices.filter(d=>/^(scene|script)\./.test(d.id)))
  const missing=$derived(devices.filter(d=>d.state==='unavailable'&&!d.id.startsWith('cover.')))
  const symbols=[LampDesk,Sunset,Power]
  const result=(id:string)=>feedback['home:'+id]
  function subtitle(id:string,fallback:string){
    const f=result(id)
    return f?(f.message||({running:'Working…',failed:'Failed',simulated:'Dry run ✓',success:'Done',timeout:'Timed out'} as Record<string,string>)[f.status]||f.status):fallback
  }
  const act=(id:string,op:string)=>run('home:'+id,id+'/'+op)
  let adjustments=$state<Record<string,number>>({})
</script>
<div class="house">
  <div class="section-title">
    <h2>Shortcuts</h2>
    <button class="home-state" onclick={configure} aria-label="Home Assistant settings">
      <i class={status}></i>Home Assistant · {statusLabel[status]}<SlidersHorizontal/>
    </button>
  </div>
  {#if disabled}
    <button class="notice" onclick={configure}><CloudOff/>{status==='connecting'?'Connecting to your home…':'Home controls are offline. Open connection settings.'}<ChevronRight/></button>
  {/if}
  <section class="cards presets" aria-label="Shortcuts">
    {#each options.presets as p,i}
      {const Icon=symbols[i]}
      {const original=$derived(p.original&&p.steps[0]===p.original&&p.steps.length===1)}
      <button class="device preset" disabled={disabled||!p.steps.length||result('preset/'+i)?.status==='running'} onclick={()=>run('home:preset/'+i,'preset/'+i)}>
        <span class="glyph"><Icon/></span>
        <span><strong>{p.name}</strong><small>{subtitle('preset/'+i,original?p.description||'1 action':!p.steps.length?'Assign in Settings':p.steps.length===1?'1 action':p.steps.length+' actions')}</small></span>
      </button>
    {/each}
  </section>
  {#if lights.length}
    <div class="section-title"><h2>Lights</h2></div>
    <section class="cards" aria-label="Lights">
      {#each lights as d (d.id)}
        {const name=$derived(friendly(d,options))}
        {const level=$derived(adjustments[d.id]??Math.round((d.brightness??0)*100/255))}
        <div class="device">
          <button class={['power',{on:d.state==='on'}]} disabled={disabled} aria-label={'Toggle '+name} aria-pressed={d.state==='on'} onclick={()=>act(d.id,'toggle')}>
            <Lightbulb/><strong>{name}</strong><span class="toggle"></span>
          </button>
          <div class="value"><small>{subtitle(d.id,d.state==='on'?'On':d.state==='off'?'Off':d.state)}</small>
            {#if d.dimmable}<small>{level}%</small>{/if}
          </div>
          {#if d.dimmable}
            <div class="range">
              <Sun/><input type="range" min="0" max="100" aria-label={name+' brightness'} value={level} disabled={disabled}
                oninput={e=>adjustments[d.id]=+e.currentTarget.value} onchange={e=>{act(d.id,'brightness/'+e.currentTarget.value);delete adjustments[d.id]}}/>
              {#if d.color}<label class="picker" title="Choose light color"><Palette/><input type="color" aria-label={name+' color'} disabled={disabled} onchange={e=>act(d.id,'color/'+e.currentTarget.value.slice(1))}/></label>{/if}
            </div>
          {:else}
            <div class="actions">
              <button disabled={disabled} onclick={()=>act(d.id,'on')}>On</button><button disabled={disabled} onclick={()=>act(d.id,'off')}>Off</button>
            </div>
          {/if}
        </div>
      {/each}
    </section>
  {/if}
  {#if covers.length}
    <div class="section-title"><h2>Curtains</h2></div>
    <section class="cards covers" aria-label="Curtains">
      {#each covers as d (d.id)}
        {const name=$derived(friendly(d,options))}
        {const position=$derived(adjustments[d.id]??d.position)}
        {const offline=$derived(d.state==='unavailable')}
        <div class="device">
          <div class="power">
            <Blinds/><strong>{name}</strong>
            <small class={{fallback:offline}}>{subtitle(d.id,offline?(d.fallback?'Offline · scenes only':'Offline'):position==null?d.state:Math.round(position)+'% open')}</small>
          </div>
          <div class="actions">
            {#each ['open','stop','close'] as op,i}
              {const Icon=[ArrowUp,Square,ArrowDown][i]}
              <button disabled={disabled||(offline?!scenes.some(s=>s.id===d.fallback?.[op]&&s.state!=='unavailable'):!(d.features&[1,8,2][i]))} aria-label={name+' '+op} onclick={()=>act(d.id,op)}><Icon/>{op}</button>
            {/each}
          </div>
          {#if !offline && (d.features&4)}
            <input type="range" aria-label={name+' position'} min="0" max="100" value={position??0} disabled={disabled}
              oninput={e=>adjustments[d.id]=+e.currentTarget.value}
              onchange={e=>{act(d.id,'position/'+e.currentTarget.value);delete adjustments[d.id]}}/>
          {/if}
        </div>
      {/each}
    </section>
  {/if}
  {#if scenes.length}
    <details><summary>More scenes · {scenes.length}</summary>
      <section class="cards">
        {#each scenes as d}<button class="device preset" disabled={disabled||d.state==='unavailable'} onclick={()=>act(d.id,'activate')}><Sparkles/>{subtitle(d.id,friendly(d,options))}</button>{/each}
      </section>
    </details>
  {/if}
  {#if missing.length}<details><summary>Unavailable · {missing.length}</summary>
    {#each missing as d}<p>{friendly(d,options)}</p>{/each}
  </details>{/if}
</div>

<style>
  .house{min-height:0;overflow:auto;scrollbar-width:thin;scrollbar-color:var(--control-line) transparent;padding:0 .4em .5em 0;overscroll-behavior:contain}
  .section-title,.home-state,.value,.actions,.power,.range,.notice{display:flex;align-items:center;gap:.55em}
  .section-title{justify-content:space-between;margin:1.04em 0 .58em}
  .section-title:first-child{margin-top:0}
  h2{font-size:1.08em;letter-spacing:-.02em}
  .home-state,small{font-size:.8em;color:var(--muted)}
  .home-state{padding:.32em .2em}
  i{width:.56em;height:.56em;background:var(--warning);border-radius:50%}i.connected{background:var(--success)}
  .notice{background:#bb800922;color:var(--warning);padding:.7em;border-radius:.3em;margin-bottom:.6em;width:100%}
  .cards{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:.75em}
  .covers{grid-template-columns:repeat(2,minmax(0,1fr))}
  .device{padding:1em 1.1em;background:var(--pad);border:1px solid var(--line);border-radius:.3em;min-width:0}
  .preset{justify-content:flex-start;gap:.85em;text-align:left;min-height:5.25em}
  .preset span,.power strong,.preset strong,.preset small{min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;display:block}
  .preset small{margin-top:.25em}
  .glyph{background:#bb800926;color:var(--warning);display:grid!important;place-items:center;width:2.9em;height:2.9em;border-radius:.3em;flex:none}
  .glyph :global(svg){width:1.55em;height:1.55em}
  .preset:nth-child(2) .glyph{background:#f851491f;color:#ff7b72}
  .preset:nth-child(3) .glyph{background:var(--selection);color:var(--highlight)}
  button:disabled{opacity:.55}
  strong{font-weight:600;letter-spacing:-.015em;font-size:1.02em}
  .power{width:100%;justify-content:flex-start;min-height:1.5em}
  .power :global(svg){color:var(--secondary);flex:none}.covers :global(svg),.on :global(svg){color:var(--highlight)}
  .power small,.toggle{margin-left:auto}
  .toggle{border-radius:1em;width:2.18em;height:1.25em;background:#59636e;flex:none;position:relative}
  .toggle:after{content:'';position:absolute;top:.18em;left:.18em;width:.89em;height:.89em;border-radius:50%;background:white}
  .on .toggle{background:var(--selected-line)}.on .toggle:after{left:1.11em}
  .value{justify-content:space-between;margin:.22em 0 .45em}
  input[type=range]{margin:0;min-width:0;flex:1;height:1.95em;font-size:inherit;cursor:pointer}
  .range :global(svg){color:var(--secondary)}
  .picker{position:relative;display:grid;place-items:center;width:1.9em;height:1.9em}
  .picker input{position:absolute;inset:0;opacity:0;width:100%;height:100%;cursor:pointer}
  .actions button{flex:1;font-size:.88em;gap:.4em;height:2.2em;border-radius:.3em;background:var(--control);border:1px solid var(--control-line);text-transform:capitalize}
  .fallback{color:var(--warning)}
  .covers .actions{margin:.75em 0 .3em}.covers button{height:2.6em}
  .covers button :global(svg){width:1.05em;height:1.05em;color:inherit}
  button:not(:disabled):hover{background-color:var(--hover)}
  button:not(:disabled):active{transform:scale(.97)}
  details{margin-top:.85em;color:var(--muted);font-size:.9em}
  summary{cursor:pointer;padding:.5em 0}
</style>
