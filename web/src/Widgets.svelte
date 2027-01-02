<script lang="ts">
  import ClockRSettings from './ClockRSettings.svelte'
  import {Timer,Play,Plus,ListChecks,ChartNoAxesCombined,Copy,Trash2,Move,Grid2X2,Rows3,Newspaper,RefreshCcw,Clock3,AudioLines,Monitor,Mic,Volume2,Battery,CalendarDays,ChartPie} from '@lucide/svelte'
  import {clone,overlap,W,H,type Deck,type Tab,type Widget,type Item,type Frame,type StockOptions} from './model'
  import NewsSettings from './NewsSettings.svelte'
  import Parts from './Parts.svelte'
  import DeviceSettings from './DeviceSettings.svelte'
  import {labels,newStocks,frameMinimum,fitFrame,occupied,position,widgetId,stockColumns,items,removeWidget,replacementFor,enabled,panel,floating,tightPanel,setFloating,fill,radius,title} from './widgets'
  import WidgetFrame from './WidgetFrame.svelte'
  import MarketSettings from './MarketSettings.svelte'
  import ClockSettings from './ClockSettings.svelte'
  let {deck=$bindable(),current=$bindable(),selected=$bindable()}:{deck:Deck,current:Tab,selected:string}=$props()
  const d=$derived(current.display)
  const list=$derived(items(d))
  const active=$derived(list.find(w=>w.id===selected)||list[0])
  const replacement=$derived(replacementFor(d,active.id))
  const frame=$derived(active.frame)
  const minimum=$derived(frameMinimum(active.kind))
  const style=$derived(panel(active))
  const blocks=$derived(occupied(current,replacement||active.id))
  const covered=$derived(blocks.some(b=>overlap(b,frame)))
  const mediaControls=[['previous','Previous track','#f0f6fc'],['next','Next track','#f0f6fc'],['play','Play / pause icon','#090e13'],['disc','Play button fill','#f8fafc']] as const
  const extras=['clockr','prompt','system','mic','volume','calendar','tasks','battery','usage'] as const
  const kinds=['clock','stocks','output','news',...extras] as const
  type Kind=typeof kinds[number]|'spotify'
  function add(kind:Kind){
    const id=widgetId()
    const frame=(width:number,height:number)=>position(current,width,height)
    switch(kind){
      case 'spotify':
      case 'clock':{
        const clock=kind==='clock'
        const i=d.tiles.length-(clock?2:1)
        if(d.tiles[i].hidden)d.tiles[i]={...frame(clock?300:290,clock?360:380),shape:'default'}
        if(clock)d.hideClock=false
        else d.hideMedia=false
        selected=clock?'@clock':'@spotify'
        return
      }
      case 'stocks':return append(newStocks(current))
      case 'output':return append({id,kind,frame:frame(540,400),title:'Output '+(list.filter(w=>w.kind==='output').length+1)})
      case 'news':{
        const output=d.widgets?.find(w=>w.kind==='output'&&!w.hidden)?.id
        return append({id,kind,frame:output?frame(220,64):frame(360,290),title:'Headlines',topic:'World news today',output})
      }
      case 'system':return append({id,kind,frame:frame(440,280),monitor:{metrics:['cpu','memory','gpu','vram','down','up'],seconds:2,history:45,columns:2,mode:'both'}})
      case 'mic':return append({id,kind,frame:frame(160,130)})
      case 'clockr':return append({id,kind,frame:frame(140,90),timerAction:'start'})
      case 'prompt':return append({id,kind,frame:frame(230,74)})
      case 'volume':return append({id,kind,frame:frame(270,120),step:5})
      case 'battery':return append({id,kind,frame:frame(310,210)})
      case 'usage':return append({id,kind,frame:frame(340,280),onlyOpen:true})
      case 'tasks':return append({id,kind,frame:frame(370,360)})
      case 'calendar':return append({id,kind,frame:frame(420,340),agenda:{range:'today',layout:'list',max:30}})
    }
  }
  const controlStyles=[["classic","Classic"],["circle","Circle"],["square","Square"],["glass","Glass"],["halo","Halo"],["satin","Satin"]] as const
  const icons={clockr:Timer,prompt:AudioLines,tasks:ListChecks,output:Newspaper,system:Monitor,mic:Mic,volume:Volume2,battery:Battery,calendar:CalendarDays,usage:ChartPie,clock:Clock3,spotify:AudioLines,news:Newspaper,stocks:ChartNoAxesCombined}
  function append(w:Widget){
    if(w.kind==='stocks')deck.markets??={symbols:[],minutes:30}
    d.widgets??=[]
    d.widgets.push(w)
    selected=w.id
  }
  function duplicate(w:Item){
    if(w.kind==='clock'||w.kind==='spotify')return
    const copy={...clone(w),id:widgetId(),frame:position(current,w.frame.width,w.frame.height)}
    if(copy.kind==='usage')delete copy.fallback
    append(copy)
  }
  function remove(){
    removeWidget(d,active)
    selected=items(d)[0]?.id||''
  }
  const otherWidgets=$derived([deck,...deck.tabs||[]].filter(t=>t.display!==d)
    .flatMap(t=>(t.display.widgets||[]).map(w=>({w,label:t.profile+' · '+title(w,items(t.display))}))))
  function chooseReplacement(owner:Item,value:string){
    if(value.startsWith('copy:')){
      const original=otherWidgets[Number(value.slice(5))]?.w
      if(!original)return
      const copy=clone(original)
      copy.id=widgetId()
      if(copy.kind==='news')delete copy.output
      if(copy.kind==='usage')delete copy.fallback
      append(copy)
      value=copy.id
    }
    const create=value.startsWith('new:')
    if(create){
      add(value.slice(4) as Kind)
      value=selected
    }
    const target=items(d).find(w=>w.id===value)
    if(target){
      if(target.kind==='clock')d.hideClock=false
      else panel(target).hidden=false
      if(create){
        const {x,y,height}=owner.frame
        Object.assign(target.frame,fitFrame({...target.frame,x,y:y+height-target.frame.height},frameMinimum(target.kind)))
      }
    }
    if(value){
      if(d.mediaFallback===value)delete d.mediaFallback
      for(const w of d.widgets||[])if(w.kind==='usage'&&w.fallback===value)delete w.fallback
    }
    if(owner.kind==='spotify')d.mediaFallback=value
    if(owner.kind==='usage')owner.fallback=value
  }
  function coordinate(f:Frame,key:keyof Frame){return key==='y'?H-f.y-f.height:f[key]}
  function setNumber(key:keyof Frame,e:Event){
    const input=e.currentTarget as HTMLInputElement
    const value=input.valueAsNumber
    if(Number.isFinite(value)){
      if(tightPanel(active)&&(key==='width'||key==='height')){
        const next=fitFrame({...frame,[key]:value},minimum)
        if(key==='height')frame.y+=frame.height-next.height
        frame[key]=next[key]
        input.value=String(frame[key])
        return
      }
      if(tightPanel(active)&&(key==='x'||key==='y')){
        if(key==='x')frame.x=Math.min(W-1,Math.max(0,Math.round(value)))
        else frame.y=H-frame.height-Math.min(H-1,Math.max(0,Math.round(value)))
        input.value=String(coordinate(frame,key))
        return
      }
      const next=fitFrame({...frame,[key]:value},minimum)
      if(key==='y'||key==='height')next.y=H-next.height-(key==='y'?next.y:coordinate(frame,'y'))
      Object.assign(frame,fitFrame(next,minimum))
    }
    input.value=String(coordinate(frame,key))
  }
  function fitClock(){
    const board=window.opener?.document.querySelector('.board')
    const clock=board?.querySelector('.clock')
    if(!clock)return
    const width=Math.max(...Array.from(clock.children,(child:Element)=>child.getBoundingClientRect().width))
    const inset=parseFloat(getComputedStyle(clock).paddingLeft)
    Object.assign(frame,fitFrame({...frame,width:Math.ceil((width+2*inset+4)*W/board.clientWidth)}))
  }
  function fitRows(s:StockOptions){
    const grid=s.view==='grid',rows=Math.ceil(s.symbols.length/stockColumns(s,frame.width))
    const both=s.symbols.some(k=>(s.metrics?.[k]||s.metric)==='both')
    const font=s.fontSize??(grid?24:17)
    const gap=s.gap??(grid?9:5)
    const height=grid?font*(both?3.15:2.3)+2*Math.min(.34*font,gap)+(s.valueGap??3)*(both?2:1):font*1.14
    Object.assign(frame,fitFrame({...frame,height:Math.ceil(height*rows+gap*(rows-1)+10)}))
  }
  function setView(s:StockOptions,grid:boolean){
    if(grid===(s.view==='grid'))return
    s.view=grid?'grid':'list'
    const width=grid?480:s.metric==='both'?250:180
    const height=Math.min(620,grid?Math.ceil(s.symbols.length/2)*126:s.symbols.length*40)
    const next=fitFrame({...frame,width,height})
    Object.assign(frame,blocks.some(b=>overlap(next,b))?position(current,width,height,active.id):next)
  }
</script>
{#snippet fallback(owner:Item,value:string|undefined)}
  <label>When {owner.kind==='spotify'?'Spotify':'Codex'} closes<select value={value||''} onchange={e=>chooseReplacement(owner,e.currentTarget.value)}>
    <option value="">Leave space empty</option>
    {#each list.filter(w=>w.kind!=='spotify'&&w.id!==owner.id&&(owner.kind==='spotify'||w.kind!=='usage')&&(!replacementFor(d,w.id)||w.id===value)) as w}
      <option value={w.id}>{title(w,list)}{w.kind==='news'?' · '+(w.title||w.topic):w.kind==='stocks'?' · '+w.stocks.symbols.slice(0,2).join(', '):''}</option>
    {/each}
    <optgroup label="Create a replacement">
      {#each kinds.filter(k=>k==='clock'?!list.some(w=>w.kind===k):k!=='usage'||owner.kind==='spotify') as kind}
        <option value={'new:'+kind}>New {labels[kind]}</option>
      {/each}
    </optgroup>
    {#if otherWidgets.length}
      <optgroup label="Copy from another tab">
        {#each otherWidgets as item,i}
          {#if owner.kind==='spotify'||item.w.kind!=='usage'}<option value={'copy:'+i}>{item.label}</option>{/if}
        {/each}
      </optgroup>
    {/if}
  </select></label>
  <small>Each widget keeps its own position and size. Select the replacement to preview and edit it.</small>
{/snippet}
<section class="box">
  <h3>{current.profile}</h3>
    <div class="add">
      {#if !list.some(w=>w.kind==='clock')}<button class="subtle" onclick={()=>add('clock')}><Clock3/>Add Clock</button>{/if}
      {#if !list.some(w=>w.kind==='spotify')}<button class="subtle" onclick={()=>add('spotify')}><AudioLines/>Add Spotify</button>{/if}
      <button class="subtle" onclick={()=>add('stocks')}><ChartNoAxesCombined/>Add stocks</button>
      <button class="subtle" onclick={()=>add('output')}><Newspaper/>Add output box</button>
      <button class="subtle" onclick={()=>add('news')}><Newspaper/>Add news button</button>
      {#each extras as kind}
        {const AddIcon=$derived(icons[kind])}
        <button class="subtle" onclick={()=>add(kind)}><AddIcon/>Add {labels[kind]}</button>
      {/each}
    </div>
  <div class="choices">
    {#each list as w (w.id)}
      {const Icon=$derived(icons[w.kind])}
      <button aria-pressed={active.id===w.id} aria-label={title(w,list)} onclick={()=>selected=w.id}>
        <Icon/><span>{title(w,list)}
          <small>{replacementFor(d,w.id)?(replacementFor(d,w.id)==='@spotify'?'Spotify off':'Codex off'):!enabled(d,w)?'Hidden':w.kind==='news'||w.kind==='output'?w.title||labels[w.kind]:w.kind==='stocks'?w.stocks.symbols.join(' · '):enabled(d,w)?'On':'Off'}</small>
        </span>
      </button>
    {/each}
  </div>
</section>
{#if active}
{#key active.id}
  <section class="box">
    <div class="row">
      <h3>{title(active,list)}</h3>
      <div class="row">
        {#if active.kind==='clock'&&!floating(active)&&!d.hideClock&&window.opener}<button class="plain" onclick={fitClock}>Fit clock width</button>{/if}
        {#if active.kind==='stocks'}<button class="plain" onclick={()=>active.kind==='stocks'&&fitRows(active.stocks)}>Fit rows</button>{/if}
        {#if active.kind!=='clock'&&active.kind!=='spotify'}<button class="small" title="Duplicate widget" aria-label="Duplicate widget" onclick={()=>duplicate(active)}><Copy/></button>{/if}
        <button class="small danger" title="Remove widget" aria-label="Remove widget" onclick={remove}><Trash2/></button>
      </div>
    </div>
    {#if active.kind==='clock'}
      {#if !replacement}<label class="switcher">Show clock<input type="checkbox" checked={!d.hideClock} onchange={e=>d.hideClock=!e.currentTarget.checked}/></label>{/if}
    {:else if active.kind==='spotify'}
      <label class="switcher">Show Spotify when open<input type="checkbox" checked={!d.hideMedia} onchange={e=>d.hideMedia=!e.currentTarget.checked}/></label>
      {#if !d.hideMedia}{@render fallback(active,d.mediaFallback)}{/if}
    {:else}
      {#if !replacement}<label class="switcher">Show widget<input type="checkbox" checked={!style.hidden} onchange={e=>style.hidden=!e.currentTarget.checked}/></label>{/if}
      {#if active.kind==='news'}
        <NewsSettings widget={active} widgets={d.widgets||[]}/>
      {:else if active.kind==='clockr'}
        <ClockRSettings w={active}/>
      {:else if active.kind==='prompt'}
        <small>Shows the latest prompt and its delivery or task status. Tap the widget to see the last ten prompts.</small>
        <button class="subtle" onclick={()=>window.open('/prompt/inbox','prompt-inbox','popup=yes,width=530,height=700')}>Open prompt inbox</button>
      {:else if active.kind==='output'}
        <label>Output name<input maxlength="80" bind:value={active.title}/></label>
        <small>Choose this box under Show answer in on any news button in this tab.</small>
      {:else if active.kind==='stocks'}
        {const s=$derived(active.stocks)}
        <div class="field-row">
          <div class="mode-group">
            <button aria-pressed={s.view==='list'} onclick={()=>setView(s,false)}><Rows3/>Compact</button>
            <button aria-pressed={s.view==='grid'} onclick={()=>setView(s,true)}><Grid2X2/>Grid</button>
          </div>
          <label>Default value<select bind:value={s.metric} aria-label="Quote value"><option value="change">Daily change %</option><option value="price">Price</option><option value="both">Price and %</option></select></label>
          {#if s.view==='grid'}
            <label>Columns<select aria-label="Columns" value={s.columns||0} onchange={e=>s.columns=Number(e.currentTarget.value)}>
              <option value={0}>Auto</option>
              {#each Array(10) as _,i}<option value={i+1}>{i+1}</option>{/each}
            </select></label>
          {/if}
        </div>
        <div class="field-row">
          <label>Stock spacing<input type="number" min="0" max="100" value={s.gap??(s.view==='grid'?9:5)} oninput={e=>s.gap=e.currentTarget.valueAsNumber||0}/></label>
          <label>Label &amp; value spacing<input type="number" min="0" max="100" value={s.valueGap??(s.view==='grid'?3:7)} oninput={e=>s.valueGap=e.currentTarget.valueAsNumber||0}/></label>
          <label>Text size<input type="number" min="10" max="64" value={s.fontSize??(s.view==='grid'?24:17)} onchange={e=>s.fontSize=e.currentTarget.valueAsNumber||17}/></label>
        </div>
      {:else}
        <DeviceSettings w={active}/>
        {#if active.kind==='usage'&&active.onlyOpen}{@render fallback(active,active.fallback)}{/if}
      {/if}
    {/if}
    {#if replacement||enabled(d,active)}
      <label class="switcher">Floating<input type="checkbox" checked={floating(active)} onchange={e=>setFloating(active,e.currentTarget.checked)}/></label>
      {#if !floating(active)}
        <div class="field-row">
          <label>Background<input type="color" value={fill(active)} oninput={e=>style.fill=e.currentTarget.value}/></label>
          <label>Opacity (%)<input type="number" min="0" max="100" value={style.opacity??(active.kind==='clock'||active.kind==='spotify'?deck.display.wallpaper?.tileOpacity:undefined)??100} oninput={e=>style.opacity=e.currentTarget.valueAsNumber||0}/></label>
          <label>Corner radius<input type="number" min="0" max="180" value={radius(active,d)} oninput={e=>style.radius=e.currentTarget.valueAsNumber||0}/></label>
        </div>
      {/if}
      <div class="field-row">
        {#each ['width','height','x','y'] as key}
          {const k=$derived(key as keyof Frame)}
          <label>{k[0].toUpperCase()+k.slice(1)}<input type="number" min={k==='width'?minimum.width:k==='height'?minimum.height:0} max={k==='width'?W:k==='height'?H:k==='x'?W-(tightPanel(active)?1:frame.width):H-(tightPanel(active)?1:frame.height)}
            value={coordinate(frame,k)} onchange={e=>setNumber(k,e)}/></label>
        {/each}
      </div>
      <div class="row sizes">
        {#each [['Small',240,150],['Medium',420,340],['Large',1100,520],['Strip',230,610]] as preset}
          <button class="plain" onclick={()=>Object.assign(frame,fitFrame({...frame,width:+preset[1],height:+preset[2]}))}>{preset[0]}</button>
        {/each}
      </div>
      <div class="field-row">
        <label>Inset<input type="number" min="0" max="80" bind:value={style.padding} placeholder="Auto"/></label>
        {#if active.kind!=='stocks'}<label>Content gap<input type="number" min="0" max="100" bind:value={style.gap} placeholder="Auto"/></label>{/if}
        <label>Align<select value={style.align||''} onchange={e=>style.align=e.currentTarget.value as typeof style.align}>
          <option value="">Default</option><option value="start">Start</option><option value="center">Center</option><option value="end">End</option>
        </select></label>
      </div>
      {#if active.kind==='spotify'||active.kind==='volume'||active.kind==='mic'}
        <fieldset>
          <legend>Control style</legend>
          <div class="styles">
            {#each controlStyles as [key,label]}
              <button class="subtle" aria-pressed={(style.controlStyle||'classic')===key} onclick={()=>style.controlStyle=key}>
                <span data-controls={key}><i>{#if active.kind==='volume'}<Plus/>{:else}<Play fill="currentColor"/>{/if}</i></span>
                {label}
              </button>
            {/each}
          </div>
        </fieldset>
      {/if}
      <Parts kind={active.kind} style={style} clock={active.kind==='clock'?d:undefined}/>
      <details>
        <summary><Move/> Position on dashboard</summary>
        <div class="map">
          {#each blocks as f}
            <i style:left={f.x/W*100+'%'} style:top={f.y/H*100+'%'} style:width={f.width/W*100+'%'} style:height={f.height/H*100+'%'}></i>
          {/each}
          <WidgetFrame {frame} kind={active.kind} edit selected label="preview" select={()=>{}} commit={f=>Object.assign(frame,f)}>
            <span>{title(active,list)}</span>
          </WidgetFrame>
        </div>
      </details>
      <small>X and Y measure from the dashboard’s bottom left to the widget’s bottom left. Drag the widget or its corners. Arrow keys move one step, Shift moves ten.</small>
      {#if covered}<small class="overlap">This widget overlaps another item.</small>{/if}
    {/if}
  </section>
  {#if active.kind==='stocks'}
    <MarketSettings bind:stocks={active.stocks}/>
    {#if deck.markets}
      <section class="box">
        <label>Refresh interval (minutes)<input type="number" min="5" max="1440" bind:value={deck.markets.minutes}/></label>
        <small>All watchlists share this interval. Yahoo Finance quotes may be delayed. An amber dot marks a stale value.</small>
      </section>
    {/if}
  {:else if active.kind==='clock'&&(!d.hideClock||replacement)}
    <ClockSettings display={d}/>
  {:else if active.kind==='spotify'&&!d.hideMedia}
    <section class="box">
      <div class="row"><h3>Media controls</h3>
        <button class="plain" onclick={()=>delete d.mediaColors}><RefreshCcw/>Reset colors</button>
      </div>
      <div class="field-row">
        {#each mediaControls as [key,name,initial]}
          <label>{name}<input type="color" value={d.mediaColors?.[key]||initial} oninput={e=>{
            d.mediaColors??={}
            d.mediaColors[key]=e.currentTarget.value
          }}/></label>
        {/each}
      </div>
    </section>
  {/if}
{/key}
{/if}
<style>
  fieldset{margin:0;padding:0;border:none;min-width:0}
  legend{margin-bottom:8px;font-size:13px;font-weight:600}
  .styles{display:grid;grid-template-columns:repeat(auto-fit,minmax(78px,1fr));gap:6px}
  .styles button{display:grid;gap:7px;justify-items:center;padding:10px 0;font-size:12px}
  .styles button[aria-pressed=true]{border-color:var(--highlight);background:var(--selection)}
  .styles i{display:grid;place-items:center;width:2.5em;height:2.5em;color:var(--text)}
  .add,.sizes{display:flex;flex-wrap:wrap;gap:6px;justify-content:start}
  .add button{font-size:13px;padding:6px 10px}
  .choices{display:flex;gap:8px;flex-wrap:wrap}
  .choices button{padding:9px 10px;border:1px solid var(--line);background:var(--bg);text-align:left;flex:1;justify-content:start;min-width:116px}
  .choices span{min-width:0}
  .choices small{max-width:95px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
  .choices button[aria-pressed=true]{color:var(--highlight);border-color:var(--highlight);background:var(--selection)}
  .mode-group button{padding:0 12px}
  .map{margin:14px 5px 5px;position:relative;aspect-ratio:1294/692;background:var(--bg);outline:1px solid var(--line)}
  .map i{position:absolute;background:var(--control);border:2px solid var(--bg);border-radius:8px}
  .map span{display:grid;place-items:center;height:100%;background:#388bfd35;overflow:hidden}
  summary :global(svg){vertical-align:middle}
  .overlap{color:var(--warning)}
</style>
