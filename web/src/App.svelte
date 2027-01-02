<script lang="ts">
  import { onMount } from 'svelte'
  import { LayoutGrid, X, Plus, Check, CircleAlert, Pause, Play, SkipBack, SkipForward, LockKeyhole, House, Settings2, MoveDiagonal2 } from '@lucide/svelte'
  import Device from './Device.svelte'
  import Glyph from './Glyph.svelte'
  import {part,spacing,dayChoice} from './design'
  import Tasks from './Tasks.svelte'
  import ClockR from './ClockR.svelte'
  import PromptStatus from './PromptStatus.svelte'
  import {items,visible,floating,tightPanel,fill,panel as widgetStyle,radius,title} from './widgets'
  import Stocks from './Stocks.svelte'
  import { STOCKS,overlap } from './model'
  import WidgetFrame from './WidgetFrame.svelte'
  import {afterVisible} from './widgetPoll'
  import {watchQuotes} from './quotes.svelte'
  import {animatePress} from './press'
  import Clock from './Clock.svelte'
  import GridLines from './GridLines.svelte'
  import {arrange, type Tracks} from './grid'
  import Home from './Home.svelte'
  import Photo from './Photo.svelte'
  import Backdrop from './backgrounds/Background.svelte'
  import { connect, execute, api, openEditor, remote, type Snapshot, type Result } from './api'
  import PairDisplay from './PairDisplay.svelte'
  import { clone, icons, geometry, defaults, calibratedSize, screenKey, W,H, type Preview, type Rect,type Frame,type Item } from './model'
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
  let online=$state(false), locked=$state(false), preview=$state(false), widescreen=$state(false)
  let pixels=$state(Number(localStorage.getItem('deck.ruler'))||200)
  let width=$state(window.innerWidth),height=$state(window.innerHeight)
  let preset=$state(screenKey(localStorage.getItem('deck.rulerDevice')))
  const target=$derived(calibratedSize(preset,pixels))
  const ratio=$derived(widescreen?16/9:preview?target.ratio:67/40)
  const fit=$derived(Math.min(width,height*ratio))
  const size=$derived(widescreen?fit:preview?Math.min(fit,target.width):fit)
  let awake=$state(!document.hidden)
  let liveMedia=$state<Snapshot['media']>()
  const home=$derived(lab?.home||deck?.home)
  const isHome=$derived(screen==='home'&&home?.enabled)
  const player=$derived(liveMedia)
  const songTitle=$derived(player?.title?.replace(/\s+[([](?:with |feat\.? |ft\.? |featuring ).+[)\]]$/i,'')||'No track playing')
  const playing=$derived(player?.playback==='playing')
  $effect(()=>{
    const state=player?.playback
    if(player?.open||state)window.dispatchEvent(new Event('deck-playback'))
  })
  const display=$derived(lab?.display||current?.display||defaults())
  const list=$derived(items(display))
  const arranging=$derived(!!lab?.widgetEdit||!!lab?.edit&&!lab?.grid)
  let usageOpen=$state(true)
  const widgets=$derived(!awake||isHome?[]:visible(display,player?.open??player?.available,lab?.widgetEdit?lab.widgetId:undefined,arranging||usageOpen))
  const chrome=$derived(display.chrome)
  const watchMedia=$derived(!!deck&&awake&&!isHome&&!display.hideMedia&&!display.tiles.at(-1)?.hidden)
  $effect(()=>{
    if(!watchMedia){liveMedia=undefined;return}
    return afterVisible(()=>connect(event=>{if(event.kind==='media')liveMedia=event.data},()=>{
      liveMedia={open:false,available:false,title:'',artist:'',playback:''}
    },'media'))
  })
  let now=$state(new Date())
  $effect(()=>{
    if(!awake)return
    const timed=base?.scenes?.length&&base.rotation==='interval'
    const interval=timed?(base.every||60)*1000:0
    const daily=base?.rotation==='daily'||[deck,...deck?.tabs||[]].some(t=>t?.display?.switchAt?.length)
    if(!timed&&!daily)return
    let timer:ReturnType<typeof setTimeout>
    function tick(){
      now=new Date()
      const at=Date.now()
      const nextScene=interval?interval-at%interval:Infinity
      const nextMinute=daily?60000-at%60000:Infinity
      timer=setTimeout(tick,Math.min(nextScene,nextMinute)+5)
    }
    tick()
    return ()=>clearTimeout(timer)
  })
  let lastSwitch=''
  $effect(()=>{
    if(!deck||lab)return
    const rules=[deck,...deck.tabs||[]].flatMap((t,i)=>(t.display?.switchAt||[]).map(at=>({at,i})))
    const rule=dayChoice(rules,r=>r.at,now)
    if(!rule){lastSwitch='';return}
    const [hour,minute]=rule.at.split(':').map(Number)
    const at=new Date(now)
    at.setHours(hour,minute,0,0)
    if(at>now)at.setDate(at.getDate()-1)
    const key=at.getTime()+'-'+rule.i
    if(key!==lastSwitch){lastSwitch=key;tab=rule.i;screen='deck'}
  })
  const base=$derived(lab?lab.display.wallpaper:deck?.display?.wallpaper)
  const scene=$derived.by(()=>{
    if(lab?.backgroundEdit||!base?.scenes?.length)return
    if(base.rotation==='daily')return dayChoice(base.scenes,s=>s.at,now)
    if(base.rotation==='interval')return base.scenes[Math.floor(+now/1000/(base.every||60))%base.scenes.length]
  })
  const wallpaper=$derived(scene&&base?{...scene.options,fade:base.fade,zoom:base.zoom,zoomSeconds:base.zoomSeconds}:base)
  const artwork=$derived(!!wallpaper&&(!!scene||wallpaper.mode!=='solid'||wallpaper.snow.enabled))
  const buttons=$derived(display.noGrid?[]:lab?.slots||current?.slots||[])
  const count=$derived(buttons.length)
  const emptyTab=$derived(!buttons.some(Boolean))
  const legacy=$derived((lab?.markets??deck?.markets)?.symbols||[])
  const savedSymbols=$derived.by(()=>{
    if(!deck)return new Set<string>()
    const symbols=new Set<string>()
    for(const t of [deck,...(deck.tabs||[])]){
      for(const w of t.display?.widgets||[])if(w.kind==='stocks')for(const s of w.stocks.symbols)symbols.add(s)
      if(t.slots.some(b=>b?.id===STOCKS))for(const s of deck.markets?.symbols||[])symbols.add(s)
    }
    return symbols
  })
  const feedKey=$derived.by(()=>{
    if(!awake||isHome||!deck)return ''
    const symbols=new Set(widgets.flatMap(w=>w.kind==='stocks'?w.stocks.symbols:[]))
    if(buttons.some((b,i)=>b?.id===STOCKS&&display.tiles[i]&&!display.tiles[i].hidden))for(const s of legacy)symbols.add(s)
    const requested=[...symbols].filter(s=>savedSymbols.has(s)).sort()
    return requested.length?[deck.revision,...requested].join(','):''
  })
  const feed=watchQuotes(()=>feedKey)
  const pressEffect=$derived((lab?lab.pressEffect:deck?.pressEffect)||'press')
  const mediaColors=$derived(display.mediaColors)
  let feedback=$state<Record<string,Result>>({})
  const timers=new Map<string,ReturnType<typeof setTimeout>>()
  const message:Record<string,string>={simulated:'Dry run ✓',success:'',failed:'Failed',timeout:'Timed out',cancelled:'Cancelled',running:'Cancel'}
  const mediaResult=$derived(Object.values(feedback).find(f=>f.id.startsWith('media:')))
  const failed=(f:Result)=>f.status==='timeout'||f.status==='failed'
  function show(f:Result){
    clearTimeout(timers.get(f.id))
    feedback[f.id]=f
    if(f.status!=='running')timers.set(f.id,setTimeout(()=>{delete feedback[f.id];timers.delete(f.id)},1600))
  }
  async function run(id:string,command?:string){
    if(!online)return
    if(lab?.edit||lab?.widgetEdit)return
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
      pixels=m.pixels;preview=m.preview;widescreen=false;preset=screenKey(m.preset)
      localStorage.setItem('deck.ruler',String(pixels))
      localStorage.setItem('deck.rulerDevice',preset)
    }
    if(m.type==='widescreen'){preview=true;widescreen=true}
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
    if(!lab||!arranging||drag||e.button!==0)return
    e.preventDefault();e.stopPropagation()
    selected=index;send({type:'select',index})
    if(!lab.resize&&op!=='move')return
    const element=e.currentTarget as HTMLElement
    element.focus({preventScroll:true})
    element.setPointerCapture(e.pointerId)
    const board=element.closest('.shortcuts')!.getBoundingClientRect()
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
  function place(t:Rect){
    const gap=display.gap
    const w=t.width-gap,h=t.height-gap
    const r=t.radius??(t.shape==='square'?0:t.shape==='round'?38:t.shape==='logo'?0:t.shape==='default'?display.radius:999)
    const scale=t.shape==='circle'?Math.min(1,Math.min(w,h)/150):Math.min(1,w/165,h/133)
    return 'left:'+t.x/W*100+'%;top:'+t.y/H*100+'%;width:'+t.width/W*100+'%;height:'+t.height/H*100+'%;--pad-gap:'+gap/40+'em;--curve:'+r/20+'em;--scale:'+scale+';--accent-tile:'+display.accent
  }
  function widgetScale(w:Item,f:Frame,windowWidth:number,windowHeight:number){
    const width=f.width*(preview?size:windowWidth)/W
    const height=f.height*(preview?size/ratio:windowHeight)/H
    const unit=size/67
    if(w.kind==='spotify')return Math.min(width/12,height/(player?.artwork&&!widgetStyle(w).parts?.cover?.hidden?18.5:7.8))/unit
    const stacked=display.clockStyle==='stacked'
    const cw=display.hideTime?(display.hideDate?220:230):stacked?(display.hideDate?200:318):display.twelveHour?378:324
    const ch=(display.hideDial?0:220)+(display.hideTime?0:stacked?188:104)+(display.hideDate?0:35)
    return 20/unit*Math.min(width/cw,height/Math.max(1,ch))*(display.clockSize||100)/100
  }
  onMount(()=>{
    const tick=()=>{awake=!document.hidden;if(awake)now=new Date()}
    document.addEventListener('visibilitychange',tick)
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
      else if(event.kind==='media'&&watchMedia)liveMedia=event.data
      else if(event.kind==='result')show(event.data)
    },auth=>{online=false;locked=auth})
    return ()=>{
      document.removeEventListener('visibilitychange',tick)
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
    <p>{locked?'Open the dashboard from the Macro Deck tray icon on this PC.':'Connecting to the local deck…'}</p>
  </section>
{:else}
  <main class={{preview,artwork}} style:width={(preview?size:width)+'px'} style:height={(preview?size/ratio:height)+'px'} style:font-size={size/67+'px'}
    style:--tile-opacity={(wallpaper?.tileOpacity??100)+'%'}
    style:--highlight={display.accent} style:--bg={scene?.color||display.background} style:--pad={display.surface}
    style:--button-icon={display.iconSize/20+'em'} style:--button-label={display.fontSize/20+'em'}>
    {#if artwork&&wallpaper}
      {#key scene}<Backdrop options={wallpaper} color={scene?.color} duration={scene?Math.min(base?.fade??1,base?.rotation==='interval'?base.every||60:30)*1000:0}/>{/key}
    {/if}
    <div class="floating-controls">
      <nav class="tabs" aria-label="Dashboard">
        {#each tabNames as name,i}
          <button style={part(chrome,'tabs')} aria-pressed={!isHome&&active===i} onclick={()=>chooseTab(i)}>{name}</button>
        {/each}
        {#if home?.enabled}<button style={part(chrome,'home')} class="home-tab"  aria-label="Home" title="Home" aria-pressed={!!isHome} onclick={()=>screen='home'}><Glyph value={chrome?.parts?.home}><House/></Glyph></button>{/if}
      </nav>
      {#if !remote}
        <div class="tools">
          <button style={part(chrome,'settings')} title="Settings"  aria-label="Settings" onclick={()=>settings('general')}><Glyph value={chrome?.parts?.settings}><Settings2/></Glyph></button>
        </div>
      {/if}
    </div>
    {#if isHome && home}
      <Home {chrome} options={home} connection={deck.connection} {feedback} {online} {run}/>
    {:else}
      <div class={['board',{editing:arranging||lab?.edit,free:display.free}]}>
        <div class="shortcuts">
        {#each (interim||display.tiles).slice(0,count) as t,i}
          {const b=$derived(buttons[i])}
          {const f=$derived(b?feedback[b.id]:null)}
          {const hide=$derived(t.hidden||!b&&(emptyTab&&!arranging||display.hideEmpty||chrome?.parts?.empty?.hidden||widgets.some(w=>overlap(w.frame,t))))}
          {#if (!hide||lab?.edit)&&!(display.free&&i<count&&!b)}
            <div class={['tile',{customFill:t.opacity!=null,selected:lab?.edit&&!lab.grid&&selected===i,hidden:hide,circular:t.shape==='circle',logo:t.shape==='logo',bare:t.surface==='transparent'}]}
              data-slot={i} style={place(t)} style:--tile-opacity={t.opacity!=null?t.opacity+'%':undefined} style:--tile-surface={t.surface||undefined}>
              {#if b?.id===STOCKS}
                <Stocks options={{symbols:legacy,metric:t.width>=400?'both':'change',view:t.width>=400?'grid':'list'}} frame={t} {feed}/>
              {:else if b}
                {const Icon=$derived(icons[b.icon]||icons.app)}
                <button style={spacing(t)} class={['pad',{bad:f&&failed(f),feedback:!!f}]} style:--accent={b.color}
                  data-id={b.id} disabled={!online||lab?.edit||lab?.widgetEdit} aria-label={b.label}
                  onpointerdown={e=>{if(e.button===0)animatePress(e.currentTarget,b.pressEffect||pressEffect)}}
                  onclick={e=>{if(!e.detail)animatePress(e.currentTarget,b.pressEffect||pressEffect);run(b.id)}}>
                  {#if f&&failed(f)}<CircleAlert style={part(t,'feedback')}/>
                  {:else if f&&f.status!=='running'}<Check style={part(t,'feedback')}/>
                  {:else if f}<X style={part(t,'feedback')}/>
                  {:else if b.glyph&&!b.picture}<svg style={part(t,'icon')} viewBox="0 0 24 24" fill="currentColor"><path d={b.glyph}/></svg>
                  {:else if b.picture}<Photo style={part(t,'icon')} picture={b.picture} full/>
                  {:else}<Icon style={part(t,'icon')}/>{/if}
                  {#if f?.status!=='success'&&((!display.hideLabels&&t.shape!=='logo')||f)}<span style={part(t,f?'feedback':'label')} aria-live="polite">{f?f.message||message[f.status]:b.label}</span>{/if}
                </button>
              {:else if !remote&&!lab?.widgetEdit}
                <button style={part(chrome,'empty')} class="empty"  aria-label={'Add button to slot '+(i+1)} onclick={()=>settings('buttons',i)}><Plus/></button>
              {/if}
              {#if arranging}
                <button class="move-zone" aria-label={'Move '+(b?.label||'widget '+(i+1))}
                  onkeydown={e=>{if(e.key==='Delete')send({type:'clearSlot',index:i})}} onpointerdown={e=>start(e,i,'move')} onclick={()=>{selected=i;send({type:'select',index:i})}}></button>
                {#if selected===i&&lab?.resize&&lab.edit}
                  <button class="grip nw" aria-label="Resize top left" onpointerdown={e=>start(e,i,'nw')}><MoveDiagonal2/></button>
                  <button class="grip se" aria-label="Resize bottom right" onpointerdown={e=>start(e,i,'se')}><MoveDiagonal2/></button>
                {/if}
              {/if}
            </div>
          {/if}
        {/each}
        {#if lab?.edit&&lab.grid&&!display.free&&!display.noGrid}
          <GridLines tracks={display} preview={v=>interim=v?arrange(display.tiles,v):undefined} commit={changeTracks}/>
        {/if}
        </div>
        {#each widgets as w (active+':'+w.id)}
          {const host=$derived(w.frame)}
          {const bare=$derived(floating(w))}
          {const builtin=$derived(w.kind==='clock'||w.kind==='spotify')}
          <WidgetFrame kind={w.kind} tight={tightPanel(w)} frame={host} edit={arranging} selected={!!lab?.widgetEdit&&lab.widgetId===w.id} passive={!arranging&&(lab?.edit||w.kind==='clock')}
            remove={()=>send({type:'widget',id:w.id,tab:active,remove:true})} label={title(w,list).toLowerCase()} select={()=>send({type:'widget',id:w.id,tab:active})}
            commit={frame=>{Object.assign(host,frame);send({type:'widget',id:w.id,tab:active,frame})}}>
            {#snippet children(frame)}
              {const skin=$derived(widgetStyle(w))}
              <div class={['widget-body',{bare,builtin,floating:bare}]}
                style:--widget-fill={fill(w)} style:--widget-opacity={(widgetStyle(w).opacity??(builtin&&artwork?wallpaper?.tileOpacity:undefined)??100)+'%'}
                style:--widget-radius={radius(w,display)/20+'em'}
                style:--scale={builtin?widgetScale(w,frame,width,height):1}>
                {#if w.kind==='stocks'}
                  <Stocks style={skin} options={w.stocks} {frame} {feed} transparent={bare}/>
                {:else if w.kind==='news'||w.kind==='output'}
                  {#await import('./News.svelte') then {default:News}}
                  <News widget={w} widgets={display.widgets||[]} tab={active} disabled={!online||!!lab?.edit||!!lab?.widgetEdit}
                    test={!!lab?.test||!deck?.live} saved={!!current?.display?.widgets?.some(i=>i.kind==='news'&&w.kind==='news'&&i.id===w.id&&i.topic===w.topic&&i.model===w.model&&i.output===w.output&&i.hideSources===w.hideSources&&i.siteCount===w.siteCount)}/>
                  {/await}
                {:else if w.kind==='clockr'}
                  <ClockR {w} {frame} tab={active} disabled={!online||!!lab?.edit||!!lab?.widgetEdit} test={!!lab?.test||!deck?.live}/>
                {:else if w.kind==='prompt'}
                  <PromptStatus {w} {frame}/>
                {:else if w.kind==='tasks'}
                  <Tasks {w} disabled={!online||!!lab?.edit||!!lab?.widgetEdit} test={!!lab?.test||!deck?.live}/>
                {:else if w.kind==='clock'}
                  <Clock options={display} style={skin}/>
                {:else if w.kind==='spotify'}
                <section style={spacing(skin)} class="media panel"  aria-label="Spotify">
                  {#if player?.available&&player.artwork}<img style={part(skin,'cover')} class="cover"  alt="" src={player.artwork}/>{/if}
                  <div class="song" aria-live="polite">
                    <strong style={(!player?.artwork||skin.parts?.cover?.hidden)&&skin.parts?.title?.hidden&&(!player?.artist||skin.parts?.artist?.hidden)&&skin.parts?.previous?.hidden&&skin.parts?.play?.hidden&&skin.parts?.next?.hidden?'':part(skin,'title')} title={player?.title}>{mediaResult&&failed(mediaResult)?mediaResult.message||message[mediaResult.status]:player?.title?songTitle:player?.available?'No track playing':player?.open?'Start playback in Spotify':'Open Spotify to play music'}</strong>
                    {#if player?.artist}<span style={part(skin,'artist')}>{player.artist}</span>{/if}
                  </div>
                  <div data-controls={skin.controlStyle} class="transport" style:--skip-back={mediaColors?.previous} style:--skip-forward={mediaColors?.next}
                    style:--play={mediaColors?.play} style:--disc={mediaColors?.disc}>
                    <button disabled={!online||!player?.available||lab?.edit||lab?.widgetEdit} style={part(skin,'previous')} aria-label="Previous track"  onclick={()=>run('media:previous')}><Glyph value={skin.parts?.previous}><SkipBack/></Glyph></button>
                    <button style={part(skin,'play')+(playing?';'+part(skin,'pause'):'')} class="primary"   disabled={!online||!player?.available||lab?.edit||lab?.widgetEdit} aria-label={playing?'Pause':'Play'} onclick={()=>run('media:toggle')}><Glyph value={playing&&skin.parts?.pause?.glyph?skin.parts.pause:skin.parts?.play}>{#if playing}<Pause/>{:else}<Play/>{/if}</Glyph></button>
                    <button disabled={!online||!player?.available||lab?.edit||lab?.widgetEdit} style={part(skin,'next')} aria-label="Next track"  onclick={()=>run('media:next')}><Glyph value={skin.parts?.next}><SkipForward/></Glyph></button>
                  </div>
                </section>
                {:else}
                  <Device {w} onUsage={open=>usageOpen=open} edit={arranging} disabled={!online||!!lab?.edit||!!lab?.widgetEdit} test={!!lab?.test||!deck?.live}/>
                {/if}
              </div>
            {/snippet}
          </WidgetFrame>
        {/each}
      </div>
    {/if}
  </main>
  {#if blocked}<button class="warning" onclick={()=>blocked=false}>Allow pop-ups for Macro Deck, then open Settings again.</button>{/if}
  {#if preview && !widescreen && target.width>fit}<div class="warning">Scaled to fit · enlarge the window for physical size</div>{/if}
  {#if !online}<div class="warning" role="alert">Reconnecting…</div>{/if}
{/if}
