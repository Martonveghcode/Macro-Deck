<script lang="ts">
  import {onMount} from 'svelte'
  import {PanelsTopLeft,ChartNoAxesCombined} from '@lucide/svelte'
  import Tabs from './Tabs.svelte'
  import Widgets from './Widgets.svelte'
  import {upgradeWidgets,items,removeWidget} from './widgets'
  import {effects,animatePress} from './press'
  import type {Tab} from './model'
  import {LayoutGrid,SlidersHorizontal,Shapes,Palette,House,X,Check,Undo2,Redo2,RefreshCcw,Plus,
    AppWindow,Globe,Folder,Type,Trash2,ArrowRightLeft,PencilRuler,
    ChevronRight,MousePointer2,Save,Image} from '@lucide/svelte'
  import {api,connect} from './api'
  import {at,clone,defaults,geometry,icons,project,type Display,type Deck,type Settings,type Macro,type Connection} from './model'
  import {resizeGrid,setFree} from './grid'
  import Parts from './Parts.svelte'
  import TileStyle from './TileStyle.svelte'
  import GridSettings from './GridSettings.svelte'
  import Calibration from './Calibration.svelte'
  import BackgroundSettings from './backgrounds/BackgroundSettings.svelte'
  import {heatNoiseDefaults,wallpaperDefaults,type PhotoSource} from './backgrounds/options'
  import HomeSettings from './HomeSettings.svelte'
  import DisplayAccess from './DisplayAccess.svelte'
  import ActionPicker from './ActionPicker.svelte'
  import IconEditor from './IconEditor.svelte'
  import Photo from './Photo.svelte'
  import './studio.css'

  let info=$state<Settings>(),draft=$state<Deck>()
  let tab=$state(0),widgetId=$state('')
  const current=$derived((draft?.tabs?.[tab-1]??draft) as Tab)
  const tabNames=$derived(draft?[draft.profile,...(draft.tabs||[]).map(t=>t.profile)]:[])
  function selectTab(i:number){
    tab=i>=0&&i<tabNames.length?i:0
    moving=false;selected=0;widgetId='';grid=false;error=''
  }
  let connection=$state<Connection>({status:'connecting',devices:[]})
  let base=$state(''),page=$state('general'),selected=$state(0),saved=$state(''),error=$state('')
  let edit=$state(true),resize=$state(true),grid=$state(false),failure=$state(false)
  let saving=$state(false),picking=$state(false),moving=$state(false)
  let before=$state<string[]>([]),after=$state<string[]>([])
  let last='',lastChange=0
  let discarded=false
  const menu=[
    {id:'general',name:'General',icon:SlidersHorizontal},
    {id:'tabs',name:'Tabs',icon:PanelsTopLeft},
    {id:'buttons',name:'Buttons',icon:LayoutGrid},
    {id:'layout',name:'Layout',icon:PencilRuler},
    {id:'widgets',name:'Widgets',icon:ChartNoAxesCombined},
    {id:'style',name:'Appearance',icon:Palette},
    {id:'background',name:'Background',icon:Image},
    {id:'home',name:'Home Assistant',icon:House}
  ]
  const apps=[['OpenAI.Codex_2p2nqsd0c76g0!App','ChatGPT'],['SpotifyAB.SpotifyMusic_zpdnekdrzrea0!Spotify','Spotify']]
  const types=[{id:'store-app',name:'Store app',icon:AppWindow,symbol:'app'},{id:'website',name:'Website',icon:Globe,symbol:'globe'},{id:'executable',name:'Windows app (.exe)',icon:AppWindow,symbol:'app'},
    {id:'file',name:'File',icon:Folder,symbol:'folder'},{id:'text',name:'Text',icon:Type,symbol:'text'},{id:'home',name:'Home Assistant',icon:House,symbol:'home'}]
  const dirty=$derived(!!draft&&JSON.stringify(draft)!==base)
  const macro=$derived(draft?.macros.find(m=>m.id===current?.slots[selected]))
  const tile=$derived(current?.display.tiles[selected])
  const buttons=$derived(draft?project(draft,current.slots):[])
  const count=$derived(buttons.length)
  const label=$derived(macro?.label||'Slot '+(selected+1))
  const savedDeck=$derived(base?JSON.parse(base) as Deck:undefined)
  const pending=$derived(draft?.macros.filter(m=>{
    const old=savedDeck?.macros.find(prev=>prev.id===m.id)
    return !old||old.action.type!==m.action.type||old.action.value!==m.action.value||old.label!==m.label
  }).map(m=>m.id)||[])
  const attached=!!window.opener
  const post=(data:unknown)=>{if(window.opener&&!window.opener.closed)window.opener.postMessage(clone(data),location.origin)}
  function go(where:string){
    page=where;moving=false;error='';saved=''
    grid=false;edit=true
    if(where==='buttons'&&selected>=count)selected=0
    const area=document.querySelector('.studio-content')
    if(area)area.scrollTop=0
  }
  function receive(e:MessageEvent){
    if(e.origin!==location.origin||!e.source||e.source!==window.opener||!draft)return
    const m=e.data
    if(m.type==='panel'){selectTab(m.tab??0);selected=m.selected;go(m.panel)}
    if(m.type==='tab')selectTab(m.index)
    if(m.type==='clearSlot'&&['layout','buttons','widgets'].includes(page)&&current.slots[m.index]){
      current.slots[m.index]=''
      current.display.tiles[m.index]=at({x:0,y:0,width:0,height:0,shape:'default'},current.display.tiles[m.index])
    }
    if(m.type==='widget'&&['layout','buttons','widgets'].includes(page)&&tab===m.tab){
      const widget=items(current.display).find(w=>w.id===m.id)
      if(widget){
        if(m.remove){
          removeWidget(current.display,widget)
          return
        }
        if(page!=='widgets')go('widgets')
        widgetId=m.id
        if(m.frame)Object.assign(widget.frame,m.frame)
      }
    }
    if(m.type==='select'){
      if(page==='buttons'&&m.index<count)choose(m.index)
      else{selected=m.index;if(page!=='layout')go('layout')}
    }
    if(m.type==='tiles'&&m.tiles.length===count+2){selected=m.index;current.display.tiles=m.tiles}
    if(m.type==='tracks'&&grid&&m.tiles.length===count+2){
      Object.assign(current.display,{columns:m.columns,rows:m.rows,tiles:m.tiles})
    }
  }
  function track(snapshot:string){
    if(last&&last!==snapshot){
      const now=Date.now()
      if(now-lastChange>300||last===base){before=[...before.slice(-29),last]}
      lastChange=now;after=[];saved=''
    }
    last=snapshot
  }
  function undo(redo=false){
    const stack=redo?after:before
    const value=stack.pop()
    if(!value)return
    const other=redo?before:after
    other.push(last);last=value;lastChange=0;draft=JSON.parse(value)
  }
  $effect(()=>{
    if(!draft)return
    if(tab>=tabNames.length)selectTab(0)
    if(selected>=count)selected=0
    if(current.display.free||current.display.noGrid)grid=false
    const list=items(current.display)
    if(!list.some(w=>w.id===widgetId))widgetId=list[0]?.id||''
    track(JSON.stringify(draft))
    post({type:'preview',value:{tab,tabNames,backgroundEdit:page==='background',widgetEdit:page==='widgets',widgetId,pressEffect:draft.pressEffect,markets:draft.markets,profile:current.profile,display:{...current.display,wallpaper:draft.display.wallpaper},home:draft.home,slots:buttons,
      selected,pending,edit:page==='buttons'||(page==='layout'&&edit),resize,
      grid:page==='layout'&&edit&&grid&&!current.display.free,test:page==='background'||(page==='layout'&&!edit)||(!draft.live&&!!savedDeck?.live),
      failure,view:page==='home'?'home':'deck'}})
  })
  function choose(i:number){
    if(!draft)return
    if(moving&&selected<count&&i<count){
      const ids=current.slots
      ;[ids[selected],ids[i]]=[ids[i],ids[selected]]
      const a=current.display.tiles[selected],b=current.display.tiles[i]
      current.display.tiles[selected]=at(b,a)
      current.display.tiles[i]=at(a,b)
    }
    selected=i;moving=false
  }
  function add(kind:string){
    if(!draft||selected>=count)return
    const type=types.find(t=>t.id===kind)!
    const id='button-'+crypto.randomUUID().slice(0,12)
    draft.macros.push({id,label:type.name,icon:type.symbol,color:current.display.accent,action:{type:kind,value:kind==='store-app'?apps[0][0]:kind==='home'?'preset/0':''}})
    current.slots[selected]=id
  }
  function remove(m:Macro){
    if(!draft||!confirm('Remove “'+m.label+'” from this tab? You can undo before saving.'))return
    if(tile)current.display.tiles[selected]=at({x:0,y:0,width:0,height:0,shape:'default'},tile)
    current.slots[selected]=''
    if(![draft,...(draft.tabs||[])].some(t=>t.slots.includes(m.id)))draft.macros=draft.macros.filter(x=>x.id!==m.id)
  }
  function changeType(m:Macro,id:string){
    m.action={type:id,value:id==='store-app'?apps[0][0]:id==='home'?'preset/0':''}
    m.icon=types.find(t=>t.id===id)!.symbol
  }
  async function pick(m:Macro){
    picking=true;error=''
    const kind=m.action.type
    try{
      const data=await api<{value:string}>('pick/'+kind,'POST')
      if(data.value&&m.action.type===kind){
        m.action.value=data.value
        if(m.label==='Windows app (.exe)'||m.label==='File')m.label=(data.value.split('\\').pop()||'File').replace(/\.exe$/i,'').slice(0,24)
      }
    }catch(e){error=(e as Error).message}
    finally{picking=false}
  }
  async function pickPhoto(kind:'image'|'folder'){
    picking=true;error=''
    try{
      const source=await api<PhotoSource|null>('pick/'+kind,'POST')
      if(source&&draft?.display.wallpaper){
        draft.display.wallpaper[kind]=source
        draft.display.wallpaper.mode=kind
      }
    }catch(e){error=(e as Error).message}
    finally{picking=false}
  }
  function changeSize(axis:'width'|'height',value:number){
    if(!draft||!tile||!value)return
    const w=axis==='width', diff=value-tile[axis]
    const anchor=(w?tile.x+tile.width===1294:tile.y+tile.height===692)?'nw':'se'
    const delta=anchor==='nw'?-diff:diff
    current.display.tiles=geometry(current.display.tiles,selected,anchor,w?delta:0,w?0:delta,!current.display.free,1)
  }
  function applyGrid(cols:number,rows:number,reset=false){
    if(!draft)return
    const id=current.slots[selected]
    if(!resizeGrid(current,cols,rows,reset))return
    selected=id?current.slots.indexOf(id):0
  }
  function resetStyle(d:Display){
    const base=defaults()
    for(const key of ['accent','surface','radius','gap','iconSize','fontSize','hideLabels','hideEmpty'] as const)Object.assign(d,{[key]:base[key]})
  }
  async function save(){
    if(!info||!draft||saving)return
    error='';saved=''
    const data=clone(draft)
    const missing=data.macros.find(m=>!m.label.trim()||!m.action.value.trim())
    if(missing){error='Complete the label and target for '+(missing.label||'the selected button')+'.';return}
    const headers:Record<string,string>={'If-Match':String(info.revision)}
    if(data.live&&!JSON.parse(base).live){
      if(!confirm('Enable real Windows launches, clicking and pasting, audio, Spotify controls, on-demand Codex searches and Home Assistant actions when you save?'))return
      headers['X-Enable-Live']='confirmed'
    }
    saving=true
    try{
      const result=await api<{revision:number}>('settings','PUT',data,headers)
      info.revision=result.revision;base=JSON.stringify(data)
      saved=info.deck.port!==data.port?'Saved. Restart to change the port.':'Saved on this PC'
      before=[];after=[]
    }catch(e){error=(e as Error).message}
    finally{saving=false}
  }
  function closeStudio(){
    if(dirty&&!confirm('Discard unsaved changes and close settings?'))return
    discarded=true
    post({type:'close'})
    if(attached)window.close()
    else location.assign('/')
  }
  function leaving(e:BeforeUnloadEvent){if(dirty&&!discarded){e.preventDefault();e.returnValue=''}}
  onMount(()=>{
    document.title='Settings · Macro Deck'
    const close=connect(event=>{
      if(event.kind==='snapshot')connection=event.data.connection||connection
      if(event.kind==='home')connection=event.data
    },locked=>{if(locked)error='Reopen Settings from the current dashboard.'})
    api<Settings>('settings').then(res=>{
      info=res
      res.deck.home.names??={}
      const wallpaper=res.deck.display.wallpaper??=wallpaperDefaults()
      wallpaper.heat.noise??=heatNoiseDefaults.noise
      wallpaper.heat.echoNoise??=heatNoiseDefaults.echoNoise
      for(const t of [res.deck,...res.deck.tabs||[]])t.display.chrome??={}
      upgradeWidgets(res.deck)
      draft=clone(res.deck);base=JSON.stringify(draft);last=base
      post({type:'ready'})
    }).catch(e=>error=e.message)
    return close
  })
</script>
<svelte:window onmessage={receive} onpagehide={()=>post({type:'close'})} onbeforeunload={leaving}/>
<div class="studio">
  <header>
    <LayoutGrid class="brand"/><h1>Settings</h1>
    <div class="right">
      <button class="small" title="Undo" aria-label="Undo" disabled={!before.length} onclick={()=>undo()}><Undo2/></button>
      <button class="small" title="Redo" aria-label="Redo" disabled={!after.length} onclick={()=>undo(true)}><Redo2/></button>
      <button class="small" aria-label="Close settings" onclick={closeStudio}><X/></button>
    </div>
  </header>
  <div class="studio-body">
    <nav>
      {#each menu as item}
        <button aria-current={page===item.id?'page':undefined} onclick={()=>go(item.id)}><item.icon/>{item.name}</button>
      {/each}
    </nav>
    <div class="studio-content">
      {#if info&&draft}
        <h2>{menu.find(m=>m.id===page)?.name}</h2>
        {#if tabNames.length>1&&page!=='tabs'&&page!=='general'}
          <label>Editing tab<select value={tab} onchange={e=>selectTab(Number(e.currentTarget.value))}>
            {#each tabNames as name,i}<option value={i}>{name}</option>{/each}
          </select></label>
        {/if}
        {#if attached&&(page==='widgets'||page==='layout'&&edit&&!grid)}
          <small>Select a shortcut or widget on the dashboard to edit it. Drag to move, use the corners to resize or press Delete to remove.</small>
        {/if}
        {#if page==='tabs'}
          <Tabs bind:deck={draft} {tab} select={selectTab}/>
        {:else if page==='general'}
          <section class="box">
            <label class="switcher"><span>Enable live actions<small>Off simulates all actions.</small></span><input type="checkbox" disabled={info.dev} bind:checked={draft.live}/></label>
          </section>
          {#if !info.dev}<DisplayAccess/>{/if}
          <h3>Local server</h3>
          <section class="box">
            <div class="field-row">
              <label>Port<input type="number" min="1024" max="65535" bind:value={draft.port}/></label>
              <label>Parallel actions<input type="number" min="1" max="8" bind:value={draft.workers}/></label>
              <label>Timeout (ms)<input type="number" min="100" max="30000" step="100" bind:value={draft.timeoutMs}/></label>
            </div>
            <small>Restart to apply a new port.</small>
            <details><summary>Profile location</summary><small class="path">{info.path}</small></details>
          </section>
        {:else if page==='widgets'}
          <Widgets bind:deck={draft} {current} bind:selected={widgetId}/>
        {:else if page==='home'}
          <HomeSettings chrome={current.display.chrome} bind:home={draft.home} {connection} server={info.server}/>
        {:else if page==='background'&&draft.display.wallpaper}
          <BackgroundSettings bind:w={draft.display.wallpaper} bind:base={current.display.background} {picking} {pickPhoto}/>
        {:else if page==='layout'||page==='buttons'}
          {#if page==='layout'}
            <div class="layout-options">
              <div class="mode-group">
                <button aria-pressed={edit} onclick={()=>edit=true}><PencilRuler/>Arrange</button>
                <button aria-pressed={!edit} onclick={()=>{edit=false;grid=false}}><MousePointer2/>Test taps</button>
              </div>
              {#if edit}
                <div class="options">
                  <label><input type="checkbox" checked={!current.display.noGrid} onchange={e=>current!.display.noGrid=!e.currentTarget.checked}/>Shortcut grid</label>
                  {#if !current.display.noGrid}
                  <label><input type="checkbox" bind:checked={resize} disabled={grid}/>Touch resize</label>
                  <label><input type="checkbox" checked={!current.display.free} onchange={e=>setFree(current!.display,!e.currentTarget.checked)}/>Snap to grid</label>
                  <button class="subtle" disabled={current.display.free} aria-pressed={grid} onclick={()=>grid=!grid}><LayoutGrid/>{grid?'Done editing grid':'Edit grid'}</button>
                  {/if}
                </div>
              {:else}
                <label class="switcher">Simulate a failed action<input type="checkbox" bind:checked={failure}/></label>
              {/if}
            </div>
            {#if grid}
              {#key current.display.columns.length+'x'+current.display.rows.length}
                <GridSettings display={current.display} minimum={current.slots.filter(Boolean).length} apply={applyGrid}/>
              {/key}
            {/if}
          {/if}
          {#if current.display.noGrid}
            <small>This tab only shows widgets. Enable the shortcut grid to use buttons again.</small>
            <button class="subtle" onclick={()=>current!.display.noGrid=false}>Enable shortcut grid</button>
          {:else}
          <div class="mini" style:--cols={current.display.columns.length} aria-label="Select a slot">
            {#each buttons as b,i}
              {const Icon=$derived(b?icons[b.icon]:Plus)}
              <button class={{chosen:i===selected,unused:!b}} aria-label={'Slot '+(i+1)} onclick={()=>choose(i)}>
                {#if b?.picture}<Photo picture={b.picture}/>{:else if b?.glyph}<svg viewBox="0 0 24 24" fill={b.color}><path d={b.glyph}/></svg>{:else}<Icon color={b?.color||'#7b8490'}/>{/if}<span>{b?.label||'Add'}</span>
              </button>
            {/each}
          </div>
          {#if page==='buttons'}
            <div class="row"><h3>Slot {selected+1}</h3>
              {#if macro}<button class="subtle" onclick={()=>moving=!moving}><ArrowRightLeft/>{moving?'Choose destination':'Move button'}</button>{/if}
            </div>
            {#if macro}
              <section class="box button-editor">
                <div class="field-row">
                  <label>Label<input aria-label="Button label" maxlength="24" bind:value={macro.label}/></label>
                  <label>Action<select value={macro.action.type} onchange={e=>changeType(macro!,e.currentTarget.value)}>
                    {#each types as kind}<option value={kind.id}>{kind.name}</option>{/each}
                  </select></label>
                </div>
                {#if macro.action.type==='website'}
                  <label>Website address<input type="url" placeholder="https://example.com" bind:value={macro.action.value}/></label>
                {:else if macro.action.type==='store-app'}
                  <label>Store app<select bind:value={macro.action.value}>{#each apps as [value,name]}<option {value}>{name}</option>{/each}</select></label>
                {:else if macro.action.type==='text'}
                  <label>Text to paste<textarea rows="3" maxlength="8192" bind:value={macro.action.value}></textarea></label>
                  <p>Hover your PC mouse over a text field until you see the I-beam, then tap the shortcut on the deck. It clicks there and pastes with Ctrl+V. This replaces the clipboard. Saved text is unencrypted.</p>
                {:else if macro.action.type==='home'}
                  <ActionPicker bind:value={macro.action.value} home={draft.home} devices={connection.devices||[]} allowPresets/>
                {:else}
                  <button disabled={picking} class="subtle" onclick={()=>pick(macro!)}><Folder/>{picking?'Choose a file in Windows…':macro.action.type==='file'?'Choose file':'Choose .exe'}</button>
                  <small class="path">{macro.action.value||'No file selected'}</small>
                {/if}
                <div class="field-row">
                  <label>Shortcut animation<select value={macro.pressEffect||''} onchange={e=>macro!.pressEffect=e.currentTarget.value}>
                    <option value="">Use global setting</option>
                    {#each effects as effect}<option value={effect}>{effect[0].toUpperCase()+effect.slice(1)}</option>{/each}
                  </select></label>
                  <button class="subtle" onclick={e=>animatePress(e.currentTarget,macro?.pressEffect||draft?.pressEffect||'press')}>Preview tap</button>
                </div>
                {#key macro.id}
                  <IconEditor {macro} images={draft.images||{}}/>
                {/key}
                <div class="row">
                  <button class="plain" onclick={()=>go('layout')}><Shapes/>Size & shape</button>
                  <button class="plain danger" onclick={()=>remove(macro!)}><Trash2/>Remove</button>
                </div>
              </section>
            {:else}
              <section class="box add-options">
                {#each types as type}<button class="link-row" onclick={()=>add(type.id)}><type.icon/>{type.name}<Plus/></button>{/each}
                {#each draft.macros.filter(m=>!current?.slots.includes(m.id)) as available}
                  <button class="link-row" onclick={()=>current!.slots[selected]=available.id}>{available.label}<Plus/></button>
                {/each}
              </section>
            {/if}
          {:else if tile}
            <section class="box">
              <div class="row"><h3>{label}</h3>
                <button class="plain" onclick={()=>applyGrid(current!.display.columns.length,current!.display.rows.length,true)}><RefreshCcw/>Reset layout</button>
                {#if selected<count}<button class="plain" onclick={()=>go('buttons')}>Edit button<ChevronRight/></button>{/if}
              </div>
              <div class="field-row">
                <label>Width<input type="number" min="100" max="1294" value={tile.width} onchange={e=>changeSize('width',e.currentTarget.valueAsNumber)}/></label>
                <label>Height<input type="number" min="84" max="692" value={tile.height} onchange={e=>changeSize('height',e.currentTarget.valueAsNumber)}/></label>
              </div>
              {#key selected}
                <label class="switcher">Show shortcut<input type="checkbox" checked={!tile.hidden} onchange={e=>tile!.hidden=!e.currentTarget.checked}/></label>
                <TileStyle bind:tile={current.display.tiles[selected]} theme={current.display.surface}/>
                <div class="field-row">
                  {#if tile.surface!=='transparent'}<label>Opacity (%)<input type="number" min="0" max="100" placeholder="Auto" bind:value={tile.opacity}/></label>
                  <label>Corner radius<input type="number" min="0" max="180" placeholder="Auto" bind:value={tile.radius}/></label>{/if}
                  <label>Inset<input type="number" min="0" max="100" placeholder="Auto" bind:value={tile.padding}/></label>
                  <label>Content gap<input type="number" min="0" max="100" placeholder="Auto" bind:value={tile.gap}/></label>
                </div>
                <Parts kind="button" style={tile}/>
              {/key}
            </section>
          {/if}
        {/if}
        {:else if page==='style'}
          <section class="box">
            <div class="field-row">
              <label>Accent<input type="color" bind:value={current.display.accent}/></label>
              <label>Buttons<input type="color" bind:value={current.display.surface}/></label>
            </div>
            {#each [['radius','Corners',0,80],['gap','Spacing',0,32],['iconSize','Icon size',22,80],['fontSize','Label size',12,32]] as control}
              {const key=$derived(control[0] as 'radius'|'gap'|'iconSize'|'fontSize')}
              <label class="slider"><span>{control[1]}</span><input type="range" min={Number(control[2])} max={Number(control[3])} bind:value={current.display[key]}/><output>{current.display[key]}</output></label>
            {/each}
            <label class="switcher">Show button labels<input type="checkbox" checked={!current.display.hideLabels} onchange={e=>current!.display.hideLabels=!e.currentTarget.checked}/></label>
            <label class="switcher">Show empty slots<input type="checkbox" checked={!current.display.hideEmpty} onchange={e=>current!.display.hideEmpty=!e.currentTarget.checked}/></label>
            {#if current.display.chrome}<Parts kind="dashboard" style={current.display.chrome}/>{/if}
          </section>
          <section class="box">
            <h3>Shortcut animations</h3>
            <div class="field-row">
              <label>Global animation<select value={draft.pressEffect||'press'} onchange={e=>draft!.pressEffect=e.currentTarget.value}>
                {#each effects as effect}<option value={effect}>{effect[0].toUpperCase()+effect.slice(1)}</option>{/each}
              </select></label>
              <button class="subtle" onclick={e=>animatePress(e.currentTarget,draft?.pressEffect)}>Preview tap</button>
              <button class="plain" disabled={!draft.macros.some(m=>m.pressEffect)} onclick={()=>{for(const m of draft!.macros)delete m.pressEffect}}>Apply to all</button>
            </div>
            <small>Applies across tabs. Choose a different effect in Buttons or use Apply to all to clear overrides.</small>
          </section>
          <button class="subtle" onclick={()=>resetStyle(current!.display)}><RefreshCcw/>Reset appearance</button>
          <Calibration {post} {attached}/>
        {/if}
      {:else if !error}<p>Loading local settings…</p>{/if}
    </div>
  </div>
  <footer>
    <div role="status" class={{danger:!!error}}>{error||saved||(dirty?'Unsaved changes':'')}</div>
    <button class="subtle" disabled={saving} onclick={closeStudio}>{dirty?'Discard & close':'Done'}</button>
    <button class="primary" disabled={!dirty||saving||picking} onclick={save}>{#if !dirty}<Check/>{:else}<Save/>{/if}{saving?'Saving…':'Save changes'}</button>
  </footer>
</div>
