<script lang="ts">
  import { onMount } from 'svelte'
  import { LayoutGrid, X, Plus, Check, CircleAlert, Pause, Play, SkipBack, SkipForward, LockKeyhole, House, Settings2, MoveDiagonal2 } from '@lucide/svelte'
  import Stocks from './Stocks.svelte'
  import { STOCKS } from './model'
  import Clock from './Clock.svelte'
  import GridLines from './GridLines.svelte'
  import {arrange, type Tracks} from './grid'
  import Home from './Home.svelte'
  import Photo from './Photo.svelte'
  import Backdrop from './backgrounds/Backdrop.svelte'
  import { connect, execute, api, openEditor, remote, type Snapshot, type Result } from './api'
  import PairDisplay from './PairDisplay.svelte'
  import { clone, icons, geometry, defaults, calibratedSize, screenKey, W,H, type Preview, type Rect } from './model'
  let deck = $state<Snapshot>()
  let lab = $state<Preview>()
  let studio:Window|null=null
  let panel=$state('general'), selected=$state(0), blocked=$state(false)
  let screen=$state('deck')
  let tab=$state(0)
  const tabNames=$derived(lab?.tabNames??[deck?.profile||'Main',...(deck?.tabs||[]).map(t=>t.profile)])
  const active=$derived(lab?.tab??(tab<tabNames.length?tab:0))
  const current=$derived(deck?.tabs?.[active-1]??deck)
  function chooseTab(i:number){
    screen='deck'
    if(lab)send({type:'tab',index:i})
    else tab=i
  }
  let online=$state(false), locked=$state(false), preview=$state(false)
  let pixels=$state(Number(localStorage.getItem('deck.ruler'))||200)
  let width=$state(window.innerWidth),height=$state(window.innerHeight)
  let preset=$state(screenKey(localStorage.getItem('deck.rulerDevice')))
  const target=$derived(calibratedSize(preset,pixels))
  const ratio=$derived(preview?target.ratio:67/40)
  const fit=$derived(Math.min(width,height*ratio))
  const size=$derived(preview?Math.min(fit,target.width):fit)
  const player=$derived(deck?.media)
  const songTitle=$derived(player?.title?.replace(/\s+[([](?:with |feat\.? |ft\.? |featuring ).+[)\]]$/i,'')||'No track playing')
  const playing=$derived(player?.playback==='playing')
  const display=$derived(lab?.display||current?.display||defaults())
  const wallpaper=$derived(lab?lab.display.wallpaper:deck?.display?.wallpaper)
  const artwork=$derived(!!wallpaper&&(wallpaper.mode!=='solid'||wallpaper.snow.enabled))
  const home=$derived(lab?.home||deck?.home)
  const buttons=$derived(lab?.slots||current?.slots||[])
  const count=$derived(buttons.length)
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
    if(lab?.edit)return
    if(lab?.test){
      show({id,run:0,status:lab.failure?'failed':'simulated'})
      return
    }
    if(lab?.pending.includes(id)){
      show({id,run:0,status:'failed',message:'Save changes first'})
      return
    }
    const f=feedback[id]
    try{
      if(command)await api('home/action','PUT',{command})
      else await execute(id,f?.status==='running'?f.run:undefined)
    }catch(e){show({id,run:0,status:'failed',message:e instanceof Error?e.message:'Failed'})}
  }
  function send(data:unknown){studio?.postMessage(clone(data),location.origin)}
  function settings(where:string,index=selected){
    selected=index;panel=where
    if(studio&&!studio.closed){send({type:'panel',panel,selected,tab:active});studio.focus();return}
    studio=openEditor()
    blocked=!studio
  }
  function receive(e:MessageEvent){
    if(e.origin!==location.origin||!studio||e.source!==studio)return
    const m=e.data
    if(m.type==='ready')send({type:'panel',panel,selected,tab:active})
    if(m.type==='calibrate'){
      pixels=m.pixels;preview=m.preview;preset=screenKey(m.preset)
      localStorage.setItem('deck.ruler',String(pixels))
      localStorage.setItem('deck.rulerDevice',preset)
    }
    if(m.type==='preview'){
      if(!m.value.edit||lab?.grid!==m.value.grid||lab?.display.free!==m.value.display.free){
        drag=undefined;interim=undefined
      }
      if(lab?.view!==m.value.view)screen=m.value.view
      lab=m.value;selected=m.value.selected;tab=m.value.tab
    }
    if(m.type==='close'){lab=undefined;drag=undefined;interim=undefined;studio=null}
  }
  let drag=$state.raw<{id:number,x:number,y:number,scaleX:number,scaleY:number,op:'move'|'nw'|'se',tiles:Rect[],pointer:number}>()
  let interim=$state.raw<Rect[]>()
  function changeTracks(tracks:Tracks){
    if(!lab?.grid)return
    const tiles=arrange(display.tiles,tracks)
    Object.assign(lab.display,tracks,{tiles})
    send({type:'tracks',...tracks,tiles})
  }
  function start(e:PointerEvent,index:number,op:'move'|'nw'|'se'){
    if(!lab?.edit||lab.grid||drag||e.button!==0)return
    e.preventDefault();e.stopPropagation()
    selected=index;send({type:'select',index})
    if(!lab.resize&&op!=='move')return
    const element=e.currentTarget as HTMLElement
    element.setPointerCapture(e.pointerId)
    const board=element.closest('.board')!.getBoundingClientRect()
    drag={id:index,x:e.clientX,y:e.clientY,scaleX:W/board.width,scaleY:H/board.height,op,tiles:clone(display.tiles),pointer:e.pointerId}
  }
  function move(e:PointerEvent){
    if(!drag||e.pointerId!==drag.pointer)return
    const {id,x,y,scaleX,scaleY,tiles,op}=drag
    interim=geometry(tiles,id,op,(e.clientX-x)*scaleX,(e.clientY-y)*scaleY,!display.free)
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
    const r=t.shape==='square'?0:t.shape==='round'?38:t.shape==='logo'?0:t.shape==='default'?display.radius:999
    let scale:number
    if(index===count){
      // Size from the actual content, including the second line in stacked mode.
      const stacked=display.clockStyle==='stacked'
      const width=stacked?(display.hideDate?200:318):display.twelveHour?378:324
      const height=(display.hideDial?0:220)+(stacked?188:104)+(display.hideDate?0:35)
      const circle=t.shape==='circle'&&t.surface!=='transparent'
      const fit=circle?Math.min(w,h)/Math.hypot(width,height):Math.min(w/width,h/height)
      scale=fit*((display.clockSize||100)/100)
    }else if(t.shape==='circle')scale=Math.min(index<count?1:2,Math.min(w,h)/(index<count?150:436))
    else scale=index<count?Math.min(1,w/165,h/133):Math.min(w/322,h/358)
    return 'left:'+t.x/W*100+'%;top:'+t.y/H*100+'%;width:'+t.width/W*100+'%;height:'+t.height/H*100+'%;--pad-gap:'+gap/40+'em;--curve:'+r/20+'em;--scale:'+scale+';--accent-tile:'+display.accent
  }
  onMount(()=>{
    const resize=()=>{
      width=window.visualViewport?.width??window.innerWidth;height=window.visualViewport?.height??window.innerHeight
      if(studio?.closed){studio=null;lab=undefined;drag=undefined;interim=undefined}
    }
    resize()
    window.addEventListener('resize',resize)
    window.addEventListener('focus',resize)
    window.visualViewport?.addEventListener('resize',resize)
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
    }
  })
</script>

<svelte:window onmessage={receive} onpointermove={move} onpointerup={end} onpointercancel={end} onkeydown={e=>{if(e.key==='Escape'){blocked=false;drag=undefined;interim=undefined}}}/>
{#if locked&&remote}
  <PairDisplay/>
{:else if locked||!deck}
  <section class="pair">
    {#if locked}<LockKeyhole/>{:else}<LayoutGrid/>{/if}
    <p>{locked?'Open the private link from the Macro Deck console on this PC.':'Connecting to the local deck…'}</p>
  </section>
{:else}
  <main class={{preview,artwork}} style:width={size+'px'} style:height={size/ratio+'px'} style:font-size={size/67+'px'}
    style:--tile-opacity={(wallpaper?.tileOpacity??100)+'%'}
    style:--highlight={display.accent} style:--bg={display.background} style:--pad={display.surface}
    style:--button-icon={display.iconSize/20+'em'} style:--button-label={display.fontSize/20+'em'}>
    {#if artwork&&wallpaper}<Backdrop options={wallpaper}/>{/if}
    <div class="floating-controls">
      <nav class="tabs" aria-label="Dashboard">
        {#each tabNames as name,i}
          <button aria-pressed={!isHome&&active===i} onclick={()=>chooseTab(i)}>{name}</button>
        {/each}
        {#if home?.enabled}<button class="home-tab" aria-label="Home" title="Home" aria-pressed={!!isHome} onclick={()=>screen='home'}><House/></button>{/if}
      </nav>
      {#if !remote}
        <div class="tools">
          <button title="Settings" aria-label="Settings" onclick={()=>settings('general')}><Settings2/></button>
        </div>
      {/if}
    </div>
    {#if isHome && home}
      <Home options={home} connection={deck.connection} {feedback} {online} {run}/>
    {:else}
      <div class={['board',{editing:lab?.edit,free:display.free}]}>
        {#each (interim||display.tiles) as t,i}
          {const b=$derived(buttons[i])}
          {const f=$derived(b?feedback[b.id]:null)}
          {const hide=$derived(i===count?display.hideClock:i===count+1?display.hideMedia:!b&&display.hideEmpty)}
          {#if (!hide||lab?.edit)&&!(display.free&&i<count&&!b)}
            {const floating=$derived(i===count&&t.surface==='transparent')}
            <div class={['tile',{selected:lab?.edit&&!lab.grid&&selected===i,hidden:hide,floating,circular:t.shape==='circle'&&!floating,logo:t.shape==='logo',bare:t.surface==='transparent'}]}
              data-slot={i} style={place(t,i)} style:--tile-surface={t.surface||undefined}>
              {#if i===count}
                <Clock options={display}/>
              {:else if i===count+1}
                <section class="media panel" aria-label="Spotify">
                  {#if player?.available&&player.artwork}<img class="cover" alt="" src={player.artwork}/>{/if}
                  <div class="song" aria-live="polite">
                    <strong title={player?.title}>{mediaResult&&failed(mediaResult)?mediaResult.message||message[mediaResult.status]:player?.available?songTitle:'No active session'}</strong>
                  </div>
                  <div class="transport">
                    <button disabled={!online||!player?.available||lab?.edit} aria-label="Previous track" onclick={()=>run('media:previous')}><SkipBack/></button>
                    <button class="primary" disabled={!online||!player?.available||lab?.edit} aria-label={playing?'Pause':'Play'} onclick={()=>run('media:toggle')}>{#if playing}<Pause/>{:else}<Play/>{/if}</button>
                    <button disabled={!online||!player?.available||lab?.edit} aria-label="Next track" onclick={()=>run('media:next')}><SkipForward/></button>
                  </div>
                </section>
              {:else if b?.id===STOCKS}
                <Stocks settings={lab?.markets??deck.markets} revision={deck.revision}/>
              {:else if b}
                {const Icon=$derived(icons[b.icon]||icons.app)}
                <button class={['pad',{bad:f&&failed(f),feedback:!!f}]} style:--accent={b.color}
                  data-id={b.id} disabled={!online||lab?.edit} onclick={()=>run(b.id)} aria-label={b.label}>
                  {#if f&&failed(f)}<CircleAlert/>{:else if f&&f.status!=='running'}<Check/>{:else if f}<X/>{:else if b.picture}<Photo picture={b.picture} full/>{:else}<Icon/>{/if}
                  {#if (!display.hideLabels&&t.shape!=='logo')||f}<span aria-live="polite">{f?f.message||message[f.status]:b.label}</span>{/if}
                </button>
              {:else if !remote}
                <button class="empty" aria-label={'Add button to slot '+(i+1)} onclick={()=>settings('buttons',i)}><Plus/></button>
              {/if}
              {#if lab?.edit&&!lab.grid}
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
        {#if lab?.edit&&lab.grid&&!display.free}
          <GridLines tracks={display} preview={v=>interim=v?arrange(display.tiles,v):undefined} commit={changeTracks}/>
        {/if}
      </div>
    {/if}
  </main>
  {#if blocked}<button class="warning" onclick={()=>blocked=false}>Allow pop-ups for Macro Deck, then open Settings again.</button>{/if}
  {#if preview && target.width>fit}<div class="warning">Scaled to fit · enlarge the window for physical size</div>{/if}
  {#if !online}<div class="warning" role="alert">Reconnecting…</div>{/if}
{/if}
