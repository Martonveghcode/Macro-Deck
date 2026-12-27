<script lang="ts">
  import {Link2,Unlink} from '@lucide/svelte'
  import {api} from './api'
  import Parts from './Parts.svelte'
  import {type PanelStyle,type HomeOptions,type Connection} from './model'
  let {home=$bindable(),connection,server,chrome}:{chrome?:PanelStyle,home:HomeOptions,connection:Connection,server:string}=$props()
  let token=$state(''),pair=$state(false),busy=$state(false),notice=$state('')
  const status=$derived(connection?.status||'unpaired')
  async function connect(remove=false){
    if(remove&&!confirm('Forget the protected session on this PC? This leaves Home Assistant unchanged.'))return
    notice='';busy=true
    try{
      if(remove)await api('home/token','DELETE')
      else await api('home/token','PUT',{token})
      pair=false
      notice=remove?'Local credentials removed.':'Credential protected for this Windows user.'
    }catch(e){notice=(e as Error).message}
    finally{busy=false;token=''}
  }
</script>
<section class="box">
  <label class="switcher">Enable Home<input type="checkbox" bind:checked={home.enabled}/></label>
  <label class="switcher">Show more scenes<input type="checkbox" checked={!home.hideScenes} onchange={e=>home.hideScenes=!e.currentTarget.checked}/></label>
  <label class="switcher">Show unavailable devices<input type="checkbox" checked={!home.hideUnavailable} onchange={e=>home.hideUnavailable=!e.currentTarget.checked}/></label>
  <div class="row">
    <button class="subtle" onclick={()=>pair=!pair}><Link2/>{status==='unpaired'?'Connect with token':'Replace token'}</button>
    {#if status!=='unpaired'}<button disabled={busy} class="plain" onclick={()=>connect(true)}><Unlink/>Forget on PC</button>{/if}
  </div>
  {#if pair}
    <label>Home Assistant access token<input type="password" autocomplete="off" placeholder="Paste an existing token" bind:value={token}/></label>
    <p>Pairing takes effect immediately.{server.startsWith('http:')?' This HTTP connection is unencrypted.':''}</p>
    <button class="primary" disabled={!token||busy} onclick={()=>connect()}>Verify and connect</button>
  {/if}
  {#if notice}<p role="status">{notice}</p>{/if}
  {#if chrome}<Parts kind="house" style={chrome}/>{/if}
</section>
