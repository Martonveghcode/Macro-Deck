<script lang="ts">
  import {Plus,Copy,ArrowUp,ArrowDown,Trash2} from '@lucide/svelte'
  import {clone,defaults,type Deck,type Tab} from './model'
  import {resizeGrid} from './grid'
  let {deck=$bindable(),tab,select}:{deck:Deck,tab:number,select:(i:number)=>void}=$props()
  const all=$derived([deck,...(deck.tabs??[])])
  const current=$derived(all[tab]||deck)
  function newTab(kind:'blank'|'empty'|'duplicate'){
    const name=kind==='duplicate'?current.profile.slice(0,16)+' copy':'Tab'
    let profile=name,n=2
    while(all.some(t=>t.profile.toLowerCase()===profile.toLowerCase()))profile=name+' '+n++
    const next:Tab={profile,slots:Array(16).fill(''),display:defaults()}
    if(kind==='duplicate'){
      next.slots=current.slots.slice()
      next.display=clone(current.display)
      delete next.display.wallpaper
      delete next.display.switchAt
    }else{
      next.display.background=current.display.background
      next.display.accent=current.display.accent
      next.display.surface=current.display.surface
      resizeGrid(next,3,3)
      if(kind==='empty'){
        next.display.noGrid=true
        next.display.hideClock=next.display.hideMedia=true
        for(const t of next.display.tiles.slice(-2))t.hidden=true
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
    <button class="subtle" disabled={all.length>=12} onclick={()=>newTab('empty')}><Plus/>Empty tab</button>
    <button class="subtle" disabled={all.length>=12} onclick={()=>newTab('duplicate')}><Copy/>Duplicate</button>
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
</section>
<section class="box">
  <div class="row"><h3>Switch to {current.profile}</h3>
    <button class="subtle" onclick={()=>{current.display.switchAt??=[];current.display.switchAt.push('18:00')}}><Plus/>Add time</button>
  </div>
  <small>Repeats daily in the display’s local time. At startup the latest rule wins. Manual switches last until the next rule.</small>
  {#each current.display.switchAt||[] as _,i}
    <div class="row"><input type="time" aria-label="Switch time" bind:value={current.display.switchAt![i]}/>
      <button class="plain" onclick={()=>current.display.switchAt!.splice(i,1)}>Remove time</button></div>
  {/each}
</section>
<style>
 .tab-list{display:flex;gap:6px;flex-wrap:wrap}
 .tab-list button{background:var(--inset);padding:0 12px;border:1px solid var(--line)}
 .tab-list button[aria-pressed=true]{color:var(--highlight);border-color:var(--highlight)}
</style>
