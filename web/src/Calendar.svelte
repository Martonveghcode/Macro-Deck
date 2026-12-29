<script lang="ts">
  import {onMount} from 'svelte'
  import {CalendarDays,ChevronLeft,ChevronRight,RefreshCw} from '@lucide/svelte'
  import {api} from './api'
  import {part,spacing} from './design'
  import type {Widget} from './model'
  import Glyph from './Glyph.svelte'
  let {w}:{w:Extract<Widget,{kind:'calendar'}>}=$props()
  type Appointment={title:string,location?:string,start:string,end:string,allDay:boolean}
  type CalendarEvent=Omit<Appointment,'start'|'end'>&{start:Date,end:Date}
  type Placement={event:CalendarEvent,start:number,end:number,column:number}

  function splitEvents(events:CalendarEvent[],start:Date,end:Date){
    const timed=events.filter(event=>!event.allDay)
      .map(event=>({event,start:Math.max(+event.start,+start),end:Math.min(+event.end,+end)}))
      .sort((a,b)=>a.start-b.start||b.end-a.end)
    const groups:{entries:Placement[],ends:number[],end:number}[]=[]
    for(const entry of timed){
      let group=groups.at(-1)
      if(!group||entry.start>=group.end){
        group={entries:[],ends:[],end:entry.end}
        groups.push(group)
      }
      // A lane can be reused as soon as its current event ends.
      const free=group.ends.findIndex(end=>end<=entry.start)
      const lane=free===-1?group.ends.length:free
      group.ends[lane]=entry.end
      group.end=Math.max(group.end,entry.end)
      group.entries.push({...entry,column:lane+1})
    }
    return groups.map(group=>{
      const boundaries=[...new Set(group.entries.flatMap(entry=>[entry.start,entry.end]))].sort((a,b)=>a-b)
      return {
        lanes:group.ends.length,
        entries:group.entries.map(entry=>({
          event:entry.event,
          column:entry.column,
          row:(boundaries.indexOf(entry.start)+1)+' / '+(boundaries.indexOf(entry.end)+1),
        })),
      }
    })
  }
  const labels={hour:'Next hour',two:'Next two hours',today:'Today',week:'This week',seven:'Next seven days'}
  let now=$state(new Date()),weekOffset=$state(0)
  let refreshing=$state(false),refreshError=$state('')
  let refreshCalendar=$state<()=>void>()
  let result=$state.raw<{path:string,entries:Appointment[],notice:string}>()
  const a=$derived(w.agenda)
  const navigation=$derived(a.weekNavigation&&(a.range==='seven'||a.range==='week'))
  const browsing=$derived(navigation&&weekOffset!==0)
  const day=(offset:number)=>new Date(now.getFullYear(),now.getMonth(),now.getDate()+offset)
  const offset=$derived((a.range==='week'?-(now.getDay()+6)%7:0)+(browsing?weekOffset*7:0))
  const path=$derived(browsing
    ? 'device/calendar?'+new URLSearchParams({from:day(offset).toISOString(),to:day(offset+7).toISOString()})
    : 'device/calendar')
  const notice=$derived(result?.path===path?result.notice:'Loading calendar…')
  const dates=new Intl.DateTimeFormat([],{month:'short',day:'numeric',year:'numeric'})
  const title=$derived(browsing?dates.formatRange(day(offset),day(offset+6)):labels[a.range])
  onMount(()=>{
    const minute=setInterval(()=>now=new Date(),60000)
    return ()=>clearInterval(minute)
  })
  $effect(()=>{if(!navigation)weekOffset=0})
  $effect(()=>{
    const requestPath=path
    const channel=new BroadcastChannel('macrodeck-calendar')
    let controller:AbortController
    let manualRequest=false
    refreshing=false
    refreshError=''
    async function read(force=false){
      if(manualRequest)return
      controller?.abort()
      const request=controller=new AbortController()
      if(force){
        manualRequest=true
        refreshing=true
        refreshError=''
      }
      try{
        const entries=await api<Appointment[]>(requestPath,force?'POST':'GET',undefined,{},request.signal)
        if(!request.signal.aborted){
          result={path:requestPath,entries,notice:''}
          refreshError=''
        }
      }catch(e){
        if(!request.signal.aborted){
          const message=(e as Error).message
          if(force)refreshError=message
          else result={path:requestPath,entries:[],notice:message}
        }
      }finally{
        if(force&&!request.signal.aborted){
          manualRequest=false
          refreshing=false
        }
      }
    }
    refreshCalendar=()=>void read(true)
    void read()
    channel.onmessage=()=>void read()
    const refresh=setInterval(()=>{if(!document.hidden)void read()},60000)
    return ()=>{clearInterval(refresh);controller?.abort();channel.close()}
  })
  const days=$derived.by(()=>{
    const hours=a.range==='hour'?1:a.range==='two'?2:0
    const start=hours?now:day(offset)
    const end=hours?new Date(+now+hours*3600000):day(offset+(a.range==='today'?1:7))
    const events=(result?.path===path?result.entries:[]).map(e=>({...e,start:new Date(e.start),end:new Date(e.end)}))
      .filter(e=>e.end>start&&e.start<end).slice(0,a.max)
    const groups=[]
    for(let i=offset;day(i)<end;i++){
      const date=day(i),next=day(i+1)
      const daily=events.filter(e=>e.end>date&&e.start<next)
      groups.push({date,events:daily,slots:a.layout==='columns'?splitEvents(daily,date,next):[]})
    }
    return groups
  })
  const time=(v:Date)=>v.toLocaleTimeString([],{hour:'numeric',minute:'2-digit'})
</script>
{#snippet card(e:CalendarEvent,column?:number,row?:string)}
  <article style={part(w,'event')} style:grid-column={column} style:grid-row={row}>
    <time style={part(w,'time')}>{e.allDay?'All day':time(e.start)+' – '+time(e.end)}</time>
    <strong style={part(w,'name')}>{e.title}</strong>
    {#if e.location}<small style={part(w,'location')}>{e.location}</small>{/if}
  </article>
{/snippet}
<section class={['panel','agenda',a.layout]} style={spacing(w)}>
  <header>
    <span style={part(w,'icon')}><Glyph value={w.parts?.icon}><CalendarDays/></Glyph></span>
    <b style={part(w,'title')} aria-live={navigation?'polite':undefined}>{title}</b>
    {#if navigation||!a.hideRefresh}
      <div class="calendar-controls">
        {#if navigation}
          <button type="button" aria-label="Previous week" title="Previous week" onclick={()=>weekOffset--}><ChevronLeft/></button>
          <button type="button" aria-label="Next week" title="Next week" onclick={()=>weekOffset++}><ChevronRight/></button>
        {/if}
        {#if !a.hideRefresh}
          <button type="button" aria-label="Refresh calendar" title="Refresh calendar" disabled={refreshing} aria-busy={refreshing} onclick={refreshCalendar}><RefreshCw/></button>
        {/if}
      </div>
    {/if}
  </header>
  {#if refreshError}<small role="alert">{refreshError}</small>{/if}
  {#if notice}<small>{notice}</small>{:else}
    <div class="days" style:--days={days.length}>
      {#each days as group}
        {#if a.layout==='columns'||group.events.length}
          <div class="day">
            <b class={{today:group.date.toDateString()===now.toDateString()}} style={part(w,'day')}>{group.date.toLocaleDateString([],{weekday:'short',day:'numeric'})}</b>
            {#if !group.events.length}
              <small>Free</small>
            {:else if a.layout==='columns'}
              {#each group.events.filter(e=>e.allDay) as event}
                {@render card(event)}
              {/each}
              {#each group.slots as slot}
                <div class="time-slot" style:--lanes={slot.lanes}>
                  {#each slot.entries as {event,column,row}}
                    {@render card(event,column,row)}
                  {/each}
                </div>
              {/each}
            {:else}
              {#each group.events as event}
                {@render card(event)}
              {/each}
            {/if}
          </div>
        {/if}
      {/each}
      {#if a.layout!=='columns'&&!days.some(g=>g.events.length)}<small>No events</small>{/if}
    </div>
  {/if}
</section>
<style>
  .agenda{padding:.8em;font-size:.88em;overflow:auto!important;scrollbar-width:thin;gap:.65em;justify-content:start}
  header{display:flex;align-items:center;gap:.42em}
  .calendar-controls{display:flex;flex:none;gap:.22em;margin-inline-start:auto}
  .calendar-controls button{width:2em;height:2em;border-radius:.32em;background:var(--control);color:var(--text)}
  .calendar-controls button:disabled{opacity:.5}
  .calendar-controls button:hover:not(:disabled){background:var(--hover);color:var(--highlight)}
  header span,.today,time{color:var(--highlight)}
  .days,.day,article{display:grid;align-content:start;gap:.42em;min-width:0}
  .days{gap:inherit}
  .columns .days{grid-template-columns:repeat(var(--days),minmax(6em,1fr))}
  .time-slot{display:grid;grid-template-columns:repeat(var(--lanes),minmax(0,1fr));gap:.22em;min-width:0}
  .day>b,small,time{font-size:.84em}
  article{background:#ffffff0b;border-left:.18em solid var(--highlight);padding:.5em;gap:.2em;border-radius:.32em;overflow-wrap:anywhere}
  .list article{grid-template-columns:minmax(5em,30%) 1fr}
  .list small{grid-column:2}
  .strip article{background:none;border-left:0;border-bottom:1px solid #ffffff20;padding-left:0}
  small{color:var(--secondary)}
</style>
