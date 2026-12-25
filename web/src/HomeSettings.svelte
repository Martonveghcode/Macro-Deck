<script lang="ts">
  import {ChevronUp,ChevronDown,Plus,Trash2,Eye,EyeOff,ShieldCheck,Link2,Unlink} from '@lucide/svelte'
  import {api} from './api'
  import {ordered,statusLabel,optionsFor,type Device,type HomeOptions,type Connection} from './model'
  import ActionPicker from './ActionPicker.svelte'
  let {home=$bindable(),connection,server}:{home:HomeOptions,connection:Connection,server:string}=$props()
  let token=$state(''),pair=$state(false),busy=$state(false),notice=$state('')
  const devices=$derived(connection?.devices||[])
  const list=$derived(ordered(home,devices))
  const status=$derived(connection?.status||'unpaired')
  function shift(pos:number,offset:number){
    const order=list.map(d=>d.id)
    ;[order[pos],order[pos+offset]]=[order[pos+offset],order[pos]]
    home.order=order
  }
  function hide(d:Device){
    home.hidden=home.hidden.includes(d.id)?home.hidden.filter(id=>id!==d.id):[...home.hidden,d.id]
  }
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
  <div class="row"><div><h3>Home Assistant</h3><p>{server}</p></div><span class={['status',{ok:status==='connected'}]}>{statusLabel[status]}</span></div>
  <label class="switcher">Show Home and enable controls<input type="checkbox" bind:checked={home.enabled}/></label>
  <div class="row">
    <button class="subtle" onclick={()=>pair=!pair}><Link2/>{status==='unpaired'?'Connect with token':'Replace token'}</button>
    {#if status!=='unpaired'}<button disabled={busy} class="plain" onclick={()=>connect(true)}><Unlink/>Forget on PC</button>{/if}
  </div>
  {#if pair}
    <label>Home Assistant access token<input type="password" autocomplete="off" placeholder="Paste an existing token" bind:value={token}/></label>
    <p>Pairing applies immediately. Windows protects the token for your account. The server uses HTTP on your local network.</p>
    <button class="primary" disabled={!token||busy} onclick={()=>connect()}>Verify and connect</button>
  {/if}
  {#if notice}<p role="status">{notice}</p>{/if}
</section>
<h3>Shortcuts</h3>
<p>Combine existing devices and scenes. Edits stay on this PC.</p>
{#each home.presets as p,i}
  <section class="box">
    <div class="row"><h4>Shortcut {i+1}</h4>{#if p.original}<button class="plain" onclick={()=>p.steps=[p.original!]}>Restore action</button>{/if}</div>
    <input aria-label={'Shortcut '+(i+1)+' label'} maxlength="24" bind:value={p.name}/>
    {#each p.steps as step,j}
      <div class="step-row">
        <ActionPicker bind:value={p.steps[j]} {home} {devices}/>
        <button class="small" aria-label="Remove action" onclick={()=>p.steps.splice(j,1)}><Trash2/></button>
      </div>
    {/each}
    {#if p.steps.length===1&&p.original&&p.steps[0]===p.original}<p>{p.description}</p>{/if}
    <button class="subtle" disabled={!list.some(d=>optionsFor(d).length)||p.steps.length>=64} onclick={()=>p.steps.push(list.find(d=>optionsFor(d).length)!.id+'/'+optionsFor(list.find(d=>optionsFor(d).length)!)[0])}><Plus/>Add action</button>
  </section>
{/each}
<h3>Devices and scenes</h3>
<p>Rename, hide or move a control within its group. Unavailable devices reconnect automatically.</p>
{#each ['light','cover','scene'] as group}
  {const groupList=$derived(list.filter(d=>group==='light'?/^(light|switch)\./.test(d.id):group==='scene'?/^(scene|script)\./.test(d.id):d.id.startsWith('cover.')))}
  {#if groupList.length}
    <section class="box">
      <h4>{group==='light'?'Lights':group==='cover'?'Curtains':'Scenes & scripts'}</h4>
      {#each groupList as d,i (d.id)}
        <div class="device-row">
          <div class="field-stack">
            <input aria-label={'Name for '+d.name} value={home.names[d.id]||''} placeholder={d.name} maxlength="24"
              oninput={e=>{if(e.currentTarget.value)home.names[d.id]=e.currentTarget.value;else delete home.names[d.id]}}/>
            <small>{d.id} · {d.state==='unavailable'?'Unavailable':home.hidden.includes(d.id)?'Hidden':'Shown'}</small>
          </div>
          <button class="small" aria-label={'Move up '+d.name} disabled={!i} onclick={()=>shift(list.indexOf(d),list.indexOf(groupList[i-1])-list.indexOf(d))}><ChevronUp/></button>
          <button class="small" aria-label={'Move down '+d.name} disabled={i===groupList.length-1} onclick={()=>shift(list.indexOf(d),list.indexOf(groupList[i+1])-list.indexOf(d))}><ChevronDown/></button>
          <button class="small" aria-label={'Toggle visibility '+d.name} onclick={()=>hide(d)}>{#if home.hidden.includes(d.id)}<EyeOff/>{:else}<Eye/>{/if}</button>
        </div>
      {/each}
    </section>
  {/if}
{/each}
<p class="row"><ShieldCheck/>Macro Deck never edits the Home Assistant configuration.</p>
