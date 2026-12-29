<script lang="ts">
  import {Mic,MicOff,Volume2,Minus,Plus,Battery,ChartNoAxesCombined} from '@lucide/svelte'
  import {api} from './api'
  import {part,spacing} from './design'
  import Glyph from './Glyph.svelte'
  import type {Widget} from './model'
  import System from './System.svelte'
  import {afterVisible,widgetRead} from './widgetPoll'
  type Limit={usedPercent:number,windowDurationMins:number,resetsAt:number}
  type Usage={open:boolean,tokens?:number,limits:{primary?:Limit,secondary?:Limit}}
  type Audio={volume:number|null,muted:boolean|null}
  type Cell={name:string,level:number,connected?:boolean}
  let {w,edit,test,disabled,onUsage}:{w:Widget,onUsage:(open:boolean)=>void,edit:boolean,test:boolean,disabled:boolean}=$props()
  let cells=$state<Cell[]>([]),quota=$state<Usage>(),audio=$state<Audio>(),busy=$state(false),level=$state<number>()
  let error=$state(''),status=$state('')
  const filter=$derived(w.kind==='battery'?w.filter?.trim().toLowerCase():'')
  const devices=$derived(cells.filter(c=>(w.kind==='battery'&&w.lastKnown||c.connected!==false)&&(!filter||c.name.toLowerCase().includes(filter))))
  const kind=$derived(w.kind)
  const value=$derived(level??audio?.volume)
  let revision=0
  $effect(()=>{
    const key=kind
    if(key==='system'||key==='calendar')return
    const controller=new AbortController()
    let timer:ReturnType<typeof setTimeout>
    const poll=async()=>{
      if(controller.signal.aborted)return
      const version=revision
      try{
        if(!document.hidden&&!busy){
          const result=await widgetRead<unknown>('device/'+key,controller.signal)
          if(version!==revision||controller.signal.aborted)return
          if(key==='battery')cells=result as Cell[]
          else if(key==='usage'){quota=result as Usage;onUsage(quota.open)}
          else audio=result as Audio
          error=''
        }
      }catch{if(!controller.signal.aborted)error='Device data unavailable'}
      finally{if(!controller.signal.aborted)timer=setTimeout(poll,key==='battery'?45000:key==='usage'?120000:2000)}
    }
    const cancel=afterVisible(()=>void poll())
    return ()=>{cancel();clearTimeout(timer);controller.abort()}
  })
  async function set(n:number){
    level=undefined
    if(disabled||busy)return
    if(test){status='Dry run';return}
    const next=Math.max(0,Math.min(100,Math.round(n)))
    revision++;busy=true;status=''
    try{audio=await api<Audio>('audio/'+kind+'/'+next,'POST')}
    catch(e){status=(e as Error).message}
    finally{busy=false}
  }
  function resetAt(seconds:number){
    return new Date(seconds*1000).toLocaleString([],{weekday:'short',hour:'numeric',minute:'2-digit'})
  }
</script>
{#if w.kind==='calendar'}
  {#await import('./Calendar.svelte') then {default:Calendar}}
    <Calendar {w}/>
  {/await}
{:else if w.kind==='system'}
  <System {w}/>
{:else if w.kind==='usage'&&w.onlyOpen&&!edit&&quota&&!quota.open}
  <div class="dormant"></div>
{:else}
  <section data-controls={w.controlStyle} class={['panel','device-widget',kind]} style={spacing(w)}>
    {#snippet glyph()}
      <span class="icon" style={part(w,'icon')}>
        <Glyph value={w.parts?.icon}>
          {#if kind==='mic'}{#if audio?.muted}<MicOff/>{:else}<Mic/>{/if}
          {:else if kind==='volume'}<Volume2/>
          {:else if kind==='battery'}<Battery/>
          {:else}<ChartNoAxesCombined/>{/if}
        </Glyph>
      </span>
    {/snippet}
    {#if error}<small>{error}</small>
    {:else if w.kind==='mic'}
      <button class={{muted:audio?.muted}} style={spacing(w)} disabled={disabled||busy||audio?.muted==null}
        onclick={()=>set(audio?.muted?0:1)} aria-label={audio?.muted?'Unmute microphone':'Mute microphone'}>
        {@render glyph()}<strong style={part(w,'label')}>{audio?.muted==null?'No microphone':audio.muted?'Muted':'Mic on'}</strong>
      </button>
    {:else if w.kind==='volume'}
      {const step=$derived(w.step)}
      <div class="line" style={spacing(w)}>{@render glyph()}
        <button style={part(w,'down')} aria-label="Volume down" disabled={disabled||busy||value==null} onclick={()=>set((value??0)-step)}><Glyph value={w.parts?.down}><Minus/></Glyph></button>
        <strong style={part(w,'value')}>{value==null?'—':value+'%'}</strong>
        <button style={part(w,'up')} aria-label="Volume up" disabled={disabled||busy||value==null} onclick={()=>set((value??0)+step)}><Glyph value={w.parts?.up}><Plus/></Glyph></button>
      </div>
      <input style={part(w,'slider')} aria-label="Speaker volume" type="range" min="0" max="100" step="1" value={value??0} disabled={disabled||busy||value==null} oninput={e=>level=+e.currentTarget.value} onchange={e=>set(+e.currentTarget.value)}/>
    {:else if w.kind==='battery'}
      {#each devices as cell}
        <div class="line">{@render glyph()}<b style={part(w,'name')}>{cell.name}</b><strong style={part(w,'value')}>{cell.level}%</strong></div>
        <progress style={part(w,'bar')} max="100" value={cell.level}></progress>
        {#if cell.connected!==true}<small style={part(w,'status')}>{cell.connected===false?'Disconnected · last known':'Last reported by Windows'}</small>{/if}
      {:else}<small>No connected batteries reported</small>{/each}
    {:else if w.kind==='usage'}
      <div class="line">{@render glyph()}<b style={part(w,'title')}>Codex usage</b></div>
      {#if !quota}<small>Checking limits…</small>
      {:else if !quota.open}<small>Open ChatGPT or Codex</small>
      {:else}
        {#if quota.tokens}<small style={part(w,'tokens')}>{quota.tokens.toLocaleString()} tokens · latest local thread</small>{/if}
        {#each ['primary','secondary'] as key}
          {const limit=$derived(quota?.limits[key as 'primary'|'secondary'])}
          {#if limit}
            {const pct=$derived(w.remaining?100-limit.usedPercent:limit.usedPercent)}
            <div class="limit" style={part(w,key)}>
              <div class="line"><b style={part(w,'label')}>{limit.windowDurationMins===10080?'Weekly':limit.windowDurationMins?limit.windowDurationMins/60+' h':'Current'}</b><strong style={part(w,'value')}>{pct}% {w.remaining?'left':'used'}</strong></div>
              <progress max="100" value={pct} style={part(w,'bar')}></progress>
              {#if limit.resetsAt}<small style={part(w,'reset')}>Resets {resetAt(limit.resetsAt)}</small>{/if}
            </div>
          {/if}
        {/each}
        {#if !quota.limits.primary&&!quota.limits.secondary}<small>No account limits available</small>{/if}
      {/if}
    {/if}
    {#if status}<small role="status">{status}</small>{/if}
  </section>
{/if}
<style>
  .device-widget{gap:.44em;padding:.7em;justify-content:safe center;overflow:auto!important;scrollbar-width:thin;font-size:.88em}
  .line,.mic button,.icon{display:flex;align-items:center;gap:.45em}
  .line b{flex:1}
  .icon{color:var(--highlight)}
  .mic{padding:0}
  .mic button{justify-content:center;flex:1;width:100%;padding:.4em;flex-direction:column}
  .mic .icon{font-size:1.75em;color:#66e8ad}
  .muted .icon{color:#ff9797}
  .volume .line{justify-content:space-evenly}
  .volume button{background:#ffffff16;border-radius:50%;width:2em;height:2em}
  .volume strong{min-width:3em;text-align:center}
  progress{display:block;width:100%;height:.55em;accent-color:currentColor;color:var(--highlight);flex:none}
  .limit{display:grid;gap:.28em}
  small{color:var(--secondary);font-size:.8em}
  input{height:1.1em;flex:none;accent-color:currentColor;color:var(--highlight)}
</style>
