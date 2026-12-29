<script lang="ts">
  import {Circle,LoaderCircle,ListChecks} from '@lucide/svelte'
  import type {Widget} from './model'
  import {part,spacing} from './design'
  import {api} from './api'
  import {widgetPoll,widgetRead} from './widgetPoll'
  let {w,disabled,test}:{w:Extract<Widget,{kind:'tasks'}>,disabled:boolean,test:boolean}=$props()
  type Task={id:string,title:string,due?:string}
  type Group={title:string,tasks:Task[]}
  const keys=$derived((w.taskLists||[]).join(','))
  let groups=$state<Record<string,Group>>({}),pending=$state(''),message=$state(''),error=$state('')
  let channel:BroadcastChannel|undefined
  let revision=0
  $effect(()=>{
    const ids=keys?keys.split(','):[]
    if(!ids.length){groups={};error='';return}
    const events=channel=new BroadcastChannel('macrodeck-tasks')
    let controller:AbortController
    async function read(){
      if(pending)return
      const version=++revision
      controller?.abort()
      const request=controller=new AbortController()
      const next:Record<string,Group>={}
      let failure=''
      await Promise.all(ids.map(async id=>{
        try{next[id]=await widgetRead<Group>('tasks/'+id,request.signal)}
        catch(e){failure=(e as Error).message}
      }))
      if(!request.signal.aborted&&version===revision){groups=next;error=failure}
    }
    const stop=widgetPoll(events,read,60000)
    return ()=>{stop();controller?.abort();channel=undefined}
  })
  async function check(list:string,id:string){
    if(disabled||pending)return
    if(test){message='Dry run · Task unchanged';return}
    pending=id;message='';revision++
    try{
      await api('tasks/'+list+'/'+id,'POST')
      const group=groups[list]
      if(group)group.tasks=group.tasks.filter(t=>t.id!==id)
      if(channel)channel.postMessage('refresh')
    }catch(e){message=(e as Error).message}
    finally{pending=''}
  }
  const due=(value:string)=>new Date(value.slice(0,10)+'T12:00:00').toLocaleDateString([],{month:'short',day:'numeric'})
</script>
<section class="panel tasks" style={spacing(w)} aria-label="Google Tasks">
  {#if !keys}<header><ListChecks/> Google Tasks</header><small>Choose lists in Widgets.</small>{/if}
  {#if message||error}<small role="status">{message||error}</small>{/if}
  {#each w.taskLists||[] as id}
    {const group=$derived(groups[id])}
    {#if group}
      <header style={part(w,'title')}><ListChecks/>{group.title}<span>{group.tasks.length}</span></header>
      {#each group.tasks as task (task.id)}
        <button style={part(w,'task')} disabled={disabled||!!pending} onclick={()=>check(id,task.id)} aria-label={'Complete '+task.title}>
          {#if pending===task.id}<LoaderCircle/>{:else}<Circle/>{/if}
          <span style={part(w,'name')}>{task.title||'Untitled task'}</span>
          {#if task.due}<small style={part(w,'date')}>{due(task.due)}</small>{/if}
        </button>
      {:else}<small>All caught up</small>{/each}
    {:else if !error}<small>Loading tasks…</small>{/if}
  {/each}
</section>
<style>
  .tasks{padding:.8em;gap:.24em;font-size:.88em;overflow:auto!important;scrollbar-width:thin;touch-action:pan-y}
  .tasks>*{flex:none}
  header,button{display:flex;gap:.65em;align-items:center;font-weight:600;overflow-wrap:anywhere}
  header{padding:.35em 0 .6em}
  header span,button small{margin-left:auto;white-space:nowrap}
  button{font-weight:400;text-align:left;justify-content:start;padding:.68em .55em;border-radius:.5em;background:#80808012}
  button:hover{background:#80808026}
  .tasks :global(svg){color:var(--highlight);flex:none}
  small,header span{font-size:.84em;color:var(--secondary)}
</style>
