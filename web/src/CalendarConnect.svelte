<script lang="ts">
  import {onMount} from 'svelte'
  import {api} from './api'
  let url=$state(''),status=$state(''),connected=$state(false),busy=$state(false)
  onMount(()=>{void api<{connected:boolean}>('calendar').then(r=>connected=r.connected).catch(()=>status='Could not check the calendar connection')})
  async function save(disconnect:boolean){
    busy=true;status=''
    try{
      await api('calendar','PUT',disconnect?{disconnect}:{url})
      connected=!disconnect;url=''
      const channel=new BroadcastChannel('macrodeck-calendar')
      channel.postMessage('refresh');channel.close()
    }catch(e){status=(e as Error).message}
    finally{busy=false}
  }
</script>
<details open={!connected}>
  <summary>Google Calendar · {connected?'Connected':'Connect'}</summary>
  <div>
    <small>In Google Calendar settings, select your calendar, then Integrate calendar. Copy the secret address in iCal format. This read-only connection is saved separately on this PC and shared across calendar widgets, including paired displays.</small>
    <label>Private iCal address<input type="password" autocomplete="off" bind:value={url}/></label>
    <div class="row"><button class="subtle" disabled={!url.trim()||busy} onclick={()=>save(false)}>{busy?'Working…':connected?'Replace connection':'Connect calendar'}</button>
      {#if connected}<button class="plain danger" disabled={busy} onclick={()=>save(true)}>Disconnect</button>{/if}
    </div>
    {#if status}<small role="alert">{status}</small>{/if}
  </div>
</details>
<style>details>div{display:grid;gap:12px;padding-top:10px}</style>
