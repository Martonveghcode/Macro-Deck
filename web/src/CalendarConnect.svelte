<script lang="ts">
  import {onMount} from 'svelte'
  import {api} from './api'
  type Source={id:string,name:string,color:string}
  const colors=['#4285f4','#0b8043','#d50000','#8e24aa','#f6bf26','#039be5','#e67c73','#616161']
  let sources=$state<Source[]>([])
  let url=$state(''),name=$state(''),color=$state(colors[0]),status=$state(''),busy=$state(false)
  async function load(){
    const data=await api<{sources:Source[]}>('calendar')
    sources=data.sources||[]
    color=colors[sources.length%colors.length]
  }
  onMount(()=>{void load().catch(()=>status='Could not check the calendar connection')})
  async function save(source?:Source,disconnect=false){
    busy=true;status=''
    try{
      await api('calendar','PUT',source?{...source,disconnect}:{url,name,color})
      if(!source){url='';name=''}
      await load()
      const channel=new BroadcastChannel('macrodeck-calendar')
      channel.postMessage('refresh');channel.close()
    }catch(e){status=(e as Error).message}
    finally{busy=false}
  }
</script>
<details open>
  <summary>Google Calendar · {sources.length} connected</summary>
  <div>
    <small>All calendar widgets and paired displays share these feeds. Changes here apply immediately. Pick the color you use in Google Calendar.</small>
    {#each sources as source (source.id)}
      <div class="row">
        <input aria-label="Calendar color" type="color" bind:value={source.color}/>
        <input aria-label="Calendar name" maxlength="60" bind:value={source.name}/>
        <button class="subtle" disabled={busy||!source.name.trim()} onclick={()=>save(source)}>Update</button>
        <button class="plain danger" disabled={busy} onclick={()=>save(source,true)}>Disconnect</button>
      </div>
    {/each}
    <small>In Google Calendar settings, select a calendar and open Integrate calendar. Copy the secret address in iCal format.</small>
    <div class="row">
      <input aria-label="New calendar color" type="color" bind:value={color}/>
      <input aria-label="New calendar name" maxlength="60" placeholder="Calendar name" bind:value={name}/>
    </div>
    <label>Private iCal address<input type="password" autocomplete="off" bind:value={url}/></label>
    <button class="subtle" disabled={!url.trim()||busy} onclick={()=>save()}>{busy?'Working…':'Add calendar'}</button>
    {#if status}<small role="alert">{status}</small>{/if}
  </div>
</details>
<style>
  details>div{display:grid;gap:12px;padding-top:10px}
  input[type=color]{width:40px;flex:none}
  .row input:not([type=color]){min-width:60px;flex:1}
  .row{flex-wrap:wrap}
</style>
