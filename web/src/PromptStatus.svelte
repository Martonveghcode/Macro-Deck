<script lang="ts">
  import {AudioLines} from '@lucide/svelte'
  import type {Widget,Frame} from './model'
  import {part,spacing} from './design'
  import Glyph from './Glyph.svelte'
  import {feed,connection,statuses,time,promptBase} from './prompts'
  let {w,frame}:{w:Widget,frame:Frame}=$props()
  const latest=$derived($feed.history[0])
  const offline=$derived($feed.disconnected||$feed.alexa==='offline')
  const label=$derived($feed.disconnected?'Reconnecting':latest?statuses[latest.status]:connection[$feed.alexa])
</script>

<button class={['prompt-status panel',{warn:offline||latest?.status==='failed',working:latest?.status==='working'}]}
  style={spacing(w)} aria-label="Open prompt inbox" title={latest?.text}
  onclick={()=>window.open(promptBase+'/inbox','prompt-inbox','popup=yes,width=530,height=700')}>
  <span class="line" aria-live="polite">
    <i style={part(w,'icon')}><Glyph value={w.parts?.icon}><AudioLines/></Glyph></i>
    <strong style={part(w,'status')}>{label}</strong>
    {#if latest&&frame.width>=180}<time style={part(w,'time')}>{time(latest)}</time>{/if}
  </span>
  {#if frame.height>=60}
    <span class="preview" style={part(w,'text')}>{offline?($feed.disconnected?'Inbox offline':'Alexa offline'):latest?.text||'Waiting for a prompt'}</span>
  {/if}
</button>
<style>
  .prompt-status{align-items:stretch;justify-content:center;text-align:left;gap:.22em;padding:0 .62em;color:var(--text);--tone:#75e4c5}
  .warn{--tone:var(--danger)}
  .working{--tone:var(--highlight)}
  .line{display:flex;align-items:center;gap:.36em;font-size:.81em}
  i{display:flex;color:var(--tone)}
  i :global(svg){width:1.16em;height:1.16em}
  time{margin-left:auto;font-size:.76em;white-space:nowrap;color:var(--muted)}
  .preview,strong{white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
  .preview{font-size:.72em;color:var(--secondary);font-weight:400}
</style>
