<script lang="ts">
  import {onMount} from 'svelte'
  import {CalendarDays,ChevronLeft,ChevronRight,RefreshCw} from '@lucide/svelte'
  import {api} from './api'
  import {descriptionParts} from './calendarDescription'
  import {widgetPoll,widgetRead} from './widgetPoll'
  import {part,spacing} from './design'
  import type {Widget} from './model'
  import Glyph from './Glyph.svelte'
  let {w}:{w:Extract<Widget,{kind:'calendar'}>}=$props()
  function ink(hex:string){
    const [r,g,b]=[1,3,5].map(i=>parseInt(hex.slice(i,i+2),16)/255).map(x=>x<=.04045?x/12.92:((x+.055)/1.055)**2.4)
    return .2126*r+.7152*g+.0722*b>.18?'#101318':'#fff'
  }
  type Appointment={color?:string,calendar?:string,title:string,location?:string,description?:string,start:string,end:string,allDay:boolean}
  type CalendarEvent=Omit<Appointment,'start'|'end'>&{start:Date,end:Date}
  type Placement={event:CalendarEvent,start:number,end:number,column:number}

  function isFullDay({allDay,start,end}:CalendarEvent){
    if(allDay)return true
    // Some holiday calendars send local clock times instead of date-only events.
    if(start.getHours()!==0||start.getMinutes()!==0||start.getSeconds()!==0||start.getMilliseconds()!==0)return false
    if(end.getHours()===23&&end.getMinutes()===59)return true
    return end>start&&end.getHours()===0&&end.getMinutes()===0&&end.getSeconds()===0&&end.getMilliseconds()===0
  }

  function splitEvents(events:CalendarEvent[],start:Date,end:Date){
    const timed=events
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
  const detailsId=$props.id()
  let selectedEvent=$state.raw<CalendarEvent>()
  const description=$derived(descriptionParts(selectedEvent?.description?.trim()??''))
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
        const entries=force
          ?await api<Appointment[]>(requestPath,'POST',undefined,{},request.signal)
          :await widgetRead<Appointment[]>(requestPath,request.signal)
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
    const stop=widgetPoll(channel,read,300000)
    return ()=>{stop();controller?.abort()}
  })
  const schedule=$derived.by(()=>{
    const hours=a.range==='hour'?1:a.range==='two'?2:0
    const start=hours?now:day(offset)
    const end=hours?new Date(+now+hours*3600000):day(offset+(a.range==='today'?1:7))
    const events=(result?.path===path?result.entries:[]).map(e=>({...e,start:new Date(e.start),end:new Date(e.end)}))
      .filter(e=>e.end>start&&e.start<end).slice(0,a.max)
    const allDay:CalendarEvent[]=[]
    const timed:CalendarEvent[]=[]
    for(const event of events){
      if(isFullDay(event))allDay.push(event)
      else timed.push(event)
    }
    const groups:{date:Date,events:CalendarEvent[],slots:ReturnType<typeof splitEvents>}[]=[]
    for(let i=offset;day(i)<end;i++){
      const date=day(i),next=day(i+1)
      const daily=timed.filter(e=>e.end>date&&e.start<next)
      groups.push({date,events:daily,slots:a.layout==='columns'?splitEvents(daily,date,next):[]})
    }
    const bars=allDay.map(event=>{
      const first=groups.findIndex((_,i)=>event.start<day(offset+i+1))
      const last=groups.filter(group=>group.date<event.end).length
      return {event,column:(first+1)+' / '+(last+1),start:groups[first].date,end:groups[last-1].date}
    })
    return {days:groups,bars}
  })
  const days=$derived(schedule.days)
  const dayLabel=(date:Date)=>date.toLocaleDateString([],{weekday:'short',day:'numeric'})
  const time=(v:Date)=>v.toLocaleTimeString([],{hour:'numeric',minute:'2-digit'})
  const eventDates=new Intl.DateTimeFormat([],{weekday:'short',month:'short',day:'numeric',year:'numeric'})
  function eventWhen(event:CalendarEvent){
    const {start,end}=event
    if(isFullDay(event)){
      // Date-only events end at midnight following their last visible day.
      return eventDates.formatRange(start,new Date(+end-1))+' · All day'
    }
    const finish=start.toDateString()===end.toDateString()?time(end):eventDates.format(end)+' · '+time(end)
    return eventDates.format(start)+' · '+time(start)+' – '+finish
  }
</script>
{#snippet card(e:CalendarEvent,column?:number,row?:string)}
  <button type="button" class="timed-event" popovertarget={detailsId} onclick={()=>selectedEvent=e}
    title={e.calendar} style={part(w,'event')} style:grid-column={column} style:grid-row={row} style:--calendar={e.color||'#4285f4'} style:--ink={ink(e.color||'#4285f4')}>
    <time style={part(w,'time')}>{time(e.start)+' – '+time(e.end)}</time>
    <strong style={part(w,'name')}>{e.title}</strong>
    {#if e.location}<small style={part(w,'location')}>{e.location}</small>{/if}
  </button>
{/snippet}
<section class={['panel','agenda',a.layout]} style={spacing(w)} style:--days={days.length}>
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
    {#if a.layout==='columns'}
      <div class="headings">
        {#each days as group}
          <b class={{today:group.date.toDateString()===now.toDateString()}} style={part(w,'day')}>{dayLabel(group.date)}</b>
        {/each}
      </div>
    {/if}
    {#if schedule.bars.length}
      <div class="all-day" role="group" aria-label="All-day events">
        {#each schedule.bars as {event,column,start,end}}
          <button type="button" class="bar" popovertarget={detailsId} onclick={()=>selectedEvent=event}
            style={part(w,'event')} style:grid-column={a.layout==='columns'?column:undefined} style:--calendar={event.color||'#4285f4'} style:--ink={ink(event.color||'#4285f4')}
            title={[event.title,event.location].filter(Boolean).join(' · ')}>
            {#if a.layout!=='columns'}{dates.formatRange(start,end)} · {/if}
            <strong style={part(w,'name')}>{event.title}</strong>
          </button>
        {/each}
      </div>
    {/if}
    <div id={detailsId} popover="auto" role="dialog" aria-label="Event details" class="event-details"
      onbeforetoggle={event=>{if(event.newState==='closed')selectedEvent=undefined}}>
      {#if selectedEvent}
        <strong>{selectedEvent.title}</strong>
        <p>{eventWhen(selectedEvent)}</p>
        {#if selectedEvent.location}<p><b>Location</b> {selectedEvent.location}</p>{/if}
        {#if selectedEvent.calendar}<p><b>Calendar</b> {selectedEvent.calendar}</p>{/if}
        {#if description.length}
          <p class="description">
            {#each description as segment}
              {#if segment.href}
                <a href={segment.href} target="_blank" rel="noopener noreferrer">{segment.text}</a>
              {:else}
                {segment.text}
              {/if}
            {/each}
          </p>
        {/if}
      {/if}
      <button type="button" popovertarget={detailsId} popovertargetaction="hide">Close</button>
    </div>
    <div class="days">
      {#each days as group}
        {#if a.layout==='columns'||group.events.length}
          <div class="day">
            {#if a.layout!=='columns'}
              <b class={{today:group.date.toDateString()===now.toDateString()}} style={part(w,'day')}>{dayLabel(group.date)}</b>
            {/if}
            {#if !group.events.length}
              {#if !schedule.bars.some(bar=>bar.start<=group.date&&bar.end>=group.date)}<small>Free</small>{/if}
            {:else if a.layout==='columns'}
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
      {#if a.layout!=='columns'&&!schedule.bars.length&&!days.some(g=>g.events.length)}<small>No events</small>{/if}
    </div>
  {/if}
</section>
<style>
  .agenda{padding:.8em;font-size:.88em;overflow:hidden;min-height:0;container-type:inline-size;gap:.65em;justify-content:start}
  header{display:flex;align-items:center;gap:.42em;flex:none}
  header b,.bar,.headings b{min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
  .calendar-controls{display:flex;flex:none;gap:.22em;margin-inline-start:auto}
  .calendar-controls button{width:2em;height:2em;border-radius:.32em;background:var(--control);color:var(--text)}
  .calendar-controls button:disabled{opacity:.5}
  .calendar-controls button:hover:not(:disabled){background:var(--hover);color:var(--highlight)}
  header span,.today,time{color:var(--highlight)}
  .days,.day,.timed-event{display:grid;align-content:start;gap:.42em;min-width:0}
  .headings,.all-day,.days{display:grid;min-width:0;overflow-x:hidden;overflow-y:auto;scrollbar-width:thin;scrollbar-gutter:stable;column-gap:min(8px,1cqw)}
  .columns :is(.headings,.all-day,.days){grid-template-columns:repeat(var(--days),minmax(0,1fr))}
  .headings{flex:none;font-size:.84em}
  .all-day{flex:none;max-height:min(3.5em,24%);row-gap:.2em;grid-auto-flow:row dense;grid-auto-rows:max-content}
  .event-details{position:fixed;inset:0;margin:auto;width:min(26rem,92vw);max-height:88dvh;overflow:auto;padding:1em;border:1px solid var(--line);border-radius:.7em;background:var(--panel);color:var(--text);font-size:clamp(16px,1em,22px);box-shadow:0 .5em 2em #0005}
  .event-details::backdrop{background:#0006}
  .event-details strong{display:block;white-space:pre-wrap;overflow-wrap:anywhere;line-height:1.4;user-select:text}
  .event-details p{margin:.5em 0 0;white-space:pre-wrap;overflow-wrap:anywhere;line-height:1.4;user-select:text;font-size:.92em}
  .event-details p b{color:var(--secondary);margin-inline-end:.3em}
  .description{border-top:1px solid var(--line);padding-top:.7em}
  .description a{color:var(--highlight);text-decoration:underline;text-underline-offset:.14em}
  .event-details button{display:flex;margin:.75em 0 0 auto;min-height:44px;padding:0 1em;border-radius:.4em;background:var(--control)}
  .bar{display:block;text-align:start;background:var(--calendar,var(--highlight));color:var(--ink,var(--inset));padding:.15em .42em;border-radius:.32em;font-size:.8em;line-height:1.35}
  .days{min-height:0;row-gap:inherit}
  .day{grid-template-columns:minmax(0,1fr)}
  @container (max-width:480px){
    .columns .days,.headings{font-size:.8em}
    .columns .timed-event{padding:.25em}
  }
  .time-slot{display:grid;grid-template-columns:repeat(var(--lanes),minmax(0,1fr));gap:.22em;min-width:0;overflow-x:auto;scrollbar-width:thin}
  .day>b,small,time{font-size:.84em}
  .timed-event{align-items:start;justify-content:stretch;text-align:start;background:#ffffff0b;padding:.5em;gap:.2em;border-radius:.32em;overflow-wrap:anywhere}
  .columns .timed-event{background:var(--calendar);color:var(--ink)}
  .columns .timed-event :is(time,small){color:inherit}
  .agenda:not(.columns) .timed-event{border-left:.25em solid var(--calendar);padding-left:.6em}
  .list .timed-event{grid-template-columns:minmax(0,30%) minmax(0,1fr)}
  .list small{grid-column:2}
  .strip .timed-event{background:none;border-bottom:1px solid #ffffff20;padding-left:0}
  small{color:var(--secondary)}
</style>
