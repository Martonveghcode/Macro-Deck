<script lang="ts">
  import { onMount } from 'svelte'
  import { LayoutGrid, Maximize, Minimize, Ruler, X, Plus, Check, CircleAlert, FlaskConical, AudioLines, Pause, Play, SkipBack, SkipForward, LockKeyhole, House, Settings2, PencilRuler, MoveDiagonal2, Layers } from '@lucide/svelte'
  import Clock from './Clock.svelte'
  import Home from './Home.svelte'
  import Photo from './Photo.svelte'
  import { connect, execute, api, openEditor, type Snapshot, type Result } from './api'
  import { clone, icons, geometry, defaults, W,H, type Preview, type Rect } from './model'
  let deck = $state<Snapshot>()
  let lab = $state<Preview>()
  let studio:Window|null=null
  let panel=$state('general'), selected=$state(0), blocked=$state(false)
  let screen=$state('deck')
  let online=$state(false), locked=$state(false), full=$state(false), ruler=$state(false), preview=$state(false)
  let pixels=$state(Number(localStorage.getItem('deck.ruler'))||200)
  let width=$state(window.innerWidth),height=$state(window.innerHeight)
  const ratio=67/40,screenMM=8.7*25.4*67/Math.hypot(67,40)
  const target=$derived(pixels*screenMM/50)
  const fit=$derived(Math.min(width,height*ratio))
  const size=$derived(preview?Math.min(fit,target):fit)
  const player=$derived(deck?.media)
  const playing=$derived(player?.playback==='playing')
  const display=$derived(lab?.display||deck?.display||defaults())
  const home=$derived(lab?.home||deck?.home)
  const buttons=$derived(lab?.slots||deck?.slots||[])
  const isHome=$derived(screen==='home'&&home?.enabled)
  let feedback=$state<Record<string,Result>>({})
  const timers=new Map<string,ReturnType<typeof setTimeout>>()
  const message:Record<string,string>={simulated:'Dry run ✓',success:'Done',failed:'Failed',timeout:'Timed out',cancelled:'Cancelled',running:'Cancel'}
  const mediaResult=$derived(Object.values(feedback).find(f=>f.id.startsWith('media:')))
  const failed=(f:Result)=>f.status==='timeout'||f.status==='failed'
  function show(f:Result){
    clearTimeout(timers.get(f.id))
    feedback[f.id]=f
    if(f.status!=='running')timers.set(f.id,setTimeout(()=>{delete feedback[f.id];timers.delete(f.id)},1600))
  }
  async function run(id:string,command?:string){
    if(!online)return
    if(lab){
      if(!lab.edit||command)show({id,run:0,status:lab.failure?'failed':'simulated'})
      return
    }
    const f=feedback[id]
    try{
      if(command)await api('home/action','PUT',{command})
      else await execute(id,f?.status==='running'?f.run:undefined)
    }catch(e){show({id,run:0,status:'failed',message:e instanceof Error?e.message:'Failed'})}
  }
  async function fullscreen(){
    try{if(document.fullscreenElement)await document.exitFullscreen();else await document.documentElement.requestFullscreen()}catch{}
  }
  function send(data:unknown){studio?.postMessage(clone(data),location.origin)}
  function settings(where:string,index=selected){
    selected=index;panel=where
    if(studio&&!studio.closed){send({type:'panel',panel,selected});studio.focus();return}
    studio=openEditor()
    blocked=!studio
  }
  function receive(e:MessageEvent){
    if(e.origin!==location.origin||!studio||e.source!==studio)return
    const m=e.data
    if(m.type==='ready')send({type:'panel',panel,selected})
    if(m.type==='preview'){
      if(lab?.view!==m.value.view)screen=m.value.view
      lab=m.value;selected=m.value.selected
    }
    if(m.type==='close'){lab=undefined;drag=undefined;interim=undefined;studio=null}
  }
  let drag=$state.raw<{id:number,x:number,y:number,op:'move'|'nw'|'se',tiles:Rect[],pointer:number}>()
  let interim=$state.raw<Rect[]>()
  function start(e:PointerEvent,index:number,op:'move'|'nw'|'se'){
    if(!lab?.edit||drag||e.button!==0)return
    e.preventDefault();e.stopPropagation()
    selected=index;send({type:'select',index})
    if(!lab.resize&&op!=='move')return
    const element=e.currentTarget as HTMLElement
    element.setPointerCapture(e.pointerId)
    drag={id:index,x:e.clientX,y:e.clientY,op,tiles:clone(display.tiles),pointer:e.pointerId}
  }
  function move(e:PointerEvent){
    if(!drag||e.pointerId!==drag.pointer)return
    const {id,x,y,tiles,op}=drag
    interim=geometry(tiles,id,op,(e.clientX-x)*1340/size,(e.clientY-y)*1340/size,lab?.snap)
  }
  function end(e:PointerEvent){
    if(!drag||e.pointerId!==drag.pointer)return
    if(interim&&lab&&e.type!=='pointercancel'){
      lab.display.tiles=interim
      send({type:'tiles',index:drag.id,tiles:interim})
    }
    drag=undefined;interim=undefined
  }
  function place(t:Rect,index:number){
    const gap=display.gap
    const w=t.width-gap,h=t.height-gap
    const r=t.shape==='square'?0:t.shape==='round'?38:t.shape==='default'?display.radius:999
    const scale=t.shape==='circle'?Math.min(index<16?1:2,Math.min(w,h)/(index<16?150:index===16?440:372)):
      index<16?Math.min(1,w/165,h/133):index===16?Math.min(w/(display.twelveHour?370:310),h/(display.hideDial?180:365)):Math.min(w/322,h/273)
    return 'left:'+t.x/W*100+'%;top:'+t.y/H*100+'%;width:'+t.width/W*100+'%;height:'+t.height/H*100+'%;--pad-gap:'+gap/40+'em;--curve:'+r/20+'em;--scale:'+scale+';--accent-tile:'+display.accent
  }
  onMount(()=>{
    const resize=()=>{
      width=window.visualViewport?.width??window.innerWidth;height=window.visualViewport?.height??window.innerHeight
      full=!!document.fullscreenElement
      if(studio?.closed){studio=null;lab=undefined;interim=undefined}
    }
    resize()
    window.addEventListener('resize',resize)
    window.addEventListener('focus',resize)
    window.visualViewport?.addEventListener('resize',resize)
    document.addEventListener('fullscreenchange',resize)
    const close=connect(event=>{
      if(event.kind==='snapshot'){
        deck=event.data;online=true;feedback={}
        for(const f of Object.values(deck.results))if(f.status==='running')show(f)
      }else if(event.kind==='home'&&deck)deck.connection=event.data
      else if(event.kind==='media'&&deck)deck.media=event.data
      else if(event.kind==='result')show(event.data)
    },auth=>{online=false;locked=auth})
    return ()=>{
      close();timers.forEach(t=>clearTimeout(t))
      window.removeEventListener('resize',resize);window.removeEventListener('focus',resize)
      window.visualViewport?.removeEventListener('resize',resize)
      document.removeEventListener('fullscreenchange',resize)
    }
  })
</script>

<svelte:window onmessage={receive} onpointermove={move} onpointerup={end} onpointercancel={end} onkeydown={e=>{if(e.key==='Escape'){ruler=false;blocked=false;drag=undefined;interim=undefined}}}/>
{#if locked||!deck}
  <section class="pair">
    {#if locked}<LockKeyhole/>{:else}<LayoutGrid/>{/if}
    <h1>Macro Deck</h1>
    <p>{locked?'Open the private link from the Macro Deck console on this PC.':'Connecting to the local deck…'}</p>
  </section>
{:else}
  <main class={{preview}} style:width={size+'px'} style:height={size/ratio+'px'} style:font-size={size/67+'px'}
    style:--highlight={display.accent} style:--bg={display.background} style:--pad={display.surface}
    style:--button-icon={display.iconSize/20+'em'} style:--button-label={display.fontSize/20+'em'}>
    <header>
      <LayoutGrid class="brand"/><h1>Macro Deck</h1>
      <nav class="tabs" aria-label="Dashboard">
        <button aria-pressed={!isHome} onclick={()=>screen='deck'}><Layers/>{lab?.profile||deck.profile}</button>
        {#if home?.enabled}<button aria-pressed={!!isHome} onclick={()=>screen='home'}><House/>Home</button>{/if}
      </nav>
      <div class="tools">
        <div class={['connection',{offline:!online}]} role="status">
          {#if !online}Reconnecting
          {:else if lab}<span class="mode"><PencilRuler/>{lab.edit?'Editing':'Test mode'}</span>
          {:else if !deck.live}<span class="mode"><FlaskConical/>Dry run</span>
          {:else}<span class="live-badge">Live</span>{/if}
        </div>
        <button title="Calibrate display" aria-label="Calibrate display" aria-pressed={preview} onclick={()=>ruler=!ruler}><Ruler/></button>
        <button class="edit-tool" title="Edit the layout in a separate window" aria-label="Edit layout" onclick={()=>settings('layout')}><PencilRuler/><span>Edit UI</span></button>
        <button title="Settings" aria-label="Settings" onclick={()=>settings('general')}><Settings2/></button>
        {#if document.fullscreenEnabled}<button title="Toggle fullscreen" aria-label="Toggle fullscreen" onclick={fullscreen}>{#if full}<Minimize/>{:else}<Maximize/>{/if}</button>{/if}
      </div>
    </header>
    {#if isHome && home}
      <Home options={home} connection={deck.connection} {feedback} {online} {run} configure={()=>settings('home')}/>
    {:else}
      <div class={['board',{editing:lab?.edit,lines:lab?.grid&&lab.edit}]}>
        {#each (interim||display.tiles) as t,i}
          {const b=$derived(buttons[i])}
          {const f=$derived(b?feedback[b.id]:null)}
          {const hide=$derived(i===16?display.hideClock:i===17?display.hideMedia:!b&&display.hideEmpty)}
          {#if !hide||lab?.edit}
            <div class={['tile',{selected:lab?.edit&&selected===i,hidden:hide,circular:t.shape==='circle'}]} data-slot={i} style={place(t,i)}>
              {#if i===16}
                <Clock twelve={display.twelveHour} hideDial={display.hideDial}/>
              {:else if i===17}
                <section class="media panel" aria-label="Spotify">
                  <div class="source"><AudioLines/>Spotify</div>
                  <div class="song" aria-live="polite">
                    <strong>{mediaResult?mediaResult.message||message[mediaResult.status]:player?.available?player.title||'No track playing':'No active session'}</strong>
                    {#if player?.available}<span>{player.artist||player.playback}</span>{/if}
                  </div>
                  <div class="transport">
                    <button disabled={!online||!player?.available||lab?.edit} aria-label="Previous track" onclick={()=>run('media:previous')}><SkipBack/></button>
                    <button class="primary" disabled={!online||!player?.available||lab?.edit} aria-label={playing?'Pause':'Play'} onclick={()=>run('media:toggle')}>{#if playing}<Pause/>{:else}<Play/>{/if}</button>
                    <button disabled={!online||!player?.available||lab?.edit} aria-label="Next track" onclick={()=>run('media:next')}><SkipForward/></button>
                  </div>
                </section>
              {:else if b}
                {const Icon=$derived(icons[b.icon]||icons.app)}
                <button class={['pad',{bad:f&&failed(f),feedback:!!f}]} style:--accent={b.color}
                  data-id={b.id} disabled={!online||lab?.edit} onclick={()=>run(b.id)} aria-label={b.label}>
                  {#if f&&failed(f)}<CircleAlert/>{:else if f&&f.status!=='running'}<Check/>{:else if f}<X/>{:else if b.picture}<Photo picture={b.picture} full/>{:else}<Icon/>{/if}
                  {#if !display.hideLabels||f}<span aria-live="polite">{f?f.message||message[f.status]:b.label}</span>{/if}
                </button>
              {:else}
                <button class="empty" aria-label={'Add button to slot '+(i+1)} onclick={()=>settings('buttons',i)}><Plus/></button>
              {/if}
              {#if lab?.edit}
                <button class="move-zone" aria-label={'Move '+(b?.label||'widget '+(i+1))}
                  onpointerdown={e=>start(e,i,'move')} onclick={()=>{selected=i;send({type:'select',index:i})}}></button>
                {#if selected===i&&lab.resize}
                  <button class="grip nw" aria-label="Resize top left" onpointerdown={e=>start(e,i,'nw')}><MoveDiagonal2/></button>
                  <button class="grip se" aria-label="Resize bottom right" onpointerdown={e=>start(e,i,'se')}><MoveDiagonal2/></button>
                {/if}
              {/if}
            </div>
          {/if}
        {/each}
      </div>
    {/if}
  </main>
  {#if blocked}<button class="warning" onclick={()=>blocked=false}>Allow pop-ups for Macro Deck, then open Settings again.</button>{/if}
  {#if preview && target>fit}<div class="warning">Scaled to fit · enlarge the window for physical size</div>{/if}
  {#if ruler}
    <div class="shade">
      <div class="settings" role="dialog" aria-modal="true" aria-label="Display preview">
        <button class="close" aria-label="Close preview settings" onclick={()=>ruler=false}><X/></button>
        <h2>8.7″ display preview</h2>
        <p>Use a ruler to match the line to 50 mm. Recalibrate after changing monitor or zoom.</p>
        <div class="measure" style:width={pixels+'px'}>50 mm</div>
        <input aria-label="Ruler width" type="range" min="90" max="550" step="0.5" bind:value={pixels}/>
        <p>{Math.round(target)} × {Math.round(target/ratio)} CSS pixels {target>fit ? ' · Too large for this window' : ''}</p>
        <div class="choices">
          <button onclick={()=>{preview=false;ruler=false}}>Fit window</button>
          <button onclick={()=>{localStorage.setItem('deck.ruler',String(pixels));preview=true;ruler=false}}>Apply preview</button>
        </div>
      </div>
    </div>
  {/if}
{/if}
