<script lang="ts">
  import {friendly,optionsFor,ordered,type Device,type HomeOptions} from './model'
  let {value=$bindable(),devices,home,allowPresets=false}:{value:string,devices:Device[],home:HomeOptions,allowPresets?:boolean}=$props()
  const parts=$derived(value.split('/'))
  const target=$derived(parts[0]==='preset'?value:parts[0])
  const device=$derived(devices.find(d=>d.id===target))
  const ops=$derived(optionsFor(device))
  function opValue(id:string,op:string){
    return id+'/'+op+(op==='color'?'/ff0022':op==='brightness'||op==='position'?'/50':'')
  }
  function change(id:string){
    if(id.startsWith('preset/'))value=id
    else value=opValue(id,optionsFor(devices.find(d=>d.id===id))[0])
  }
</script>
<div class="field-stack">
  <select aria-label="Home target" value={target} onchange={e=>change(e.currentTarget.value)}>
    {#if allowPresets}<optgroup label="Shortcuts">
      {#each home.presets as p,i}<option value={'preset/'+i}>{p.name}</option>{/each}
    </optgroup>{/if}
    {#if !device&&!target.startsWith('preset/')}<option value={target} disabled>{target||'Choose a device'}</option>{/if}
    {#each ['automation','light','switch','cover','scene','script'] as domain}
      {const list=$derived(ordered(home,devices).filter(d=>d.id.startsWith(domain+'.')))}
      {#if list.length}
        <optgroup label={domain==='automation'?'Automations':domain[0].toUpperCase()+domain.slice(1)+'s'}>
          {#each list as d}<option value={d.id}>{friendly(d,home)}{d.state==='unavailable'?' · Unavailable':''}</option>{/each}
        </optgroup>
      {/if}
    {/each}
  </select>
  {#if device&&ops.length>1}
    <div class="field-row">
      <select aria-label="Device action" value={parts[1]} onchange={e=>value=opValue(target,e.currentTarget.value)}>
        {#each ops as op}<option value={op}>{op[0].toUpperCase()+op.slice(1)}</option>{/each}
      </select>
      {#if parts[1]==='color'}
        <input aria-label="Light color" type="color" value={'#'+parts[2]} oninput={e=>value=target+'/color/'+e.currentTarget.value.slice(1)}/>
      {:else if parts[1]==='position'||parts[1]==='brightness'}
        <input aria-label="Level" type="number" min="0" max="100" value={parts[2]} oninput={e=>value=target+'/'+parts[1]+'/'+e.currentTarget.value}/><span>%</span>
      {/if}
    </div>
  {/if}
</div>
