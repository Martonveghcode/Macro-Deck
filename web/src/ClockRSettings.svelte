<script lang="ts">
  import {api} from './api'
  import type {Widget} from './model'
  import {timerActions} from './widgets'
  let {w}:{w:Extract<Widget,{kind:'clockr'}>}=$props()
  const load=()=>api<{id:number,name:string}[]>('clockr/projects')
  let refresh=$state(0)
</script>

<label>ClockR action
  <select bind:value={w.timerAction}>
    {#each Object.entries(timerActions) as [key,label]}<option value={key}>{label}</option>{/each}
  </select>
</label>
<label>Button label<input maxlength="80" placeholder={timerActions[w.timerAction]} bind:value={w.title}/></label>
{#if w.timerAction==='start'||w.timerAction==='stop'}
  <div class="row">
    <label>{w.timerAction==='start'?'Project':'Fallback project'}
      {#key refresh}
      {#await load()}
        <small>Loading projects…</small>
      {:then list}
        <select value={w.projectId||0} onchange={e=>w.projectId=Number(e.currentTarget.value)}>
          <option value={0}>{w.timerAction==='start'?'Choose later':'Keep current project'}</option>
          {#if w.projectId&&!list.some(p=>p.id===w.projectId)}<option value={w.projectId}>Unavailable project #{w.projectId}</option>{/if}
          {#each list as p}<option value={p.id}>{p.name}</option>{/each}
        </select>
      {:catch}
        <small>Open ClockR on port 8765 to load projects.{w.projectId?' Saved project #'+w.projectId:''}</small>
      {/await}
      {/key}
    </label>
    <button class="plain" onclick={()=>refresh++}>Refresh projects</button>
  </div>
  <small>{w.timerAction==='start'?'Starts a new timer or resumes the paused timer. Choose a project here or on Stop to save entries.':'Saves the current timer. The fallback applies only if no project is set. Stopping a work block can start the next one.'}</small>
{:else if w.timerAction==='delete'}
  <small>Tap twice within four seconds to discard the current manual timer.</small>
{:else}
  <small>Pauses the current timer. Use Start to resume.</small>
{/if}
