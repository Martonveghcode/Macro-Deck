<script lang="ts">
  import {onMount} from 'svelte'
  import {api} from './api'
  type Access={ips:string[],ip:string,port:number,paired:boolean,code:string,until:number}
  let status=$state<Access>(), ip=$state(''), error=$state(''), busy=$state(false)
  async function update(method='GET'){
    if(busy)return
    busy=true
    error=''
    try {
      status=await api<Access>('remote',method,method==='PUT'?{ip}:undefined)
      ip=status.ip||status.ips[0]||''
    } catch(e){error=(e as Error).message}
    finally{busy=false}
  }
  onMount(()=>{void update()})
  $effect(()=>{
    if(!status?.code||busy)return
    let timer:ReturnType<typeof setTimeout>
    const schedule=()=>{
      clearTimeout(timer)
      if(!document.hidden)timer=setTimeout(()=>void update(),3000)
    }
    document.addEventListener('visibilitychange',schedule)
    schedule()
    return ()=>{
      clearTimeout(timer)
      document.removeEventListener('visibilitychange',schedule)
    }
  })
</script>
<h3>Echo Show</h3>
<section class="box">
  {#if status}
    {#if status.ip}
      <div class="row">
        <strong>http://{status.ip}:{status.port}</strong>
        <span class={['status',{ok:status.paired}]}>{status.paired?'Paired':'Ready to pair'}</span>
      </div>
      {#if status.code}
        <p>Open the address in Silk and enter this code before {new Date(status.until).toLocaleTimeString([],{hour:'2-digit',minute:'2-digit'})}.</p>
        <output aria-label="Pairing code">{status.code}</output>
      {/if}
    {:else if status.ips.length}
      <label>PC address on your home network
        <select bind:value={ip}>{#each status.ips as address}<option value={address}>{address}</option>{/each}</select>
      </label>
    {:else}
      <p>Connect the PC to a private IPv4 network and reopen General.</p>
    {/if}
    <p>One browser can run deck and Home actions for 90 days. Pairing again replaces it. Use only on trusted Wi-Fi. HTTP is unencrypted.</p>
    <div class="row">
      <button class="primary" disabled={!ip||busy} onclick={()=>update('PUT')}>{status.ip?'Get new code':'Enable and get code'}</button>
      {#if status.ip}
        <button class="subtle danger" disabled={busy} onclick={()=>update('DELETE')}>Turn off and forget</button>
      {/if}
    </div>
  {/if}
  {#if error}<p role="alert">{error}</p>{/if}
</section>
<style>
  .box output{font:600 28px monospace;letter-spacing:.14em;color:var(--highlight);text-align:left}
  .box [role=alert]{color:#ff9995}
  strong{user-select:text;font-variant-numeric:tabular-nums}
</style>
