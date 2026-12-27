<script lang="ts">
  import {part} from './design'
  import type {PanelStyle} from './model'
  import Glyph from './Glyph.svelte'
  import {onDestroy} from 'svelte'
  import {LampDesk,Sunset,Power,Lightbulb,Blinds,ArrowUp,ArrowDown,Square,Sparkles,CloudOff,Sun,Palette} from '@lucide/svelte'
  import {friendly,ordered,type HomeOptions,type Connection} from './model'
  import type {Result} from './api'
  let {options,connection,feedback,online,run,chrome}:{chrome?:PanelStyle,
    options:HomeOptions,connection?:Connection,feedback:Record<string,Result>,online:boolean,
    run:(id:string,cmd:string)=>void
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
    if(!f||f.status==='running'||f.status==='success')return fallback
    return f.message||({failed:'Failed',simulated:'Dry run ✓',timeout:'Timed out'} as Record<string,string>)[f.status]||f.status
  }
  const act=(id:string,op:string)=>run('home:'+id,id+'/'+op)
  let adjustments=$state<Record<string,number>>({})
  let pending=$state<Record<string,boolean>>({})
  const timers=new Map<string,ReturnType<typeof setTimeout>>()
  function clearPending(id:string){
    clearTimeout(timers.get(id))
    timers.delete(id)
    delete pending[id]
  }
  function toggle(id:string,on:boolean){
    clearPending(id)
    pending[id]=!on
    timers.set(id,setTimeout(()=>clearPending(id),4000))
    act(id,'toggle')
  }
  $effect(()=>{
    for(const light of lights){
      const state=pending[light.id]
      if(state===undefined)continue
      const status=result(light.id)?.status
      if((light.state==='on')===state||disabled||status==='failed'||status==='timeout'||status==='cancelled'||status==='simulated')clearPending(light.id)
    }
  })
  onDestroy(()=>timers.forEach(t=>clearTimeout(t)))
</script>
<div class="house">
  <div class="section-title">
    <h2 style={part(chrome,'heading')}>Shortcuts</h2>
  </div>
  {#if disabled}
    <div class="notice" role="status"><CloudOff/>{status==='connecting'?'Connecting to your home…':'Home controls are offline.'}</div>
  {/if}
  <section class="cards presets" aria-label="Shortcuts">
    {#each options.presets as p,i}
      {const Icon=symbols[i]}
      {const original=$derived(p.original&&p.steps[0]===p.original&&p.steps.length===1)}
      <button style={part(chrome,'device')} class="device preset" disabled={disabled||!p.steps.length||result('preset/'+i)?.status==='running'} onclick={()=>run('home:preset/'+i,'preset/'+i)}>
        <span style={part(chrome,'icon')} class="glyph"><Glyph value={chrome?.parts?.icon}><Icon/></Glyph></span>
        <span><strong style={part(chrome,'name')}>{p.name}</strong><small style={part(chrome,'detail')}>{subtitle('preset/'+i,original?p.description||'1 action':!p.steps.length?'Unassigned':p.steps.length===1?'1 action':p.steps.length+' actions')}</small></span>
      </button>
    {/each}
  </section>
  {#if lights.length}
    <div class="section-title"><h2 style={part(chrome,'heading')}>Lights</h2></div>
    <section class="cards" aria-label="Lights">
      {#each lights as d (d.id)}
        {const name=$derived(friendly(d,options))}
        {const level=$derived(adjustments[d.id]??Math.round((d.brightness??0)*100/255))}
        <div style={part(chrome,'device')} class="device">
          {const on=$derived(pending[d.id]??(d.state==='on'))}
          <div class={['power',{on}]}>
            <span style={part(chrome,'icon')}><Glyph value={chrome?.parts?.icon}><Lightbulb/></Glyph></span><strong style={part(chrome,'name')}>{name}</strong>
            <button style={part(chrome,'controls')} class="light-power"  disabled={disabled||result(d.id)?.status==='running'}
              aria-label={'Toggle '+name} aria-pressed={on} onclick={()=>toggle(d.id,on)}>
              <Power/>{on?'On':'Off'}
            </button>
          </div>
          {#if d.dimmable}
            <div class="value"><small style={part(chrome,'detail')}>{subtitle(d.id,'Brightness')}</small><small style={part(chrome,'detail')}>{level}%</small></div>
            <div class="range">
              <Sun/><input style={part(chrome,'controls')} type="range"  min="0" max="100" aria-label={name+' brightness'} value={level} disabled={disabled}
                oninput={e=>adjustments[d.id]=+e.currentTarget.value} onchange={e=>{act(d.id,'brightness/'+e.currentTarget.value);delete adjustments[d.id]}}/>
              {#if d.color}<label class="picker" title="Choose light color"><Palette/><input type="color" aria-label={name+' color'} disabled={disabled} onchange={e=>act(d.id,'color/'+e.currentTarget.value.slice(1))}/></label>{/if}
            </div>
          {:else if subtitle(d.id,'')}
            <small style={part(chrome,'detail')}>{subtitle(d.id,'')}</small>
          {/if}
        </div>
      {/each}
    </section>
  {/if}
  {#if covers.length}
    <div class="section-title"><h2 style={part(chrome,'heading')}>Curtains</h2></div>
    <section class="cards covers" aria-label="Curtains">
      {#each covers as d (d.id)}
        {const name=$derived(friendly(d,options))}
        {const position=$derived(adjustments[d.id]??d.position)}
        {const offline=$derived(d.state==='unavailable')}
        <div style={part(chrome,'device')} class="device">
          <div class="power">
            <span style={part(chrome,'icon')}><Glyph value={chrome?.parts?.icon}><Blinds/></Glyph></span><strong style={part(chrome,'name')}>{name}</strong>
            <small style={part(chrome,'detail')} class={{fallback:offline}}>{subtitle(d.id,offline?(d.fallback?'Offline · scenes only':'Offline'):position==null?d.state:Math.round(position)+'% open')}</small>
          </div>
          <div style={part(chrome,'controls')} class="actions" >
            {#each ['open','stop','close'] as op,i}
              {const Icon=[ArrowUp,Square,ArrowDown][i]}
              <button disabled={disabled||(offline?!scenes.some(s=>s.id===d.fallback?.[op]&&s.state!=='unavailable'):!(d.features&[1,8,2][i]))} aria-label={name+' '+op} onclick={()=>act(d.id,op)}><Icon/>{op}</button>
            {/each}
          </div>
          {#if !offline && (d.features&4)}
            <input style={part(chrome,'controls')} type="range"  aria-label={name+' position'} min="0" max="100" value={position??0} disabled={disabled}
              oninput={e=>adjustments[d.id]=+e.currentTarget.value}
              onchange={e=>{act(d.id,'position/'+e.currentTarget.value);delete adjustments[d.id]}}/>
          {/if}
        </div>
      {/each}
    </section>
  {/if}
  {#if !options.hideScenes&&scenes.length}
    <details><summary>More scenes · {scenes.length}</summary>
      <section class="cards">
        {#each scenes as d}<button style={part(chrome,'device')} class="device preset" disabled={disabled||d.state==='unavailable'} onclick={()=>act(d.id,'activate')}><Sparkles/>{subtitle(d.id,friendly(d,options))}</button>{/each}
      </section>
    </details>
  {/if}
  {#if !options.hideUnavailable&&missing.length}<details><summary>Unavailable · {missing.length}</summary>
    {#each missing as d}<p>{friendly(d,options)}</p>{/each}
  </details>{/if}
</div>

<style>
  .house{min-height:0;overflow:auto;scrollbar-width:thin;scrollbar-color:var(--control-line) transparent;padding:0 .4em .5em 0;overscroll-behavior:contain}
  .section-title,.value,.actions,.power,.range,.notice{display:flex;align-items:center;gap:.55em}
  .section-title{justify-content:space-between;margin:1.04em 0 .58em}
  .section-title:first-child{margin-top:0}
  h2{font-size:1.08em;letter-spacing:-.02em}
  small{font-size:.8em;color:var(--muted)}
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
  .power small,.light-power{margin-left:auto}
  .light-power{flex:none;gap:.4em;font-size:.88em;font-weight:600;width:4.7em;height:2.65em;border-radius:.5em;
    background:var(--control);border:1px solid var(--control-line);color:var(--secondary)}
  .power .light-power :global(svg){color:inherit;width:1.08em;height:1.08em}
  .light-power:disabled{opacity:1}
  .light-power[aria-pressed=true]{color:#aff6c5;border-color:#3e9c60;background:#165432}
  .light-power:enabled:hover{border-color:currentColor}
  .value{justify-content:space-between;margin:.22em 0 .45em}
  input[type=range]{margin:0;min-width:0;flex:1;height:1.95em;font-size:inherit;cursor:pointer}
  .range :global(svg){color:var(--secondary)}
  .picker{position:relative;display:grid;place-items:center;width:1.9em;height:1.9em}
  .picker input{position:absolute;inset:0;opacity:0;width:100%;height:100%;cursor:pointer}
  .actions button{flex:1;font-size:.88em;gap:.4em;height:2.2em;border-radius:.3em;background:var(--control);border:1px solid var(--control-line);text-transform:capitalize}
  .fallback{color:var(--warning)}
  .covers .actions{margin:.75em 0 .3em}.covers button{height:2.6em}
  .covers button :global(svg){width:1.05em;height:1.05em;color:inherit}
  button:not(.light-power):enabled:hover{background-color:var(--hover)}
  button:not(.light-power):enabled:active{transform:scale(.97)}
  details{margin-top:.85em;color:var(--muted);font-size:.9em}
  summary{cursor:pointer;padding:.5em 0}
</style>
