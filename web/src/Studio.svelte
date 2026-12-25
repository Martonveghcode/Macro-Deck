<script lang="ts">
  import {onMount} from 'svelte'
  import {LayoutGrid,SlidersHorizontal,Shapes,Palette,House,X,Check,Undo2,Redo2,RefreshCcw,Plus,
    AppWindow,Globe,Folder,Type,Trash2,ArrowRightLeft,Clock3,AudioLines,PencilRuler,
    ChevronRight,MousePointer2,Save} from '@lucide/svelte'
  import {api,connect} from './api'
  import {clone,defaults,geometry,icons,project,type Display,type Deck,type Settings,type Macro,type Connection} from './model'
  import {resizeGrid,setFree} from './grid'
  import TileStyle from './TileStyle.svelte'
  import GridSettings from './GridSettings.svelte'
  import Calibration from './Calibration.svelte'
  import HomeSettings from './HomeSettings.svelte'
  import ActionPicker from './ActionPicker.svelte'
  import IconEditor from './IconEditor.svelte'
  import Photo from './Photo.svelte'
  import './studio.css'

  let info=$state<Settings>(),draft=$state<Deck>()
  let connection=$state<Connection>({status:'connecting',devices:[]})
  let base=$state(''),page=$state('general'),selected=$state(0),saved=$state(''),error=$state('')
  let edit=$state(true),resize=$state(true),grid=$state(false),failure=$state(false)
  let saving=$state(false),picking=$state(false),moving=$state(false)
  let before=$state<string[]>([]),after=$state<string[]>([])
  let last='',lastChange=0
  let discarded=false
  const menu=[
    {id:'general',name:'General',icon:SlidersHorizontal},
    {id:'buttons',name:'Buttons',icon:LayoutGrid},
    {id:'layout',name:'Layout',icon:PencilRuler},
    {id:'style',name:'Appearance',icon:Palette},
    {id:'home',name:'Home Assistant',icon:House}
  ]
  const types=[{id:'website',name:'Website',icon:Globe,symbol:'globe'},{id:'executable',name:'Windows app (.exe)',icon:AppWindow,symbol:'app'},
    {id:'file',name:'File',icon:Folder,symbol:'folder'},{id:'text',name:'Text',icon:Type,symbol:'text'},{id:'home',name:'Home Assistant',icon:House,symbol:'home'}]
  const dirty=$derived(!!draft&&JSON.stringify(draft)!==base)
  const macro=$derived(draft?.macros.find(m=>m.id===draft?.slots[selected]))
  const tile=$derived(draft?.display.tiles[selected])
  const buttons=$derived(draft?project(draft):[])
  const count=$derived(buttons.length)
  const label=$derived(selected===count?'Clock':selected===count+1?'Spotify':macro?.label||'Slot '+(selected+1))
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
    if(m.type==='panel'){selected=m.selected;go(m.panel)}
    if(m.type==='select'){
      if(page==='buttons'&&m.index<count)choose(m.index)
      else{selected=m.index;if(page!=='layout')go('layout')}
    }
    if(m.type==='tiles'&&m.tiles.length===count+2){selected=m.index;draft.display.tiles=m.tiles}
    if(m.type==='tracks'&&grid&&m.tiles.length===count+2){
      Object.assign(draft.display,{columns:m.columns,rows:m.rows,tiles:m.tiles})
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
    if(selected>=count+(page==='buttons'?0:2))selected=0
    if(draft.display.free)grid=false
    track(JSON.stringify(draft))
    post({type:'preview',value:{profile:draft.profile,display:draft.display,home:draft.home,slots:buttons,
      selected,pending,edit:page==='buttons'||(page==='layout'&&edit),resize,
      grid:page==='layout'&&edit&&grid&&!draft.display.free,test:(page==='layout'&&!edit)||(!draft.live&&!!savedDeck?.live),
      failure,view:page==='home'?'home':'deck'}})
  })
  function choose(i:number){
    if(!draft)return
    if(moving&&selected<count&&i<count){
      const ids=draft.slots
      ;[ids[selected],ids[i]]=[ids[i],ids[selected]]
      const a=draft.display.tiles[selected],b=draft.display.tiles[i]
      ;[a.shape,b.shape]=[b.shape,a.shape]
      ;[a.surface,b.surface]=[b.surface,a.surface]
    }
    selected=i;moving=false
  }
  function add(kind:string){
    if(!draft||selected>=count)return
    const type=types.find(t=>t.id===kind)!
    const id='button-'+crypto.randomUUID().slice(0,12)
    draft.macros.push({id,label:type.name,icon:type.symbol,color:draft.display.accent,action:{type:kind,value:kind==='home'?'preset/0':''}})
    draft.slots[selected]=id
  }
  function remove(m:Macro){
    if(!draft||!confirm('Remove “'+m.label+'” from this deck? You can undo before saving.'))return
    if(tile){tile.shape='default';delete tile.surface}
    draft.slots[selected]='';draft.macros=draft.macros.filter(x=>x.id!==m.id)
  }
  function changeType(m:Macro,id:string){
    m.action={type:id,value:id==='home'?'preset/0':''}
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
  function changeSize(axis:'width'|'height',value:number){
    if(!draft||!tile||!value)return
    const w=axis==='width', diff=value-tile[axis]
    const anchor=(w?tile.x+tile.width===1294:tile.y+tile.height===692)?'nw':'se'
    const delta=anchor==='nw'?-diff:diff
    draft.display.tiles=geometry(draft.display.tiles,selected,anchor,w?delta:0,w?0:delta,!draft.display.free,1)
  }
  function applyGrid(cols:number,rows:number,reset=false){
    if(!draft)return
    const id=draft.slots[selected],widget=selected-count
    if(!resizeGrid(draft,cols,rows,reset))return
    selected=widget>=0?draft.slots.length+widget:id?draft.slots.indexOf(id):0
  }
  function resetStyle(d:Display){
    const {tiles,columns,rows,free}=d
    Object.assign(d,defaults(),{tiles,columns,rows,free})
  }
  async function save(){
    if(!info||!draft||saving)return
    error='';saved=''
    const data=clone(draft)
    const missing=data.macros.find(m=>!m.label.trim()||!m.action.value.trim())
    if(missing){error='Complete the label and target for '+(missing.label||'the selected button')+'.';return}
    const headers:Record<string,string>={'If-Match':String(info.revision)}
    if(data.live&&!JSON.parse(base).live){
      if(!confirm('Enable real Windows launches, typing, Spotify controls and Home Assistant actions when you save?'))return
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
        {#if page==='general'}
          <section class="box">
            <label>Deck name<input aria-label="Deck name" bind:value={draft.profile} maxlength="24"/></label>
            <label class="switcher"><span>Enable live actions<small>Off simulates all actions.</small></span><input type="checkbox" disabled={info.dev} bind:checked={draft.live}/></label>
          </section>
          <h3>Integrations</h3>
          <section class="box">
            <button class="link-row" onclick={()=>go('home')}><House/>Home Assistant<span class={['status',{ok:connection.status==='connected'}]}>{connection.status}</span><ChevronRight/></button>
            <label class="switcher"><span>Spotify controls</span><input type="checkbox" checked={!draft.display.hideMedia} onchange={e=>draft!.display.hideMedia=!e.currentTarget.checked}/></label>
            {#if draft.slots.includes('')}
              <button class="link-row" onclick={()=>{selected=draft!.slots.indexOf('');go('buttons')}}><LayoutGrid/>Add a button<ChevronRight/></button>
            {:else}
              <button class="link-row" onclick={()=>{go('layout');grid=!draft!.display.free}}><LayoutGrid/>Grid full · Adjust layout<ChevronRight/></button>
            {/if}
          </section>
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
        {:else if page==='home'}
          <HomeSettings bind:home={draft.home} {connection} server={info.server}/>
        {:else if page==='layout'||page==='buttons'}
          {#if page==='layout'}
            <div class="layout-options">
              <div class="mode-group">
                <button aria-pressed={edit} onclick={()=>edit=true}><PencilRuler/>Arrange</button>
                <button aria-pressed={!edit} onclick={()=>{edit=false;grid=false}}><MousePointer2/>Test taps</button>
              </div>
              {#if edit}
                <div class="options">
                  <label><input type="checkbox" bind:checked={resize} disabled={grid}/>Touch resize</label>
                  <label><input type="checkbox" checked={!draft.display.free} onchange={e=>setFree(draft!.display,!e.currentTarget.checked)}/>Snap to grid</label>
                  <button class="subtle" disabled={draft.display.free} aria-pressed={grid} onclick={()=>grid=!grid}><LayoutGrid/>{grid?'Done editing grid':'Edit grid'}</button>
                </div>
              {:else}
                <label class="switcher">Simulate a failed action<input type="checkbox" bind:checked={failure}/></label>
              {/if}
            </div>
            {#if grid}
              {#key draft.display.columns.length+'x'+draft.display.rows.length}
                <GridSettings display={draft.display} minimum={draft.slots.filter(Boolean).length} apply={applyGrid}/>
              {/key}
            {/if}
          {/if}
          <div class="mini" style:--cols={draft.display.columns.length} aria-label="Select a slot">
            {#each buttons as b,i}
              {const Icon=$derived(b?icons[b.icon]:Plus)}
              <button class={{chosen:i===selected,unused:!b}} aria-label={'Slot '+(i+1)} onclick={()=>choose(i)}>
                {#if b?.picture}<Photo picture={b.picture}/>{:else}<Icon color={b?.color||'#7b8490'}/>{/if}<span>{b?.label||'Add'}</span>
              </button>
            {/each}
            {#if page==='layout'}
              <button aria-label="Clock" class={['widget',{chosen:selected===count}]} onclick={()=>choose(count)}><Clock3/>Clock</button>
              <button aria-label="Spotify" class={['widget',{chosen:selected===count+1}]} onclick={()=>choose(count+1)}><AudioLines/>Spotify</button>
            {/if}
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
                {:else if macro.action.type==='text'}
                  <label>Text to type<textarea rows="3" maxlength="8192" bind:value={macro.action.value}></textarea></label>
                  <p>Switch windows after tapping. Text is stored unencrypted.</p>
                {:else if macro.action.type==='home'}
                  <ActionPicker bind:value={macro.action.value} home={draft.home} devices={connection.devices||[]} allowPresets/>
                {:else}
                  <button disabled={picking} class="subtle" onclick={()=>pick(macro!)}><Folder/>{picking?'Choose a file in Windows…':macro.action.type==='file'?'Choose file':'Choose .exe'}</button>
                  <small class="path">{macro.action.value||'No file selected'}</small>
                {/if}
                {#key macro.id}
                  {#if tile}<TileStyle bind:tile={draft.display.tiles[selected]} theme={draft.display.surface} button compact/>{/if}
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
                {#each draft.macros.filter(m=>!draft?.slots.includes(m.id)) as available}
                  <button class="link-row" onclick={()=>draft!.slots[selected]=available.id}>{available.label}<Plus/></button>
                {/each}
              </section>
            {/if}
          {:else if tile}
            <section class="box">
              <div class="row"><h3>{label}</h3>
                <button class="plain" onclick={()=>applyGrid(draft!.display.columns.length,draft!.display.rows.length,true)}><RefreshCcw/>Reset layout</button>
                {#if selected<count}<button class="plain" onclick={()=>go('buttons')}>Edit button<ChevronRight/></button>{/if}
              </div>
              <div class="field-row">
                <label>Width<input type="number" min="100" max="1294" value={tile.width} onchange={e=>changeSize('width',e.currentTarget.valueAsNumber)}/></label>
                <label>Height<input type="number" min="84" max="692" value={tile.height} onchange={e=>changeSize('height',e.currentTarget.valueAsNumber)}/></label>
              </div>
              {#key selected}
                <TileStyle bind:tile={draft.display.tiles[selected]} button={selected<count} theme={selected<count?draft.display.surface:'#161b22'}/>
              {/key}
            </section>
          {/if}
        {:else if page==='style'}
          <section class="box">
            <div class="field-row">
              <label>Accent<input type="color" bind:value={draft.display.accent}/></label>
              <label>Buttons<input type="color" bind:value={draft.display.surface}/></label>
              <label>Background<input type="color" bind:value={draft.display.background}/></label>
            </div>
            {#each [['radius','Corners',0,80],['gap','Spacing',0,32],['iconSize','Icon size',22,80],['fontSize','Label size',12,32]] as control}
              {const key=$derived(control[0] as 'radius'|'gap'|'iconSize'|'fontSize')}
              <label class="slider"><span>{control[1]}</span><input type="range" min={Number(control[2])} max={Number(control[3])} bind:value={draft.display[key]}/><output>{draft.display[key]}</output></label>
            {/each}
            <label class="switcher">Show button labels<input type="checkbox" checked={!draft.display.hideLabels} onchange={e=>draft!.display.hideLabels=!e.currentTarget.checked}/></label>
            <label class="switcher">Show empty slots<input type="checkbox" checked={!draft.display.hideEmpty} onchange={e=>draft!.display.hideEmpty=!e.currentTarget.checked}/></label>
          </section>
          <h3>Clock and sidebar</h3>
          <section class="box">
            <label class="switcher">Show clock<input type="checkbox" checked={!draft.display.hideClock} onchange={e=>draft!.display.hideClock=!e.currentTarget.checked}/></label>
            <label class="switcher">Analog dial<input type="checkbox" checked={!draft.display.hideDial} onchange={e=>draft!.display.hideDial=!e.currentTarget.checked}/></label>
            <label class="switcher">12-hour time<input type="checkbox" bind:checked={draft.display.twelveHour}/></label>
            <label class="switcher">Show Spotify<input type="checkbox" checked={!draft.display.hideMedia} onchange={e=>draft!.display.hideMedia=!e.currentTarget.checked}/></label>
          </section>
          <button class="subtle" onclick={()=>resetStyle(draft!.display)}><RefreshCcw/>Reset appearance</button>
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
