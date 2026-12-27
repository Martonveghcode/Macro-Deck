<script lang="ts">
  import {ChartNoAxesCombined,Copy,Trash2,Move,Grid2X2,Rows3,Newspaper,RefreshCcw,Clock3,AudioLines,Monitor,Mic,Volume2,Battery,CalendarDays,ChartPie} from '@lucide/svelte'
  import {clone,overlap,W,H,type Deck,type Tab,type Widget,type Item,type Frame,type StockOptions} from './model'
  import Parts from './Parts.svelte'
  import DeviceSettings from './DeviceSettings.svelte'
  import {labels,newStocks,fitFrame,occupied,position,widgetId,stockColumns,items,placement,enabled,panel,floating,setFloating,fill,radius,title} from './widgets'
  import WidgetFrame from './WidgetFrame.svelte'
  import MarketSettings from './MarketSettings.svelte'
  import ClockSettings from './ClockSettings.svelte'
  let {deck=$bindable(),current=$bindable(),selected=$bindable()}:{deck:Deck,current:Tab,selected:string}=$props()
  const d=$derived(current.display)
  const list=$derived(items(d))
  const active=$derived(list.find(w=>w.id===selected)||list[0])
  const replacement=$derived(!d.hideMedia&&active.id===d.mediaFallback)
  const frame=$derived(placement(d,active))
  const style=$derived(panel(active))
  const blocks=$derived(occupied(current,replacement?'@spotify':active.id))
  const covered=$derived(blocks.some(b=>overlap(b,frame)))
  const mediaControls=[['previous','Previous track','#f0f6fc'],['next','Next track','#f0f6fc'],['play','Play / pause icon','#090e13'],['disc','Play button fill','#f8fafc']] as const
  const extras=['system','mic','volume','calendar','battery','usage'] as const
  function add(kind:typeof extras[number]){
    const id=widgetId()
    const frame=(width:number,height:number)=>position(current,width,height)
    switch(kind){
      case 'system':return append({id,kind,frame:frame(440,280),monitor:{metrics:['cpu','memory','gpu','vram','down','up'],seconds:2,history:45,columns:2,mode:'both'}})
      case 'mic':return append({id,kind,frame:frame(160,130)})
      case 'volume':return append({id,kind,frame:frame(270,120),step:5})
      case 'battery':return append({id,kind,frame:frame(310,210)})
      case 'usage':return append({id,kind,frame:frame(340,280),onlyOpen:true})
      case 'calendar':return append({id,kind,frame:frame(420,340),agenda:{range:'today',layout:'list',max:30}})
    }
  }
  const icons={system:Monitor,mic:Mic,volume:Volume2,battery:Battery,calendar:CalendarDays,usage:ChartPie,clock:Clock3,spotify:AudioLines,news:Newspaper,stocks:ChartNoAxesCombined}
  function append(w:Widget){
    if(w.kind==='stocks')deck.markets??={symbols:[],minutes:30}
    d.widgets??=[]
    d.widgets.push(w)
    selected=w.id
  }
  function duplicate(w:Item){
    if(w.kind!=='clock'&&w.kind!=='spotify')append({...clone(w),id:widgetId(),frame:position(current,w.frame.width,w.frame.height)})
  }
  function remove(){
    if(d.mediaFallback===active.id)delete d.mediaFallback
    d.widgets=d.widgets?.filter(item=>item.id!==active.id)
    selected=d.widgets?.[0]?.id||'@clock'
  }
  function setNumber(key:keyof Frame,e:Event){
    const input=e.currentTarget as HTMLInputElement
    if(Number.isFinite(input.valueAsNumber))Object.assign(frame,fitFrame({...frame,[key]:input.valueAsNumber}))
    input.value=String(frame[key])
  }
  function fitRows(s:StockOptions){
    const grid=s.view==='grid',rows=Math.ceil(s.symbols.length/stockColumns(s,frame.width))
    const both=s.symbols.some(k=>(s.metrics?.[k]||s.metric)==='both')
    const font=s.fontSize??(grid?24:17)
    const gap=s.gap??(grid?9:5)
    const height=grid?font*((both?3.15:2.3)+(floating(active)?0:.7))+(s.valueGap??3)*(both?2:1):font*1.14
    Object.assign(frame,fitFrame({...frame,height:Math.ceil(height*rows+gap*(rows-1)+10)}))
  }
  function setView(s:StockOptions,grid:boolean){
    if(grid===(s.view==='grid'))return
    s.view=grid?'grid':'list'
    if(replacement)return
    const width=grid?480:s.metric==='both'?250:180
    const height=Math.min(620,grid?Math.ceil(s.symbols.length/2)*126:s.symbols.length*40)
    const next=fitFrame({...frame,width,height})
    Object.assign(frame,blocks.some(b=>overlap(next,b))?position(current,width,height,active.id):next)
  }
</script>
<section class="box">
  <h3>{current.profile}</h3>
    <div class="add">
      <button class="subtle" onclick={()=>append(newStocks(current))}><ChartNoAxesCombined/>Add stocks</button>
      <button class="subtle" onclick={()=>append({id:widgetId(),kind:'news',frame:position(current,360,290),topic:'World news today'})}><Newspaper/>Add news</button>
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
          <small>{!enabled(d,w)&&w.id!==d.mediaFallback?'Hidden':!d.hideMedia&&d.mediaFallback===w.id?'Spotify off':w.kind==='news'?w.topic:w.kind==='stocks'?w.stocks.symbols.join(' · '):enabled(d,w)?'On':'Off'}</small>
        </span>
      </button>
    {/each}
  </div>
</section>
{#key active.id}
  <section class="box">
    {#if active.kind==='clock'}
      {#if replacement}<h3>Clock</h3><small>Shown when Spotify closes. Change the replacement under Spotify to use the clock independently.</small>
      {:else}<label class="switcher">Show clock<input type="checkbox" checked={!d.hideClock} onchange={e=>d.hideClock=!e.currentTarget.checked}/></label>{/if}
    {:else if active.kind==='spotify'}
      <label class="switcher">Show Spotify when open<input type="checkbox" checked={!d.hideMedia} onchange={e=>d.hideMedia=!e.currentTarget.checked}/></label>
      {#if !d.hideMedia}
        <label>When Spotify closes<select value={d.mediaFallback||''} onchange={e=>{d.mediaFallback=e.currentTarget.value;const fallback=d.widgets?.find(v=>v.id===d.mediaFallback);if(fallback)fallback.hidden=false}}>
          <option value="">Leave space empty</option>
          {#each list.filter(w=>w.kind!=='spotify') as w}
            <option value={w.id}>{title(w,list)}{w.kind==='news'?' · '+w.topic:w.kind==='stocks'?' · '+w.stocks.symbols.slice(0,2).join(', '):''}</option>
          {/each}
        </select></label>
        <small>The replacement shares Spotify’s position and only appears when its window is closed. Select a widget above to preview it.</small>
      {/if}
    {:else}
      <div class="row">
        <h3>{title(active,list)}</h3>
        <div class="row">
          {#if active.kind==='stocks'}<button class="plain" onclick={()=>active.kind==='stocks'&&fitRows(active.stocks)}>Fit rows</button>{/if}
          <button class="small" title="Duplicate widget" aria-label="Duplicate widget" onclick={()=>duplicate(active)}><Copy/></button>
          <button class="small danger" title="Remove widget" aria-label="Remove widget" onclick={remove}><Trash2/></button>
        </div>
      </div>
      {#if !replacement}<label class="switcher">Show widget<input type="checkbox" checked={!style.hidden} onchange={e=>style.hidden=!e.currentTarget.checked}/></label>{/if}
      {#if active.kind==='news'}
        <label>News topic<input maxlength="180" placeholder="What should Luna look up?" bind:value={active.topic}/></label>
        <small>Save and close settings, then tap the card to run a quick web search with GPT-6 Luna. Each search uses your signed-in Codex account.</small>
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
          <label>{k[0].toUpperCase()+k.slice(1)}<input type="number" min={k==='width'?120:k==='height'?40:0} max={k==='width'?W:k==='height'?H:k==='x'?W-frame.width:H-frame.height}
            value={frame[k]} onchange={e=>setNumber(k,e)}/></label>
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
      <Parts kind={active.kind} style={style}/>
      <details>
        <summary><Move/> Position on dashboard</summary>
        <div class="map">
          {#each blocks as f}
            <i style:left={f.x/W*100+'%'} style:top={f.y/H*100+'%'} style:width={f.width/W*100+'%'} style:height={f.height/H*100+'%'}></i>
          {/each}
          <WidgetFrame {frame} edit selected label="preview" select={()=>{}} commit={f=>Object.assign(frame,f)}>
            <span>{title(active,list)}</span>
          </WidgetFrame>
        </div>
      </details>
      <small>{replacement?'Position and size are shared with Spotify. ':''}Drag the widget or its corners. Arrow keys move one step, Shift moves ten.</small>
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
<style>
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
