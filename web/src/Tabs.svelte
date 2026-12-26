<script lang="ts">
  import {Plus,Copy,ArrowUp,ArrowDown,Trash2,ChartNoAxesCombined,LayoutGrid,Shapes} from '@lucide/svelte'
  import {clone,defaults,STOCKS,type Deck,type Tab} from './model'
  import {resizeGrid} from './grid'
  import MarketSettings from './MarketSettings.svelte'
  let {deck=$bindable(),tab,select,go}:{deck:Deck,tab:number,select:(i:number)=>void,go:(page:string)=>void}=$props()
  const all=$derived([deck,...(deck.tabs??[])])
  const current=$derived(all[tab]||deck)
  function newTab(kind:'blank'|'duplicate'|'markets'){
    const name=kind==='markets'?'Markets':kind==='duplicate'?current.profile.slice(0,16)+' copy':'Tab'
    let profile=name,n=2
    while(all.some(t=>t.profile.toLowerCase()===profile.toLowerCase()))profile=name+' '+n++
    const next:Tab={profile,slots:Array(16).fill(''),display:defaults()}
    if(kind==='duplicate'){
      next.slots=current.slots.slice()
      next.display=clone(current.display)
      delete next.display.wallpaper
    }else{
      next.display.background=current.display.background
      next.display.accent=current.display.accent
      next.display.surface=current.display.surface
      const cells=kind==='markets'?1:3
      resizeGrid(next,cells,cells)
      if(kind==='markets'){
        deck.markets??={symbols:['^GSPC','^DJI','^IXIC','BTC-USD'],minutes:30}
        next.slots[0]=STOCKS
      }
    }
    deck.tabs??=[]
    deck.tabs.push(next)
    select(deck.tabs.length)
  }
  function move(delta:number){
    const tabs=deck.tabs!
    const index=tab-1
    const [item]=tabs.splice(index,1)
    tabs.splice(index+delta,0,item)
    select(tab+delta)
  }
  function remove(){
    if(!tab||!confirm('Remove “'+current.profile+'”? Its shortcuts will stay in the button library.'))return
    deck.tabs!.splice(tab-1,1)
    select(tab-1)
  }
</script>

<section class="box">
  <div class="tab-list">
    {#each all as t,i}
      <button aria-pressed={i===tab} onclick={()=>select(i)}>{t.profile||'Untitled'}</button>
    {/each}
  </div>
  <div class="row">
    <button class="subtle" disabled={all.length>=12} onclick={()=>newTab('blank')}><Plus/>New tab</button>
    <button class="subtle" disabled={all.length>=12} onclick={()=>newTab('duplicate')}><Copy/>Duplicate</button>
    <button class="subtle" disabled={all.length>=12} onclick={()=>newTab('markets')}><ChartNoAxesCombined/>New stocks tab</button>
  </div>
</section>
<section class="box">
  <div class="field-row">
    <label>Tab name<input maxlength="24" bind:value={current.profile}/></label>
    {#if tab}
      <button class="small" aria-label="Move tab earlier" disabled={tab<=1} onclick={()=>move(-1)}><ArrowUp/></button>
      <button class="small" aria-label="Move tab later" disabled={tab===all.length-1} onclick={()=>move(1)}><ArrowDown/></button>
      <button class="plain danger" onclick={remove}><Trash2/>Delete tab</button>
    {/if}
  </div>
  <div class="row">
    <button class="subtle" onclick={()=>go('layout')}><LayoutGrid/>Edit grid · {current.display.columns.length} × {current.display.rows.length}</button>
    <button class="subtle" onclick={()=>go('buttons')}><Shapes/>Edit shortcuts</button>
  </div>
  <small>Each tab has its own layout and widgets. Shortcuts reused on multiple tabs share the same action and icon.</small>
  <label class="switcher">Show clock<input type="checkbox" checked={!current.display.hideClock} onchange={e=>current.display.hideClock=!e.currentTarget.checked}/></label>
  <label class="switcher">Show Spotify<input type="checkbox" checked={!current.display.hideMedia} onchange={e=>current.display.hideMedia=!e.currentTarget.checked}/></label>
  {#if !current.slots.includes(STOCKS)}
    <button class="link-row" disabled={!current.slots.includes('')} onclick={()=>{
      deck.markets??={symbols:['^GSPC','^DJI','^IXIC','BTC-USD'],minutes:30}
      current.slots[current.slots.indexOf('')]=STOCKS
    }}><ChartNoAxesCombined/>{current.slots.includes('')?'Add stocks to an empty slot':'Grid full · Add a row or create a stocks tab'}</button>
  {/if}
</section>
{#if current.slots.includes(STOCKS)&&deck.markets}
  <MarketSettings bind:settings={deck.markets}/>
{/if}
<style>
 .tab-list{display:flex;gap:6px;flex-wrap:wrap}
 .tab-list button{background:var(--inset);padding:0 12px;border:1px solid var(--line)}
 .tab-list button[aria-pressed=true]{color:var(--highlight);border-color:var(--highlight)}
</style>
