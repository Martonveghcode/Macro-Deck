<script lang="ts">
  import {onMount} from 'svelte'
  import {api} from './api'
  import type {Widget} from './model'
  import CalendarConnect from './CalendarConnect.svelte'

  let {w}:{w:Extract<Widget,{kind:'calendar'|'tasks'}>}=$props()
  type Connection={tasks:boolean,calendar:boolean,pending:boolean,error:string}
  let connection=$state<Connection>()
  let lists=$state<{id:string,title:string}[]>([])
  let client=$state<{id:string,secret:string}>()
  let busy=$state(false),notice=$state(''),url=$state('')
  let calendar=$state(false),tasks=$state(false)
  const connected=$derived(connection?.tasks||connection?.calendar)
  const chosen=$derived(w.kind==='tasks'?w.taskLists||[]:[])
  let timer:ReturnType<typeof setTimeout>,disposed=false

  function refresh(){
    for(const name of ['macrodeck-calendar','macrodeck-tasks']){
      const channel=new BroadcastChannel(name)
      channel.postMessage('refresh')
      channel.close()
    }
  }
  async function load(){
    clearTimeout(timer)
    try{
      const data=await api<Connection>('google')
      if(disposed)return
      const changed=connection?.pending&&!data.pending
      connection=data
      if(data.pending){if(!document.hidden)timer=setTimeout(load,1500);return}
      if(changed){url='';refresh()}
      calendar=data.calendar||w.kind==='calendar'
      tasks=data.tasks||w.kind==='tasks'
      notice=data.error
      if(data.tasks&&w.kind==='tasks')lists=await api('google/lists')
    }catch(e){notice=(e as Error).message}
  }
  onMount(()=>{
    const visibility=()=>{
      if(document.hidden)clearTimeout(timer)
      else if(connection?.pending)void load()
    }
    document.addEventListener('visibilitychange',visibility)
    void load()
    return ()=>{
      disposed=true
      document.removeEventListener('visibilitychange',visibility)
      clearTimeout(timer)
    }
  })
  async function choose(file?:File){
    client=undefined
    if(!file)return
    try{
      if(file.size>32768)throw Error()
      const {installed}=JSON.parse(await file.text())
      if(!installed?.client_id||!installed.client_secret)throw Error()
      client={id:installed.client_id,secret:installed.client_secret}
      notice=''
    }catch{notice='Choose the JSON file for a Desktop app OAuth client.'}
  }
  async function configure(disconnect=false){
    busy=true;notice='';url=''
    const popup=disconnect?null:window.open('about:blank','_blank')
    if(popup)popup.opener=null
    try{
      const data=await api<{url:string}>('google','PUT',disconnect?{disconnect}:{...client,calendar,tasks})
      if(disconnect){lists=[];refresh()}
      else{
        url=data.url
        if(popup)popup.location.replace(url)
      }
      client=undefined
      await load()
    }catch(e){popup?.close();notice=(e as Error).message}
    finally{busy=false}
  }
  function toggle(id:string){
    if(w.kind==='tasks')w.taskLists=chosen.includes(id)?chosen.filter(k=>k!==id):[...chosen,id]
  }
</script>

{#if connection?.calendar&&w.kind==='calendar'}
  <small>Using the calendars selected in Google Calendar, including your calendar colors and individual event colors. Disconnect to return to saved iCal feeds.</small>
{/if}
{#if connection?.tasks&&w.kind==='tasks'}
  <div class="row"><b>Visible lists</b><button class="plain" onclick={load}>Refresh lists</button></div>
  {#each lists as list}
    <label class="switcher">{list.title}<input type="checkbox" checked={chosen.includes(list.id)} onchange={()=>toggle(list.id)}/></label>
  {:else}
    <small>No lists loaded.</small>
  {/each}
  {#each chosen.filter(id=>!lists.some(l=>l.id===id)) as id}
    <button class="plain" onclick={()=>toggle(id)}>Remove unavailable list</button>
  {/each}
  <small>Save to share these lists with paired displays. In Live mode, tap anywhere on a task to mark it complete in Google Tasks.</small>
{/if}
<details open={!!connection&&!connection[w.kind]}>
  <summary>Google account · {connection?.[w.kind]?'Connected':w.kind==='calendar'?'Sync colors':'Connect Tasks'}</summary>
  <div class="connection">
    <small>Enable the selected APIs in <a href="https://console.cloud.google.com/apis/library" target="_blank" rel="noreferrer">Google Cloud</a>. Add your account as a test user if needed. Create a <a href="https://console.cloud.google.com/auth/clients" target="_blank" rel="noreferrer">Desktop app OAuth client</a> and download its JSON file. The connection is shared across this deck and stored on this PC.</small>
    <label>Desktop client JSON{connected?' (optional to reconnect)':''}<input type="file" accept=".json,application/json" onchange={e=>choose(e.currentTarget.files?.[0])}/></label>
    <label class="switcher">Google Calendar · read events and colors<input type="checkbox" bind:checked={calendar}/></label>
    <label class="switcher">Google Tasks · view and complete tasks<input type="checkbox" bind:checked={tasks}/></label>
    <div class="row">
      <button class="subtle" disabled={busy||(!client&&!connected)||!(tasks||calendar)} onclick={()=>configure()}>{connection?.pending?'Restart sign-in':'Sign in with Google'}</button>
      {#if connected}<button class="plain danger" disabled={busy} onclick={()=>configure(true)}>Disconnect Google</button>{/if}
    </div>
    {#if connection?.pending}<small>Waiting for Google… {#if url}<a href={url} target="_blank" rel="noreferrer">Open sign-in</a>{/if}</small>{/if}
  </div>
</details>
{#if notice}<small role="alert">{notice}</small>{/if}
{#if w.kind==='calendar'&&!connection?.calendar}<CalendarConnect/>{/if}
<style>
  .connection{display:grid;gap:12px;padding-top:12px}
  a{color:var(--highlight)}
  input[type=file]{max-width:100%}
</style>
