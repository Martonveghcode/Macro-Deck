<script lang="ts">
  import {onMount} from 'svelte'
  import {CalendarDays} from '@lucide/svelte'
  import {api} from './api'
  import {part,spacing} from './design'
  import type {Widget} from './model'
  import Glyph from './Glyph.svelte'
  let {w}:{w:Extract<Widget,{kind:'calendar'}>}=$props()
  type Appointment={title:string,location?:string,start:string,end:string,allDay:boolean}
  const labels={hour:'Next hour',two:'Next two hours',today:'Today',week:'This week',seven:'Next seven days'}
  let entries=$state.raw<Appointment[]>([]),now=$state(new Date()),notice=$state('Loading calendar…')
  const a=$derived(w.agenda)
  onMount(()=>{
    const channel=new BroadcastChannel('macrodeck-calendar')
    let controller:AbortController
    async function read(){
      controller?.abort()
      const request=controller=new AbortController()
      try{
        const data=await api<Appointment[]>('device/calendar','GET',undefined,{},request.signal)
        if(!request.signal.aborted){entries=data;notice=''}
      }catch(e){if(!request.signal.aborted){entries=[];notice=(e as Error).message}}
    }
    void read()
    channel.onmessage=read
    const refresh=setInterval(()=>{now=new Date();if(!document.hidden)void read()},60000)
    return ()=>{clearInterval(refresh);controller.abort();channel.close()}
  })
  const day=(offset:number)=>new Date(now.getFullYear(),now.getMonth(),now.getDate()+offset)
  const days=$derived.by(()=>{
    const hours=a.range==='hour'?1:a.range==='two'?2:0
    const offset=a.range==='week'?-(now.getDay()+6)%7:0
    const start=hours?now:day(offset)
    const end=hours?new Date(+now+hours*3600000):day(offset+(a.range==='today'?1:7))
    const events=entries.map(e=>({...e,start:new Date(e.start),end:new Date(e.end)}))
      .filter(e=>e.end>start&&e.start<end).slice(0,a.max)
    const groups=[]
    for(let i=offset;day(i)<end;i++)groups.push({date:day(i),events:events.filter(e=>e.end>day(i)&&e.start<day(i+1))})
    return groups
  })
  const time=(v:Date)=>v.toLocaleTimeString([],{hour:'numeric',minute:'2-digit'})
</script>
<section class={['panel','agenda',a.layout]} style={spacing(w)}>
  <header><span style={part(w,'icon')}><Glyph value={w.parts?.icon}><CalendarDays/></Glyph></span><b style={part(w,'title')}>{labels[a.range]}</b></header>
  {#if notice}<small>{notice}</small>{:else}
    <div class="days" style:--days={days.length}>
      {#each days as group}
        {#if a.layout==='columns'||group.events.length}
          <div class="day">
            <b class={{today:group.date.toDateString()===now.toDateString()}} style={part(w,'day')}>{group.date.toLocaleDateString([],{weekday:'short',day:'numeric'})}</b>
            {#each group.events as e}
              <article style={part(w,'event')}>
                <time style={part(w,'time')}>{e.allDay?'All day':time(e.start)+' – '+time(e.end)}</time>
                <strong style={part(w,'name')}>{e.title}</strong>
                {#if e.location}<small style={part(w,'location')}>{e.location}</small>{/if}
              </article>
            {:else}<small>Free</small>{/each}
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
  header span,.today,time{color:var(--highlight)}
  .days,.day,article{display:grid;align-content:start;gap:.42em;min-width:0}
  .days{gap:inherit}
  .columns .days{grid-template-columns:repeat(var(--days),minmax(6em,1fr))}
  .day>b,small,time{font-size:.84em}
  article{background:#ffffff0b;border-left:.18em solid var(--highlight);padding:.5em;gap:.2em;border-radius:.32em;overflow-wrap:anywhere}
  .list article{grid-template-columns:minmax(5em,30%) 1fr}
  .list small{grid-column:2}
  .strip article{background:none;border-left:0;border-bottom:1px solid #ffffff20;padding-left:0}
  small{color:var(--secondary)}
</style>
